package auth

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
)

// Each function deletes one batch of ended rows and returns its size.

func deleteEndedHandoffKeys(ctx context.Context, tx pgx.Tx, params store.DeleteEndedHandoffKeysParams) (int64, error) {
	rows, err := store.New(tx).DeleteEndedHandoffKeys(ctx, params)
	if err != nil {
		return 0, fmt.Errorf("delete ended handoff keys: %w", err)
	}
	return rows, nil
}

func deleteEndedSessions(ctx context.Context, tx pgx.Tx, params store.DeleteEndedSessionsParams) (int64, error) {
	rows, err := store.New(tx).DeleteEndedSessions(ctx, params)
	if err != nil {
		return 0, fmt.Errorf("delete ended sessions: %w", err)
	}
	return rows, nil
}

func deleteEndedAccessLinks(ctx context.Context, tx pgx.Tx, params store.DeleteEndedAccessLinksParams) (int64, error) {
	rows, err := store.New(tx).DeleteEndedAccessLinks(ctx, params)
	if err != nil {
		return 0, fmt.Errorf("delete ended access links: %w", err)
	}
	return rows, nil
}

func deleteEndedTrustedDevices(
	ctx context.Context, tx pgx.Tx, params store.DeleteEndedTrustedDevicesParams,
) (int64, error) {
	rows, err := store.New(tx).DeleteEndedTrustedDevices(ctx, params)
	if err != nil {
		return 0, fmt.Errorf("delete ended trusted devices: %w", err)
	}
	return rows, nil
}

func deleteEndedChallenges(ctx context.Context, tx pgx.Tx, params store.DeleteEndedChallengesParams) (int64, error) {
	rows, err := store.New(tx).DeleteEndedChallenges(ctx, params)
	if err != nil {
		return 0, fmt.Errorf("delete ended challenges: %w", err)
	}
	return rows, nil
}
