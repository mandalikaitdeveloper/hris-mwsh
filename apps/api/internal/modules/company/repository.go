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

func listActive(ctx context.Context, tx pgx.Tx) ([]Company, error) {
	rows, err := store.New(tx).ListActiveCompanies(ctx)
	if err != nil {
		return nil, fmt.Errorf("list active companies: %w", err)
	}
	found := make([]Company, len(rows))
	for i, row := range rows {
		found[i] = Company{ID: row.ID, Name: row.Name, Active: true}
	}
	return found, nil
}

func listActiveOf(ctx context.Context, tx pgx.Tx, ids []uuid.UUID) ([]Company, error) {
	rows, err := store.New(tx).ListActiveCompaniesByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list active companies by id: %w", err)
	}
	found := make([]Company, len(rows))
	for i, row := range rows {
		found[i] = Company{ID: row.ID, Name: row.Name, Active: true}
	}
	return found, nil
}
