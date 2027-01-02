package organization

import (
	"context"
	"errors"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/company"
	"hris/api/internal/modules/organization/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
)

// Each method of this file serves both modes. In the Company mode companyID is the checked Company of the caller. In the
// Group mode it comes from the path, and the method checks it (ADR 0008).

type work = func(ctx context.Context, tx pgx.Tx) error

// Structure returns the whole tree with its Jabatan, and the Positions. Errors: ErrCompanyNotFound.
func (s *Service) Structure(ctx context.Context, caller actor.Actor, companyID uuid.UUID) (OrganizationDTO, error) {
	var out OrganizationDTO
	err := db.ListRead(ctx, s.pool, companyID, s.inPlace(caller, companyID, func(ctx context.Context, tx pgx.Tx) (err error) {
		if out.Divisions, err = listDivisions(ctx, tx, companyID); err != nil {
			return err
		}
		if out.Roles, err = listCompanyRoles(ctx, tx, companyID); err != nil {
			return err
		}
		out.Positions, err = allPositions(ctx, tx)
		return err
	}))
	return out, err
}

// inPlace runs fn after the check of the Company. An actor of a Company is bound to it (S09).
func (s *Service) inPlace(caller actor.Actor, companyID uuid.UUID, fn work) work {
	return func(ctx context.Context, tx pgx.Tx) error {
		if caller.CompanyID != uuid.Nil() {
			if caller.CompanyID != companyID {
				return ErrCompanyNotFound
			}
			return fn(ctx, tx) // the Authenticator checked it for this request
		}
		if err := s.requireActive(ctx, tx, companyID); err != nil {
			return err
		}
		return fn(ctx, tx)
	}
}

// requireActive checks a Company that a request of the Group names. Errors: ErrCompanyNotFound.
func (s *Service) requireActive(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) error {
	found, err := s.companies.Get(ctx, tx, companyID)
	if errors.Is(err, company.ErrNotFound) || err == nil && !found.Active {
		return ErrCompanyNotFound
	}
	return err
}

// changeStructure runs a change of the Divisions or the Jabatan under the lock of the structure.
func (s *Service) changeStructure(ctx context.Context, caller actor.Actor, companyID uuid.UUID, fn work) error {
	return db.InCompany(ctx, s.pool, companyID, s.inPlace(caller, companyID, func(ctx context.Context, tx pgx.Tx) error {
		if err := lockStructure(ctx, tx, companyID); err != nil {
			return err
		}
		return fn(ctx, tx)
	}))
}

// at returns the caller with the Company that a change belongs to, for its audit entry.
func at(caller actor.Actor, companyID uuid.UUID) actor.Actor {
	caller.CompanyID = companyID
	return caller
}

// AddDivision adds a Division at the top or below a parent. Errors: ErrCompanyNotFound, ErrParentNotFound, ErrNameTaken,
// ErrTooManyLevels, ErrTooManyDivisions.
func (s *Service) AddDivision(ctx context.Context, caller actor.Actor, companyID uuid.UUID, in NewDivision) (DivisionDTO, error) {
	var out DivisionDTO
	err := s.changeStructure(ctx, caller, companyID, func(ctx context.Context, tx pgx.Tx) error {
		divisions, err := listDivisions(ctx, tx, companyID)
		if err != nil {
			return err
		}
		if len(divisions) >= maxDivisions {
			return ErrTooManyDivisions
		}
		id := uuid.NewV7()
		if err := treeOf(divisions).checkMove(id, in.ParentID); err != nil {
			return err
		}
		out, err = insertDivision(ctx, tx, store.InsertDivisionParams{
			ID: id, CompanyID: companyID, ParentID: in.ParentID, Name: in.Name,
		})
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Actor: at(caller, companyID), Action: "organization.division_added", EntityID: id})
	})
	return out, err
}

