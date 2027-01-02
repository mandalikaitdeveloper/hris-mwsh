package auth

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/modules/company"
	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/pagination"
)

const actionAccountChanged = "auth.account_changed"

// HolderNames is the organization.HolderNames of the wiring: the page of a role shows who holds it. It is no method,
// because internal/app builds organization before this module.
func HolderNames(ctx context.Context, tx pgx.Tx, accountIDs []uuid.UUID) (map[uuid.UUID]organization.Holder, error) {
	rows, err := namesOfAccounts(ctx, tx, accountIDs)
	if err != nil {
		return nil, err
	}
	names := make(map[uuid.UUID]organization.Holder, len(rows))
	for _, row := range rows {
		names[row.ID] = organization.Holder{Name: row.DisplayName, Username: row.Username}
	}
	return names, nil
}

// AccountActive reports that the Account exists and is not closed, in the transaction of the caller. A job of another
// module asks it for the person who started it. It is no method, because internal/app passes it into location, which
// auth imports (A06).
func AccountActive(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) (bool, error) {
	count, err := countActive(ctx, tx, []uuid.UUID{accountID})
	return count == 1, err
}

// SearchAccounts returns one page of the people with a Jabatan in the Company of the caller (BR17).
func (s *Service) SearchAccounts(ctx context.Context, caller actor.Actor, in AccountSearch) (pagination.NumberedPage[AccountRowDTO], error) {
	var rows []personRow
	var total int
	var roles map[uuid.UUID]organization.HeldRole
	err := db.ListRead(ctx, s.pool, caller.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		scope, err := s.companyScope(ctx, tx, caller.CompanyID)
		if err != nil {
			return err
		}
		if rows, total, err = listPeople(ctx, tx, scope, in); err != nil {
			return err
		}
		roles, err = s.rights.CompanyRolesOf(ctx, tx, caller.CompanyID, idsOf(rows))
		return err
	})
	if err != nil {
		return pagination.NumberedPage[AccountRowDTO]{}, err
	}
	return pagination.Numbered(rows, total, numberOf(in), func(row personRow) AccountRowDTO {
		out := AccountRowDTO{ID: row.ID, Name: row.DisplayName, Username: row.Username, AccessState: stateOf(row.Status, row.HasPassword)}
		if role, held := roles[row.ID]; held {
			out.RoleName = &role.Name
		}
		return out
	}), nil
}

// SearchGroupAccounts returns one page of all people, or of the ones with a Jabatan in one active Company. Errors:
// organization.ErrCompanyNotFound.
func (s *Service) SearchGroupAccounts(ctx context.Context, in GroupAccountSearch) (pagination.NumberedPage[GroupAccountRowDTO], error) {
	var rows []personRow
	var total int
	var roles map[uuid.UUID]organization.HeldGroupRole
	err := db.ListRead(ctx, s.pool, shownCompany(in.CompanyID), func(ctx context.Context, tx pgx.Tx) error {
		scope, err := s.groupScope(ctx, tx, in.CompanyID)
		if err != nil {
			return err
		}
		if rows, total, err = listPeople(ctx, tx, scope, in.AccountSearch); err != nil {
			return err
		}
		roles, err = s.rights.GroupRolesOf(ctx, tx, idsOf(rows))
		return err
	})
	if err != nil {
		return pagination.NumberedPage[GroupAccountRowDTO]{}, err
	}
	return pagination.Numbered(rows, total, numberOf(in.AccountSearch), func(row personRow) GroupAccountRowDTO {
		out := GroupAccountRowDTO{ID: row.ID, Name: row.DisplayName, Username: row.Username, AccessState: stateOf(row.Status, row.HasPassword)}
		if role, held := roles[row.ID]; held {
			out.GroupRoleName = &role.Name
		}
		return out
	}), nil
}

// companyScope holds the people with a Jabatan in the Company. The transaction shows that Company.
func (s *Service) companyScope(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) (peopleScope, error) {
	ids, err := s.rights.AccountsWithRole(ctx, tx, companyID)
	return peopleScope{limited: true, ids: ids}, err
}

// groupScope holds everybody, or the people of one active Company. The transaction shows shownCompany.
// Errors: organization.ErrCompanyNotFound.
func (s *Service) groupScope(ctx context.Context, tx pgx.Tx, companyID *uuid.UUID) (peopleScope, error) {
	if companyID == nil {
		return peopleScope{}, nil
	}
	if err := s.requireActiveCompany(ctx, tx, *companyID); err != nil {
		return peopleScope{}, err
	}
	return s.companyScope(ctx, tx, *companyID)
}

func shownCompany(companyID *uuid.UUID) uuid.UUID {
	if companyID == nil {
		return uuid.Nil()
	}
	return *companyID
}

func (s *Service) requireActiveCompany(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	found, err := s.companies.Get(ctx, tx, id)
	if errors.Is(err, company.ErrNotFound) || err == nil && !found.Active {
		return organization.ErrCompanyNotFound
	}
	return err
}

func idsOf(rows []personRow) []uuid.UUID {
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	return ids
}

