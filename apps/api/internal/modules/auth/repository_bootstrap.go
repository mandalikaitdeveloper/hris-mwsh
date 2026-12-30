package auth

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
)

// lockSystemRole locks the one row of the system role until the end of the transaction.
func lockSystemRole(ctx context.Context, tx pgx.Tx) (store.LockSystemRoleRow, error) {
	row, err := store.New(tx).LockSystemRole(ctx)
	if err != nil {
		return store.LockSystemRoleRow{}, fmt.Errorf("lock the system role: %w", err)
	}
	return row, nil
}

func setSystemRoleFirstHeld(ctx context.Context, tx pgx.Tx, roleID uuid.UUID) error {
	if err := store.New(tx).SetSystemRoleFirstHeld(ctx, roleID); err != nil {
		return fmt.Errorf("mark the system role as held: %w", err)
	}
	return nil
}

func takenUsernames(ctx context.Context, tx pgx.Tx) (map[string]bool, error) {
	names, err := store.New(tx).ListUsernames(ctx)
	if err != nil {
		return nil, fmt.Errorf("list usernames: %w", err)
	}
	taken := make(map[string]bool, len(names))
	for _, name := range names {
		taken[name] = true
	}
	return taken, nil
}

func insertAccount(ctx context.Context, tx pgx.Tx, params store.InsertAccountParams) error {
	if err := store.New(tx).InsertAccount(ctx, params); err != nil {
		return fmt.Errorf("insert account: %w", err)
	}
	return nil
}

func insertGroupRole(ctx context.Context, tx pgx.Tx, accountID, roleID uuid.UUID) error {
	err := store.New(tx).InsertGroupRole(ctx, store.InsertGroupRoleParams{AccountID: accountID, RoleID: roleID})
	if err != nil {
		return fmt.Errorf("give group role: %w", err)
	}
	return nil
}
