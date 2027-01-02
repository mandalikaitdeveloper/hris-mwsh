package organization

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/organization/internal/store"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/permission"
)

// lockStructure is the first lock of each change of the structure of a Company. The rules over several rows, the
// cycle and the limits, hold only under it (D14).
func lockStructure(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) error {
	if err := store.New(tx).LockStructure(ctx, companyID); err != nil {
		return fmt.Errorf("lock structure: %w", err)
	}
	return nil
}

func listDivisions(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) ([]DivisionDTO, error) {
	rows, err := store.New(tx).ListDivisions(ctx, companyID)
	if err != nil {
		return nil, fmt.Errorf("list divisions: %w", err)
	}
	return each(rows, toDivision), nil
}

func insertDivision(ctx context.Context, tx pgx.Tx, params store.InsertDivisionParams) (DivisionDTO, error) {
	row, err := store.New(tx).InsertDivision(ctx, params)
	if err != nil {
		return DivisionDTO{}, fmt.Errorf("insert division: %w", divisionWriteError(err))
	}
	return toDivision(store.ListDivisionsRow(row)), nil
}

// updateDivision changes the row only when it still has the version that the caller read. The caller knows that the row
// exists.
func updateDivision(ctx context.Context, tx pgx.Tx, params store.UpdateDivisionParams) (DivisionDTO, error) {
	row, err := store.New(tx).UpdateDivision(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return DivisionDTO{}, ErrStaleVersion
	}
	if err != nil {
		return DivisionDTO{}, fmt.Errorf("update division: %w", divisionWriteError(err))
	}
	return toDivision(store.ListDivisionsRow(row)), nil
}

func divisionWriteError(err error) error {
	switch {
	case db.IsConstraint(err, "divisions_company_id_parent_id_name_uq"):
		return ErrNameTaken
	case db.IsConstraint(err, "divisions_company_id_parent_id_fk"):
		return ErrParentNotFound
	case db.IsConstraint(err, "divisions_parent_id_ck"):
		return ErrDivisionCycle
	}
	return err
}

func deleteDivision(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) error {
	count, err := store.New(tx).DeleteDivision(ctx, store.DeleteDivisionParams{CompanyID: companyID, ID: id})
	if db.IsConstraint(err, "divisions_company_id_parent_id_fk") || db.IsConstraint(err, "company_roles_company_id_division_id_fk") {
		return ErrDivisionInUse
	}
	if err != nil {
		return fmt.Errorf("delete division: %w", err)
	}
	if count == 0 {
		return ErrDivisionNotFound
	}
	return nil
}

func listCompanyRoles(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) ([]CompanyRoleDTO, error) {
	rows, err := store.New(tx).ListCompanyRoles(ctx, companyID)
	if err != nil {
		return nil, fmt.Errorf("list company roles: %w", err)
	}
	return each(rows, toCompanyRole), nil
}

func countCompanyRoles(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) (int64, error) {
	count, err := store.New(tx).CountCompanyRoles(ctx, companyID)
	if err != nil {
		return 0, fmt.Errorf("count company roles: %w", err)
	}
	return count, nil
}

func insertCompanyRole(ctx context.Context, tx pgx.Tx, params store.InsertCompanyRoleParams) (CompanyRoleDTO, error) {
	row, err := store.New(tx).InsertCompanyRole(ctx, params)
	switch {
	case db.IsConstraint(err, "company_roles_company_id_division_id_position_id_uq"):
		return CompanyRoleDTO{}, ErrRoleExists
	case db.IsConstraint(err, "company_roles_company_id_division_id_fk"):
		return CompanyRoleDTO{}, ErrDivisionNotFound
	case db.IsConstraint(err, "company_roles_position_id_fk"):
		return CompanyRoleDTO{}, ErrPositionNotFound
	case err != nil:
		return CompanyRoleDTO{}, fmt.Errorf("insert company role: %w", err)
	}
	return CompanyRoleDTO{
		ID: row.ID, DivisionID: row.DivisionID, PositionID: row.PositionID, PositionName: row.PositionName, Version: row.Version,
	}, nil
}

// lockCompanyRole keeps the Jabatan as it is until the end of the transaction: nobody receives it, and nobody changes
// its rights.
func lockCompanyRole(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) (store.LockCompanyRoleRow, error) {
	row, err := store.New(tx).LockCompanyRole(ctx, store.LockCompanyRoleParams{CompanyID: companyID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.LockCompanyRoleRow{}, ErrRoleNotFound
	}
	if err != nil {
		return store.LockCompanyRoleRow{}, fmt.Errorf("lock company role: %w", err)
	}
	return row, nil
}

// storedKeysOf returns every stored key of the Jabatan, sorted, also one that the registry does not know.
func storedKeysOf(ctx context.Context, tx pgx.Tx, companyID, roleID uuid.UUID) ([]permission.Key, error) {
	rows, err := store.New(tx).ListKeysOfCompanyRole(ctx, store.ListKeysOfCompanyRoleParams{CompanyID: companyID, RoleID: roleID})
	if err != nil {
		return nil, fmt.Errorf("list keys of company role: %w", err)
	}
	return each(rows, func(name string) permission.Key { return permission.Key(name) }), nil
}

func removeCompanyKeys(ctx context.Context, tx pgx.Tx, companyID, roleID uuid.UUID, keys []permission.Key) error {
	err := store.New(tx).DeleteKeysOfCompanyRole(ctx, store.DeleteKeysOfCompanyRoleParams{
		CompanyID: companyID, RoleID: roleID, Keys: keyNames(keys),
	})
	if err != nil {
		return fmt.Errorf("remove keys of company role: %w", err)
	}
	return nil
}

func deleteCompanyRole(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) error {
	count, err := store.New(tx).DeleteCompanyRole(ctx, store.DeleteCompanyRoleParams{CompanyID: companyID, ID: id})
	if db.IsConstraint(err, "account_company_roles_company_id_role_id_fk") {
		return ErrRoleInUse
	}
	if db.IsConstraint(err, "employee_roles_company_id_role_id_fk") {
		return ErrRoleInHistory
	}
	if err != nil {
		return fmt.Errorf("delete company role: %w", err)
	}
	if count == 0 {
		return ErrRoleNotFound
	}
	return nil
}
