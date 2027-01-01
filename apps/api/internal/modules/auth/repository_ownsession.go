package auth

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
)

// accountProfile returns the username and the display name of the Account.
func accountProfile(ctx context.Context, tx pgx.Tx, id uuid.UUID) (username, displayName string, err error) {
	row, err := store.New(tx).GetAccountProfile(ctx, id)
	if err != nil {
		return "", "", fmt.Errorf("get account profile: %w", err)
	}
	return row.Username, row.DisplayName, nil
}
