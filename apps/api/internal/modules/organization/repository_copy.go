package organization

import (
	"context"
	"fmt"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/organization/internal/store"
	"hris/api/internal/platform/permission"
)

func listCopiedRoles(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) ([]copiedRole, error) {
	rows, err := store.New(tx).ListCompanyRoles(ctx, companyID)
	if err != nil {
		return nil, fmt.Errorf("list company roles to copy: %w", err)
	}
	return each(rows, func(row store.ListCompanyRolesRow) copiedRole {
		keys := ofScope(each(row.Keys, func(name string) permission.Key { return permission.Key(name) }), permission.Company)
		slices.Sort(keys)
		return copiedRole{
			ID: row.ID, DivisionID: row.DivisionID, PositionID: row.PositionID, PositionName: row.PositionName, Keys: keys,
		}
	}), nil
}

func insertDivisions(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, divisions []plannedDivision) error {
	params := store.InsertDivisionsParams{CompanyID: companyID}
	for _, one := range divisions {
		params.Ids = append(params.Ids, one.id)
		params.ParentIds = append(params.ParentIds, one.parentID)
		params.Names = append(params.Names, one.name)
	}
	if err := store.New(tx).InsertDivisions(ctx, params); err != nil {
		return fmt.Errorf("insert copied divisions: %w", divisionWriteError(err))
	}
	return nil
}

func insertCompanyRoles(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, roles []plannedRole) error {
	params := store.InsertCompanyRolesParams{CompanyID: companyID}
	for _, one := range roles {
		params.Ids = append(params.Ids, one.id)
		params.DivisionIds = append(params.DivisionIds, one.divisionID)
		params.PositionIds = append(params.PositionIds, one.source.PositionID)
	}
	if err := store.New(tx).InsertCompanyRoles(ctx, params); err != nil {
		return fmt.Errorf("insert copied company roles: %w", err)
	}
	return nil
}

// insertCopiedKeys returns the number of Jabatan that got a right.
func insertCopiedKeys(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, roles []plannedRole) (int, error) {
	params := store.InsertKeysOfCompanyRolesParams{CompanyID: companyID}
	withKeys := 0
	for _, one := range roles {
		if len(one.source.Keys) > 0 {
			withKeys++
		}
		for _, key := range one.source.Keys {
			params.RoleIds = append(params.RoleIds, one.id)
			params.Keys = append(params.Keys, string(key))
		}
	}
	if err := store.New(tx).InsertKeysOfCompanyRoles(ctx, params); err != nil {
		return 0, fmt.Errorf("insert copied keys: %w", err)
	}
	return withKeys, nil
}
