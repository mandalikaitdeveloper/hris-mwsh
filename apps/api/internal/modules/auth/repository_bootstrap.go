package auth

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
)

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
