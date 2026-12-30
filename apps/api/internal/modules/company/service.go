package company

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5"
)

// Company is what another module may know about one.
type Company struct {
	ID     uuid.UUID
	Name   string
	Active bool
}

// Get reads a Company in the transaction of the caller. Errors: ErrNotFound.
func (s *Service) Get(ctx context.Context, tx pgx.Tx, id uuid.UUID) (Company, error) {
	return find(ctx, tx, id)
}

// ListActive returns every active Company, sorted by name.
func (s *Service) ListActive(ctx context.Context, tx pgx.Tx) ([]Company, error) {
	return listActive(ctx, tx)
}

// ListActiveOf returns the active Companies among the ids, sorted by name. No id gives no Company.
func (s *Service) ListActiveOf(ctx context.Context, tx pgx.Tx, ids []uuid.UUID) ([]Company, error) {
	return listActiveOf(ctx, tx, ids)
}
