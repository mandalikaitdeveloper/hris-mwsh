package auth

import (
	"context"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/permission"
)

const (
	actionAccountAdded = "auth.account_added"

	// S15: new people and changed emails together, per Account of the caller. A taken email is an answer about
	// somebody, so nobody may ask often.
	emailAttempts = 30
	emailWindow   = time.Minute
)

// newPerson is a new Account with its first roles, for both modes. In the Company mode roles holds the own Company only.
type newPerson struct {
	name        string
	email       *string
	roles       []NewAccountRole
	groupRoleID *uuid.UUID
	reason      organization.Reason
}

// AddAccount makes an Account without a password, gives it each role, and makes its activation link, all in one
// transaction (BR16). The token is in this answer only. Errors: rate_limited, unavailable, errEmailTaken,
// errNoUsername, permission_denied, and the errors of a give of the module organization.
func (s *Service) AddAccount(ctx context.Context, caller actor.Actor, in newPerson) (NewAccountDTO, error) {
	if err := s.countEmail(ctx, caller); err != nil {
		return NewAccountDTO{}, err
	}
	id := uuid.NewV7()
	var out NewAccountDTO
	err := db.InCompanies(ctx, s.pool, func(ctx context.Context, tx pgx.Tx, companies *db.Companies) error {
		// The link comes after the roles, so it holds the rights that they give. Each give keeps its role locked.
		held := linkRights{Companies: map[uuid.UUID][]permission.Key{}}
		// The first lock of each give (N4). It also puts the adds in order.
		if err := s.lockSystemRole(ctx, tx); err != nil {
			return err
		}
		if err := createAccount(ctx, tx, id, in); err != nil {
			return err
		}
		for _, role := range in.roles {
			if role.CompanyID == uuid.Nil() {
				return organization.ErrCompanyNotFound
			}
			err := companies.In(ctx, role.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
				err := s.giveCompanyRole(ctx, tx, caller, organization.CompanyRoleGrant{
					CompanyID: role.CompanyID, AccountID: id, RoleID: role.RoleID, Reason: in.reason,
				})
				if err != nil {
					return err
				}
				given, err := s.rights.CompanyRights(ctx, tx, role.CompanyID, id)
				if len(given.Keys) > 0 {
					held.Companies[role.CompanyID] = given.Keys
				}
				return err
			})
			if err != nil {
				return err
			}
		}
		if in.groupRoleID != nil {
			grant := organization.GroupRoleGrant{AccountID: id, RoleID: *in.groupRoleID, Reason: in.reason}
			if err := s.giveGroupRole(ctx, tx, caller, grant); err != nil {
				return err
			}
			given, err := s.rights.GroupRights(ctx, tx, id)
			if err != nil {
				return err
			}
			held.Group = given.Keys // nobody gives the system role here (AB5)
		}
		finish := func(ctx context.Context, tx pgx.Tx) (err error) {
			out, err = finishAdd(ctx, tx, caller, id, held)
			return err
		}
		if caller.CompanyID == uuid.Nil() {
			return finish(ctx, tx)
		}
		return companies.In(ctx, caller.CompanyID, finish) // the entries belong to that Company
	})
	if err != nil {
		return NewAccountDTO{}, err
	}
	return out, nil
}

// countEmail counts one add or one changed email of the caller. It runs before the transaction, so a refused call holds
// no lock. Errors: rate_limited, unavailable.
func (s *Service) countEmail(ctx context.Context, caller actor.Actor) error {
	return s.limiter.Allow(ctx, s.limiter.NewKey("person-email", caller.AccountID.String()), emailAttempts, emailWindow)
}

// createAccount takes the first free username of the name (BR21). The unique constraint decides: when another writer
// took the username, the next form follows.
func createAccount(ctx context.Context, tx pgx.Tx, id uuid.UUID, in newPerson) error {
	taken, err := takenUsernames(ctx, tx)
	if err != nil {
		return err
	}
	for {
		username, free := newUsername(in.name, func(candidate string) bool { return taken[candidate] })
		if !free {
			return errNoUsername
		}
		added, err := insertNewAccount(ctx, tx, store.InsertNewAccountParams{
			ID: id, Username: username, Email: in.email, DisplayName: in.name,
		})
		if err != nil || added {
			return err
		}
		taken[username] = true
	}
}

func finishAdd(ctx context.Context, tx pgx.Tx, caller actor.Actor, id uuid.UUID, held linkRights) (NewAccountDTO, error) {
	err := audit.Record(ctx, tx, audit.Entry{Actor: caller, Action: actionAccountAdded, EntityID: id})
	if err != nil {
		return NewAccountDTO{}, err
	}
	link, err := newAccessLink(ctx, tx, caller, signInAccount{ID: id, Active: true}, held)
	if err != nil {
		return NewAccountDTO{}, err
	}
	profile, err := findProfile(ctx, tx, id)
	return NewAccountDTO{Account: profile, Link: link}, err
}

// lockSystemRole is the first lock of each operation that gives or takes a role, before the Account (N4).
func (s *Service) lockSystemRole(ctx context.Context, tx pgx.Tx) error {
	_, err := s.rights.LockSystemRole(ctx, tx)
	return err
}

// giveCompanyRole refuses the nil UUID, which organization reads as "take the Jabatan away".
func (s *Service) giveCompanyRole(ctx context.Context, tx pgx.Tx, caller actor.Actor, in organization.CompanyRoleGrant) error {
	if in.RoleID == uuid.Nil() {
		return organization.ErrRoleNotFound
	}
	return s.rights.GiveCompanyRole(ctx, tx, caller, in)
}

