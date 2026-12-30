package company

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/company/internal/store"
)

const statusActive = "active"

func find(ctx context.Context, tx pgx.Tx, id uuid.UUID) (Company, error) {
	row, err := store.New(tx).GetCompany(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Company{}, ErrNotFound
	}
	if err != nil {
		return Company{}, fmt.Errorf("get company: %w", err)
	}
	return Company{ID: row.ID, Name: row.Name, Active: row.Status == statusActive}, nil
}
