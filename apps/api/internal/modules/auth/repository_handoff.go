package auth

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
)

func insertHandoffKey(ctx context.Context, tx pgx.Tx, params store.InsertHandoffKeyParams) error {
	if err := store.New(tx).InsertHandoffKey(ctx, params); err != nil {
		return fmt.Errorf("insert handoff key: %w", err)
	}
	return nil
}

// findHandoffKey returns errBadCredentials for a key that no row has for the app.
func findHandoffKey(ctx context.Context, tx pgx.Tx, params store.GetHandoffKeyParams) (store.GetHandoffKeyRow, error) {
	row, err := store.New(tx).GetHandoffKey(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.GetHandoffKeyRow{}, errBadCredentials
	}
	if err != nil {
		return store.GetHandoffKeyRow{}, fmt.Errorf("find handoff key: %w", err)
	}
	return row, nil
}

// lockLiveSession returns the time of the password of a live session. Errors: errBadCredentials.
func lockLiveSession(ctx context.Context, tx pgx.Tx, params store.LockLiveSessionParams) (time.Time, error) {
	passwordAt, err := store.New(tx).LockLiveSession(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, errBadCredentials
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("lock session: %w", err)
	}
	return passwordAt, nil
}

// useHandoffKey returns errBadCredentials for a key that is used or over.
func useHandoffKey(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	used, err := store.New(tx).UseHandoffKey(ctx, id)
	if err != nil {
		return fmt.Errorf("use handoff key: %w", err)
	}
	return oneRow(used)
}