func (s *Service) giveGroupRole(ctx context.Context, tx pgx.Tx, caller actor.Actor, in organization.GroupRoleGrant) error {
	if in.RoleID == uuid.Nil() {
		return organization.ErrGroupRoleNotFound
	}
	return s.rights.GiveGroupRole(ctx, tx, caller, in)
}

// GiveAccountRole gives or replaces the Jabatan of a person in one Company (BR10). version is the one of the Account that
// the page read. The same Jabatan changes nothing. Errors: errAccountNotFound, permission_denied, errAccountClosed,
// errStaleVersion, and the errors of organization.GiveCompanyRole.
func (s *Service) GiveAccountRole(ctx context.Context, caller actor.Actor, in organization.CompanyRoleGrant, version int32) (ChangedRoleDTO, error) {
	var out ChangedRoleDTO
	err := s.changeRole(ctx, caller, in.AccountID, in.CompanyID, func(ctx context.Context, tx pgx.Tx, target accessTarget) error {
		if err := changeable(target.account, version); err != nil {
			return err
		}
		before, err := s.rights.CompanyRolesOf(ctx, tx, in.CompanyID, []uuid.UUID{in.AccountID})
		if err != nil {
			return err
		}
		if err := s.giveCompanyRole(ctx, tx, caller, in); err != nil {
			return err
		}
		after, err := s.rights.CompanyRolesOf(ctx, tx, in.CompanyID, []uuid.UUID{in.AccountID})
		if err != nil {
			return err
		}
		given := after[in.AccountID]
		out = ChangedRoleDTO{ID: given.ID, Name: given.Name, Version: version}
		if before[in.AccountID].ID != given.ID {
			out.Version, err = raiseVersion(ctx, tx, in.AccountID, version)
		}
		return err
	})
	if err != nil {
		return ChangedRoleDTO{}, err
	}
	return out, nil
}

// TakeAccountRole takes the Jabatan of a person in one Company. A closed Account can lose it too. Errors:
// errAccountNotFound, permission_denied, errStaleVersion, and the errors of organization.TakeCompanyRole.
func (s *Service) TakeAccountRole(ctx context.Context, caller actor.Actor, in organization.CompanyRoleRemoval, version int32) error {
	return s.changeRole(ctx, caller, in.AccountID, in.CompanyID, func(ctx context.Context, tx pgx.Tx, target accessTarget) error {
		if target.account.Version != version {
			return errStaleVersion
		}
		if err := s.rights.TakeCompanyRole(ctx, tx, caller, in); err != nil {
			return err
		}
		_, err := raiseVersion(ctx, tx, in.AccountID, version)
		return err
	})
}

// GiveAccountGroupRole gives or replaces the Group role of a person. The rest is as for GiveAccountRole. Errors:
// errAccountNotFound, permission_denied, errAccountClosed, errStaleVersion, and the errors of organization.GiveGroupRole.
func (s *Service) GiveAccountGroupRole(ctx context.Context, caller actor.Actor, in organization.GroupRoleGrant, version int32) (ChangedRoleDTO, error) {
	var out ChangedRoleDTO
	err := s.changeRole(ctx, caller, in.AccountID, uuid.Nil(), func(ctx context.Context, tx pgx.Tx, target accessTarget) error {
		if err := changeable(target.account, version); err != nil {
			return err
		}
		before, err := s.rights.GroupRolesOf(ctx, tx, []uuid.UUID{in.AccountID})
		if err != nil {
			return err
		}
		if err := s.giveGroupRole(ctx, tx, caller, in); err != nil {
			return err
		}
		after, err := s.rights.GroupRolesOf(ctx, tx, []uuid.UUID{in.AccountID})
		if err != nil {
			return err
		}
		given := after[in.AccountID]
		out = ChangedRoleDTO{ID: given.ID, Name: given.Name, Version: version}
		if before[in.AccountID].ID != given.ID {
			out.Version, err = raiseVersion(ctx, tx, in.AccountID, version)
		}
		return err
	})
	if err != nil {
		return ChangedRoleDTO{}, err
	}
	return out, nil
}

// TakeAccountGroupRole takes the Group role of a person. A closed Account can lose it too. Errors: errAccountNotFound,
// permission_denied, errStaleVersion, and the errors of organization.TakeGroupRole.
func (s *Service) TakeAccountGroupRole(ctx context.Context, caller actor.Actor, in organization.GroupRoleRemoval, version int32) error {
	return s.changeRole(ctx, caller, in.AccountID, uuid.Nil(), func(ctx context.Context, tx pgx.Tx, target accessTarget) error {
		if target.account.Version != version {
			return errStaleVersion
		}
		if err := s.rights.TakeGroupRole(ctx, tx, caller, in); err != nil {
			return err
		}
		_, err := raiseVersion(ctx, tx, in.AccountID, version)
		return err
	})
}

// changeRole runs a give or a take with its locks in the one order: the system role, then the Account (N4). shown is the
// Company of the Jabatan. In the Company mode it is the Company of the caller, which organization checks again.
func (s *Service) changeRole(ctx context.Context, caller actor.Actor, accountID, shown uuid.UUID, fn targetAction) error {
	return s.changePlanned(ctx, targetPlan{caller: caller, accountID: accountID, shown: shown, first: s.lockSystemRole}, fn)
}
