package auth

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
)

// accountProfile returns the username and the name of an Account without an Employee, which may be empty.
func accountProfile(ctx context.Context, tx pgx.Tx, id uuid.UUID) (username, displayName string, err error) {
	row, err := store.New(tx).GetAccountProfile(ctx, id)
	if err != nil {
		return "", "", fmt.Errorf("get account profile: %w", err)
	}
	if row.DisplayName != nil {
		displayName = *row.DisplayName
	}
	return row.Username, displayName, nil
}

func accountCompanyIDs(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) ([]uuid.UUID, error) {
	ids, err := store.New(tx).ListAccountCompanyIDs(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("list companies of the account: %w", err)
	}
	return ids, nil
}
