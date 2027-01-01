package auth

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
)

func findSession(ctx context.Context, tx pgx.Tx, params store.GetLiveSessionParams) (store.GetLiveSessionRow, error) {
	row, err := store.New(tx).GetLiveSession(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.GetLiveSessionRow{}, errNoSession
	}
	if err != nil {
		return store.GetLiveSessionRow{}, fmt.Errorf("find session: %w", err)
	}
	return row, nil
}

func touchSession(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	if err := store.New(tx).TouchSession(ctx, id); err != nil {
		return fmt.Errorf("move idle time: %w", err)
	}
	return nil
}

func insertSession(ctx context.Context, tx pgx.Tx, params store.InsertSessionParams) error {
	if err := store.New(tx).InsertSession(ctx, params); err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	return nil
}

func findBoundEmployee(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) (store.GetBoundEmployeeRow, error) {
	row, err := store.New(tx).GetBoundEmployee(ctx, accountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.GetBoundEmployeeRow{}, errNotBound
	}
	if err != nil {
		return store.GetBoundEmployeeRow{}, fmt.Errorf("get bound employee: %w", err)
	}
	return row, nil
}
