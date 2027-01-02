package organization

import (
	"context"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/permission"
)

// CompanyRole returns the rights page of a Jabatan. Errors: ErrCompanyNotFound, ErrRoleNotFound.
func (s *Service) CompanyRole(ctx context.Context, caller actor.Actor, companyID, id uuid.UUID) (CompanyRoleRightsDTO, error) {
	var out CompanyRoleRightsDTO
	err := db.ListRead(ctx, s.pool, companyID, s.inPlace(caller, companyID, func(ctx context.Context, tx pgx.Tx) error {
		by, err := s.currentGiver(ctx, tx, caller, companyID)
		if err != nil {
			return err
		}
		out, err = s.companyRolePage(ctx, tx, by, companyID, id)
		return err
	}))
	return out, err
}

func (s *Service) companyRolePage(ctx context.Context, tx pgx.Tx, by giver, companyID, id uuid.UUID) (CompanyRoleRightsDTO, error) {
	role, err := getCompanyRole(ctx, tx, companyID, id)
	if err != nil {
		return CompanyRoleRightsDTO{}, err
	}
	stored, err := storedKeysOf(ctx, tx, companyID, id)
	if err != nil {
		return CompanyRoleRightsDTO{}, err
	}
	holderIDs, err := companyRoleHolders(ctx, tx, companyID, id)
	if err != nil {
		return CompanyRoleRightsDTO{}, err
	}
	holders, err := s.namesOf(ctx, tx, holderIDs)
	if err != nil {
		return CompanyRoleRightsDTO{}, err
	}
	own := slices.Contains(by.companyRoleIDs, id)
	return CompanyRoleRightsDTO{
		ID: id, DivisionID: role.DivisionID, DivisionName: role.DivisionName,
		PositionID: role.PositionID, PositionName: role.PositionName,
		RoleRights: RoleRights{
			Modules: catalog(permission.Company, func(key permission.Key) bool {
				return !own && by.mayMoveCompanyKeys([]permission.Key{key})
			}),
			Keys: keyNames(ofScope(stored, permission.Company)), IsOwn: own,
			PeopleCount: int(role.PeopleCount), Holders: holders, Version: role.Version,
		},
	}, nil
}

// namesOf keeps the order of the ids. An Account that the function of the wiring does not know is left out.
func (s *Service) namesOf(ctx context.Context, tx pgx.Tx, accountIDs []uuid.UUID) ([]RoleHolderDTO, error) {
	holders := []RoleHolderDTO{}
	names, err := s.holderNames(ctx, tx, accountIDs)
	if err != nil {
		return nil, err
	}
	for _, id := range accountIDs {
		if one, known := names[id]; known {
			holders = append(holders, RoleHolderDTO{AccountID: id, Name: one.Name, Username: one.Username})
		}
	}
	return holders, nil
}

// SetCompanyRoleKeys replaces the rights of a Jabatan. Each holder has them from the next request on (BR13). Without a
// difference it writes nothing. Errors: ErrCompanyNotFound, ErrRoleNotFound, ErrStaleVersion, validation_failed at
// "keys", and permission_denied by flow.md → Who may give which right.
func (s *Service) SetCompanyRoleKeys(
	ctx context.Context, caller actor.Actor, companyID, id uuid.UUID, in RoleKeysInput,
) (CompanyRoleRightsDTO, error) {
	wanted, err := in.wanted(permission.Company)
	if err != nil {
		return CompanyRoleRightsDTO{}, err
	}
	if !in.Reason.Known() {
		return CompanyRoleRightsDTO{}, ErrReasonRequired
	}
	var out CompanyRoleRightsDTO
	err = db.InCompany(ctx, s.pool, companyID, s.inPlace(caller, companyID, func(ctx context.Context, tx pgx.Tx) error {
		role, err := lockCompanyRole(ctx, tx, companyID, id)
		if err != nil {
			return err
		}
		by, err := s.currentGiver(ctx, tx, caller, companyID)
		if err != nil {
			return err
		}
		stored, err := storedKeysOf(ctx, tx, companyID, id)
		if err != nil {
			return err
		}
		change := differenceOf(stored, wanted)
		if err := by.mayChangeCompanyRole(id, change.moved()); err != nil {
			return err
		}
		if role.Version != in.Version {
			return ErrStaleVersion
		}
		if err := saveCompanyKeys(ctx, tx, at(caller, companyID), id, change, in.Reason); err != nil {
			return err
		}
		out, err = s.companyRolePage(ctx, tx, by, companyID, id)
		return err
	}))
	return out, err
}

// saveCompanyKeys writes the difference with its audit entry. The caller is bound to the Company of the Jabatan.
func saveCompanyKeys(ctx context.Context, tx pgx.Tx, caller actor.Actor, id uuid.UUID, change keyChange, reason Reason) error {
	if len(change.moved()) == 0 {
		return nil
	}
	if err := removeCompanyKeys(ctx, tx, caller.CompanyID, id, change.removed); err != nil {
		return err
	}
	if err := addCompanyKeys(ctx, tx, caller.CompanyID, id, change.added); err != nil {
		return err
	}
	if err := raiseCompanyRoleVersion(ctx, tx, caller.CompanyID, id); err != nil {
		return err
	}
	return audit.Record(ctx, tx, audit.Entry{
		Actor: caller, Action: "organization.role_keys_changed", EntityID: id, Changed: []string{"keys"},
		Details: change.details(reason),
	})
}

// keyChange is the difference between the stored and the wanted rights of one role.
type keyChange struct {
	added, removed []permission.Key
}

func differenceOf(stored, wanted []permission.Key) keyChange {
	without := func(all, other []permission.Key) []permission.Key {
		return slices.DeleteFunc(slices.Clone(all), func(key permission.Key) bool { return slices.Contains(other, key) })
	}
	return keyChange{added: without(wanted, stored), removed: without(stored, wanted)}
}

func (c keyChange) moved() []permission.Key { return slices.Concat(c.added, c.removed) }

func (c keyChange) details(reason Reason) map[string]any {
	return map[string]any{"added_keys": keyNames(c.added), "removed_keys": keyNames(c.removed), "reason": reason}
}
