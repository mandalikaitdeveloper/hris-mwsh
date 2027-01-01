package organization

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/organization/internal/store"
	"hris/api/internal/platform/db"
)

const positionNameTaken = "positions_name_uq"

// lockPositions puts each add, delete, and new order of the ranked list in a line (D14).
func lockPositions(ctx context.Context, tx pgx.Tx) error {
	if err := store.New(tx).LockPositions(ctx); err != nil {
		return fmt.Errorf("lock positions: %w", err)
	}
	return nil
}

func allPositions(ctx context.Context, tx pgx.Tx) ([]PositionDTO, error) {
	rows, err := store.New(tx).ListPositions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list positions: %w", err)
	}
	return each(rows, toPosition), nil
}

func lockPositionVersions(ctx context.Context, tx pgx.Tx) ([]PositionVersion, error) {
	rows, err := store.New(tx).ListPositionsForOrder(ctx)
	if err != nil {
		return nil, fmt.Errorf("lock positions for the order: %w", err)
	}
	return each(rows, func(row store.ListPositionsForOrderRow) PositionVersion { return PositionVersion(row) }), nil
}

func insertPosition(ctx context.Context, tx pgx.Tx, id uuid.UUID, name string) error {
	err := store.New(tx).InsertPosition(ctx, store.InsertPositionParams{ID: id, Name: name})
	if db.IsConstraint(err, positionNameTaken) {
		return ErrNameTaken
	}
	if err != nil {
		return fmt.Errorf("insert position: %w", err)
	}
	return nil
}

// setPositionName changes the row only when it still has the version that the caller read. The caller knows that the row
// exists.
func setPositionName(ctx context.Context, tx pgx.Tx, params store.RenamePositionParams) error {
	count, err := store.New(tx).RenamePosition(ctx, params)
	if db.IsConstraint(err, positionNameTaken) {
		return ErrNameTaken
	}
	if err != nil {
		return fmt.Errorf("rename position: %w", err)
	}
	if count == 0 {
		return ErrStaleVersion
	}
	return nil
}

// setPositionOrder returns the ids of the Positions that moved.
func setPositionOrder(ctx context.Context, tx pgx.Tx, ids []uuid.UUID) ([]uuid.UUID, error) {
	moved, err := store.New(tx).SetPositionOrder(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("set position order: %w", err)
	}
	return moved, nil
}

func deletePosition(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	count, err := store.New(tx).DeletePosition(ctx, id)
	if db.IsConstraint(err, "company_roles_position_id_fk") {
		return ErrPositionInUse
	}
	if err != nil {
		return fmt.Errorf("delete position: %w", err)
	}
	if count == 0 {
		return ErrPositionNotFound
	}
	return nil
}
