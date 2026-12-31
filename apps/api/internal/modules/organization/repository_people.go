package organization

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/organization/internal/store"
	"hris/api/internal/platform/permission"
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

func setupStateOf(ctx context.Context, tx pgx.Tx, companyID uuid.UUID, known []permission.Key) (SetupState, error) {
	hasRole, err := store.New(tx).HasCompanyRole(ctx, companyID)
	if err != nil {
		return SetupState{}, fmt.Errorf("look for a company role: %w", err)
	}
	ids, err := store.New(tx).ListAccountsWithCompanyRight(ctx, store.ListAccountsWithCompanyRightParams{
		CompanyID: companyID, KnownKeys: keyNames(known),
	})
	if err != nil {
		return SetupState{}, fmt.Errorf("list accounts with a company right: %w", err)
	}
	return SetupState{HasRole: hasRole, AccountsWithRight: ids}, nil
}
