package auth

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
)

func insertTrustedDevice(ctx context.Context, tx pgx.Tx, params store.InsertTrustedDeviceParams) error {
	if err := store.New(tx).InsertTrustedDevice(ctx, params); err != nil {
		return fmt.Errorf("insert trusted device: %w", err)
	}
	return nil
}

// useTrustedDevice says whether the token is a live device of the Account, and notes the use.
func useTrustedDevice(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, token string) (bool, error) {
	if token == "" {
		return false, nil
	}
	used, err := store.New(tx).UseTrustedDevice(ctx, store.UseTrustedDeviceParams{
		TokenHash: hashToken(token), AccountID: accountID,
	})
	if err != nil {
		return false, fmt.Errorf("use trusted device: %w", err)
	}
	return used == 1, nil
}

func listTrustedDevices(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) ([]TrustedDeviceDTO, error) {
	rows, err := store.New(tx).ListTrustedDevices(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("list trusted devices: %w", err)
	}
	devices := make([]TrustedDeviceDTO, len(rows))
	for i, row := range rows {
		devices[i] = TrustedDeviceDTO{
			ID: row.ID, Label: row.Label, CreatedAt: row.CreatedAt, LastUsedAt: row.LastUsedAt, ExpiresAt: row.ExpiresAt,
		}
	}
	return devices, nil
}

// deleteTrustedDevice returns errNoDevice for a device that the Account does not hold.
func deleteTrustedDevice(ctx context.Context, tx pgx.Tx, accountID, id uuid.UUID) error {
	deleted, err := store.New(tx).DeleteTrustedDevice(ctx, store.DeleteTrustedDeviceParams{ID: id, AccountID: accountID})
	if err != nil {
		return fmt.Errorf("delete trusted device: %w", err)
	}
	if deleted != 1 {
		return errNoDevice
	}
	return nil
}
