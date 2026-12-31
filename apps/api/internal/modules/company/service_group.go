package company

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/company/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
)

// GroupProfile returns the name of the Group. Before the first save it has no name and the version 0.
func (s *Service) GroupProfile(ctx context.Context) (GroupProfileDTO, error) {
	var row store.GetGroupProfileRow
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) (err error) {
		row, err = findGroupProfile(ctx, tx)
		return err
	})
	return toGroupProfile(row), err
}

// RenameGroup saves the name of the Group. The version 0 is the first save. Errors: ErrStaleVersion.
func (s *Service) RenameGroup(ctx context.Context, a actor.Actor, in GroupProfileInput) (GroupProfileDTO, error) {
	var out GroupProfileDTO
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, err := saveGroupProfile(ctx, tx, in)
		if err != nil {
			return err
		}
		out = toGroupProfile(row)
		// The Group has one row and no UUID, so the entry holds the nil UUID.
		return audit.Record(ctx, tx, audit.Entry{
			Actor: a, Action: "company.group_renamed", EntityID: uuid.Nil(), Changed: []string{"name"},
		})
	})
	return out, err
}

func saveGroupProfile(ctx context.Context, tx pgx.Tx, in GroupProfileInput) (store.GetGroupProfileRow, error) {
	if in.Version == 0 {
		return insertGroupProfile(ctx, tx, in.Name)
	}
	return updateGroupProfile(ctx, tx, store.UpdateGroupProfileParams{Name: in.Name, Version: in.Version})
}