// ChangeDivision renames or moves a Division. Without a difference it writes nothing. Errors: ErrCompanyNotFound,
// ErrDivisionNotFound, ErrStaleVersion, ErrParentNotFound, ErrDivisionCycle, ErrNameTaken, ErrTooManyLevels.
func (s *Service) ChangeDivision(
	ctx context.Context, caller actor.Actor, companyID, id uuid.UUID, in DivisionChange,
) (DivisionDTO, error) {
	var out DivisionDTO
	err := s.changeStructure(ctx, caller, companyID, func(ctx context.Context, tx pgx.Tx) error {
		divisions, err := listDivisions(ctx, tx, companyID)
		if err != nil {
			return err
		}
		index := slices.IndexFunc(divisions, func(one DivisionDTO) bool { return one.ID == id })
		if index < 0 {
			return ErrDivisionNotFound
		}
		out = divisions[index]
		if out.Version != in.Version {
			return ErrStaleVersion
		}
		wanted, changed := in.applyTo(out)
		if len(changed) == 0 {
			return nil
		}
		if err := treeOf(divisions).checkMove(id, wanted.ParentID); err != nil {
			return err
		}
		out, err = updateDivision(ctx, tx, store.UpdateDivisionParams{
			CompanyID: companyID, ID: id, Version: in.Version, ParentID: wanted.ParentID, Name: wanted.Name,
		})
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			Actor: at(caller, companyID), Action: "organization.division_changed", EntityID: id, Changed: changed,
		})
	})
	return out, err
}

// applyTo returns the Division with the sent fields, and the names of the fields that differ.
func (in DivisionChange) applyTo(division DivisionDTO) (DivisionDTO, []string) {
	var changed []string
	if in.Name != nil && *in.Name != division.Name {
		division.Name = *in.Name
		changed = append(changed, "name")
	}
	if in.ParentID.Sent && !sameID(in.ParentID.ID, division.ParentID) {
		division.ParentID = in.ParentID.ID
		changed = append(changed, "parent_id")
	}
	return division, changed
}

func sameID(a, b *uuid.UUID) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// DeleteDivision deletes an empty Division. Errors: ErrCompanyNotFound, ErrDivisionNotFound, ErrDivisionInUse.
func (s *Service) DeleteDivision(ctx context.Context, caller actor.Actor, companyID, id uuid.UUID) error {
	return s.changeStructure(ctx, caller, companyID, func(ctx context.Context, tx pgx.Tx) error {
		if err := deleteDivision(ctx, tx, companyID, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Actor: at(caller, companyID), Action: "organization.division_deleted", EntityID: id})
	})
}

// AddCompanyRole adds a Jabatan without rights. Errors: ErrCompanyNotFound, ErrDivisionNotFound, ErrPositionNotFound,
// ErrRoleExists, ErrTooManyRoles.
func (s *Service) AddCompanyRole(
	ctx context.Context, caller actor.Actor, companyID uuid.UUID, in NewCompanyRole,
) (CompanyRoleDTO, error) {
	var out CompanyRoleDTO
	err := s.changeStructure(ctx, caller, companyID, func(ctx context.Context, tx pgx.Tx) error {
		count, err := countCompanyRoles(ctx, tx, companyID)
		if err != nil {
			return err
		}
		if count >= maxRoles {
			return ErrTooManyRoles
		}
		out, err = insertCompanyRole(ctx, tx, store.InsertCompanyRoleParams{
			ID: uuid.NewV7(), CompanyID: companyID, DivisionID: in.DivisionID, PositionID: in.PositionID,
		})
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			Actor: at(caller, companyID), Action: "organization.role_added", EntityID: out.ID,
			Details: map[string]any{"division_id": in.DivisionID, "position_id": in.PositionID},
		})
	})
	return out, err
}

// DeleteCompanyRole deletes a Jabatan that nobody holds. Its rights go with it, so the caller must be able to take them
// (AB4). Errors: ErrCompanyNotFound, ErrRoleNotFound, ErrRoleInUse,
// ErrRoleInHistory, and permission_denied.
func (s *Service) DeleteCompanyRole(ctx context.Context, caller actor.Actor, companyID, id uuid.UUID) error {
	return s.changeStructure(ctx, caller, companyID, func(ctx context.Context, tx pgx.Tx) error {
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
		if err := by.mayChangeCompanyRole(id, stored); err != nil {
			return err
		}
		if err := removeCompanyKeys(ctx, tx, companyID, id, stored); err != nil {
			return err
		}
		if err := deleteCompanyRole(ctx, tx, companyID, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			Actor: at(caller, companyID), Action: "organization.role_deleted", EntityID: id,
			Details: map[string]any{
				"division_id": role.DivisionID, "position_id": role.PositionID, "removed_keys": keyNames(stored),
			},
		})
	})
}