// Account returns one person of the Company of the caller. It tells nothing about access elsewhere (BR17). Errors:
// errAccountNotFound.
func (s *Service) Account(ctx context.Context, caller actor.Actor, id uuid.UUID) (AccountDTO, error) {
	var out AccountDTO
	err := s.onTarget(ctx, caller, id, func(ctx context.Context, tx pgx.Tx, target accessTarget) (err error) {
		if out.AccountProfile, err = profileOf(ctx, tx, caller, target); err != nil {
			return err
		}
		roles, err := s.rights.CompanyRolesOf(ctx, tx, caller.CompanyID, []uuid.UUID{id})
		if role, held := roles[id]; held {
			out.Role = &AccountRoleDTO{ID: role.ID, Name: role.Name}
		}
		return err
	})
	if err != nil {
		return AccountDTO{}, err
	}
	return out, nil
}

// GroupAccount returns one person with the Group role and the Jabatan of each active Company. It reads one Company after
// the other, because row level security has no bypass (ADR 0025). Errors: errAccountNotFound.
func (s *Service) GroupAccount(ctx context.Context, caller actor.Actor, id uuid.UUID) (GroupAccountDTO, error) {
	var out GroupAccountDTO
	var active []company.Company
	err := s.onTarget(ctx, caller, id, func(ctx context.Context, tx pgx.Tx, target accessTarget) (err error) {
		if out.AccountProfile, err = profileOf(ctx, tx, caller, target); err != nil {
			return err
		}
		roles, err := s.rights.GroupRolesOf(ctx, tx, []uuid.UUID{id})
		if err != nil {
			return err
		}
		if role, held := roles[id]; held {
			out.GroupRole = &AccountGroupRoleDTO{ID: role.ID, Name: role.Name, IsSystem: role.System}
		}
		active, err = s.companies.ListActiveOf(ctx, tx, target.companies)
		return err
	})
	if err != nil {
		return GroupAccountDTO{}, err
	}
	err = db.InCompanies(ctx, s.pool, func(ctx context.Context, _ pgx.Tx, companies *db.Companies) error {
		out.Roles = make([]AccountCompanyRoleDTO, 0, len(active)) // the transaction can run again
		for _, one := range active {
			err := companies.In(ctx, one.ID, func(ctx context.Context, tx pgx.Tx) error {
				roles, err := s.rights.CompanyRolesOf(ctx, tx, one.ID, []uuid.UUID{id})
				if role, held := roles[id]; held { // it can be gone since the first transaction
					out.Roles = append(out.Roles, AccountCompanyRoleDTO{
						CompanyID: one.ID, CompanyName: one.Name, RoleID: role.ID, RoleName: role.Name,
					})
				}
				return err
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return GroupAccountDTO{}, err
	}
	return out, nil
}

// profileOf tells a Company about an Employee of its own only (BR17).
func profileOf(ctx context.Context, tx pgx.Tx, caller actor.Actor, target accessTarget) (AccountProfile, error) {
	profile, err := findProfile(ctx, tx, target.account.ID)
	profile.NameFromEmployee = target.employee != nil &&
		(caller.CompanyID == uuid.Nil() || target.employee.CompanyID == caller.CompanyID)
	return profile, err
}

// ChangeAccount writes the name and the email that were sent, for both modes. Without a new value it writes nothing and
// keeps the version. A sent email counts with the adds (S15). Errors: rate_limited, unavailable, errAccountNotFound,
// permission_denied, errAccountClosed, errStaleVersion, errNameFromEmployee, errEmailTaken.
func (s *Service) ChangeAccount(ctx context.Context, caller actor.Actor, id uuid.UUID, in AccountChange) (AccountProfile, error) {
	if in.Email != nil {
		if err := s.countEmail(ctx, caller); err != nil {
			return AccountProfile{}, err
		}
	}
	var out AccountProfile
	err := s.changeTarget(ctx, caller, id, func(ctx context.Context, tx pgx.Tx, target accessTarget) error {
		if err := changeable(target.account, in.Version); err != nil {
			return err
		}
		before, err := profileOf(ctx, tx, caller, target)
		if err != nil {
			return err
		}
		out = merged(before, in)
		changed := changedFields(before, out)
		if len(changed) == 0 {
			return nil
		}
		if before.Name != out.Name && target.employee != nil {
			return errNameFromEmployee
		}
		out.Version, err = updateProfile(ctx, tx, store.UpdateAccountProfileParams{
			ID: id, Version: in.Version, DisplayName: out.Name, Email: out.Email,
		})
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Actor: caller, Action: actionAccountChanged, EntityID: id, Changed: changed})
	})
	if err != nil {
		return AccountProfile{}, err
	}
	return out, nil
}

// changeable checks the locked Account before a change (D12).
func changeable(account signInAccount, version int32) error {
	switch {
	case !account.Active:
		return errAccountClosed
	case account.Version != version:
		return errStaleVersion
	}
	return nil
}

// merged puts the sent fields over the present ones. An empty email removes it.
func merged(before AccountProfile, in AccountChange) AccountProfile {
	next := before
	if in.Name != nil {
		next.Name = *in.Name
	}
	if in.Email != nil {
		next.Email = optional(*in.Email)
	}
	return next
}

// changedFields names the fields with another value, never the value (S28).
func changedFields(before, after AccountProfile) []string {
	var names []string
	if before.Name != after.Name {
		names = append(names, "name")
	}
	if (before.Email == nil) != (after.Email == nil) || before.Email != nil && *before.Email != *after.Email {
		names = append(names, "email")
	}
	return names
}

// optional stores an empty text as NULL.
func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
