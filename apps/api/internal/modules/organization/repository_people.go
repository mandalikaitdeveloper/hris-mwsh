package organization

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/organization/internal/store"
)

func companyRolesOfAccounts(
	ctx context.Context, tx pgx.Tx, companyID uuid.UUID, accountIDs []uuid.UUID,
) (map[uuid.UUID]HeldRole, error) {
	rows, err := store.New(tx).ListCompanyRolesOfAccounts(ctx, store.ListCompanyRolesOfAccountsParams{
		CompanyID: companyID, AccountIds: accountIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("list company roles of accounts: %w", err)
	}
	roles := make(map[uuid.UUID]HeldRole, len(rows))
	for _, row := range rows {
		roles[row.AccountID] = HeldRole{ID: row.RoleID, Name: row.Name}
	}
	return roles, nil
}

func groupRolesOfAccounts(ctx context.Context, tx pgx.Tx, accountIDs []uuid.UUID) (map[uuid.UUID]HeldGroupRole, error) {
	rows, err := store.New(tx).ListGroupRolesOfAccounts(ctx, accountIDs)
	if err != nil {
		return nil, fmt.Errorf("list group roles of accounts: %w", err)
	}
	roles := make(map[uuid.UUID]HeldGroupRole, len(rows))
	for _, row := range rows {
		roles[row.AccountID] = HeldGroupRole{ID: row.RoleID, Name: row.Name, System: row.IsSystem}
	}
	return roles, nil
}

func accountsWithCompanyRole(ctx context.Context, tx pgx.Tx, companyID uuid.UUID) ([]uuid.UUID, error) {
	ids, err := store.New(tx).ListAccountsWithCompanyRole(ctx, companyID)
	if err != nil {
		return nil, fmt.Errorf("list accounts with a company role: %w", err)
	}
	return ids, nil
}
