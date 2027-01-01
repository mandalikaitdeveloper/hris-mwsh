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

	logoKey string // LogoURLs signs it; the key itself stays in this module (H04)
}

// Get reads a Company in the transaction of the caller. Errors: ErrNotFound.
func (s *Service) Get(ctx context.Context, tx pgx.Tx, id uuid.UUID) (Company, error) {
	row, err := find(ctx, tx, id)
	if err != nil {
		return Company{}, err
	}
	return Company{ID: row.ID, Name: row.Name, Active: row.Status == statusActive, logoKey: text(row.LogoKey)}, nil
}

// ListActive returns every active Company, sorted by name.
func (s *Service) ListActive(ctx context.Context, tx pgx.Tx) ([]Company, error) {
	return listActive(ctx, tx)
}

// ListActiveOf returns the active Companies among the ids, sorted by name. No id gives no Company.
func (s *Service) ListActiveOf(ctx context.Context, tx pgx.Tx, ids []uuid.UUID) ([]Company, error) {
	return listActiveOf(ctx, tx, ids)
}

// GroupName returns the name of the Group in the transaction of the caller, or nil before the first save. The app then
// shows a word of its own (BR1).
func (s *Service) GroupName(ctx context.Context, tx pgx.Tx) (*string, error) {
	row, err := findGroupProfile(ctx, tx)
	return toGroupProfile(row).Name, err
}
