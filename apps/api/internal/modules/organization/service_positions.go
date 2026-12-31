package organization

import (
	"context"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/organization/internal/store"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
)

// Positions returns the ranked list of the Group (BR3).
func (s *Service) Positions(ctx context.Context) (PositionList, error) {
	var out PositionList
	err := db.ListRead(ctx, s.pool, uuid.Nil(), func(ctx context.Context, tx pgx.Tx) (err error) {
		out.Items, err = listPositions(ctx, tx)
		return err
	})
	return out, err
}

// changePositions runs a change of the length or the order of the list under its lock.
func (s *Service) changePositions(ctx context.Context, fn work) error {
	return db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := lockPositions(ctx, tx); err != nil {
			return err
		}
		return fn(ctx, tx)
	})
}

// AddPosition adds a Position at the end of the list. Errors: ErrNameTaken, ErrTooManyPositions.
func (s *Service) AddPosition(ctx context.Context, caller actor.Actor, in NewPosition) (PositionDTO, error) {
	id := uuid.NewV7()
	var out PositionDTO
	err := s.changePositions(ctx, func(ctx context.Context, tx pgx.Tx) error {
		positions, err := listPositions(ctx, tx)
		if err != nil {
			return err
		}
		if len(positions) >= maxPositions {
			return ErrTooManyPositions
		}
		if err := insertPosition(ctx, tx, id, in.Name); err != nil {
			return err
		}
		if out, err = findPosition(ctx, tx, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Actor: caller, Action: "organization.position_added", EntityID: id})
	})
	return out, err
}

// RenamePosition changes the name. Without a difference it writes nothing. Errors: ErrPositionNotFound, ErrStaleVersion,
// ErrNameTaken.
func (s *Service) RenamePosition(ctx context.Context, caller actor.Actor, id uuid.UUID, in PositionChange) (PositionDTO, error) {
	var out PositionDTO
	err := db.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) (err error) {
		if out, err = findPosition(ctx, tx, id); err != nil {
			return err
		}
		if out.Version != in.Version {
			return ErrStaleVersion
		}
		if in.Name == nil || *in.Name == out.Name {
			return nil
		}
		// The version in the statement decides between two renames at once (D12).
		if err := renamePosition(ctx, tx, store.RenamePositionParams{ID: id, Version: in.Version, Name: *in.Name}); err != nil {
			return err
		}
		if out, err = findPosition(ctx, tx, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			Actor: caller, Action: "organization.position_changed", EntityID: id, Changed: []string{"name"},
		})
	})
	return out, err
}

// findPosition reads the whole list, at most 50 rows, because the shown rank is a place in it.
func findPosition(ctx context.Context, tx pgx.Tx, id uuid.UUID) (PositionDTO, error) {
	positions, err := listPositions(ctx, tx)
	if err != nil {
		return PositionDTO{}, err
	}
	index := slices.IndexFunc(positions, func(one PositionDTO) bool { return one.ID == id })
	if index < 0 {
		return PositionDTO{}, ErrPositionNotFound
	}
	return positions[index], nil
}

// OrderPositions gives the whole list a new order. Errors: ErrStaleVersion when the sent list is not the current one:
// somebody added, deleted, renamed, or moved a Position in the meantime.
func (s *Service) OrderPositions(ctx context.Context, caller actor.Actor, in PositionOrder) (PositionList, error) {
	var out PositionList
	err := s.changePositions(ctx, func(ctx context.Context, tx pgx.Tx) error {
		current, err := lockPositionVersions(ctx, tx)
		if err != nil {
			return err
		}
		if !sameVersions(current, in.Positions) {
			return ErrStaleVersion
		}
		moved, err := setPositionOrder(ctx, tx, each(in.Positions, func(one PositionVersion) uuid.UUID { return one.ID }))
		if err != nil {
			return err
		}
		if out.Items, err = listPositions(ctx, tx); err != nil || len(moved) == 0 {
			return err
		}
		return audit.RecordMany(ctx, tx, audit.Entry{
			Actor: caller, Action: "organization.position_ordered", Changed: []string{"rank"},
		}, moved)
	})
	return out, err
}

// sameVersions reports whether both lists hold the same Positions at the same versions, in any order.
func sameVersions(current, sent []PositionVersion) bool {
	versions := make(map[uuid.UUID]int32, len(sent))
	for _, one := range sent {
		versions[one.ID] = one.Version
	}
	// The count of the ids finds a Position that was sent twice.
	return len(sent) == len(current) && len(versions) == len(current) &&
		!slices.ContainsFunc(current, func(one PositionVersion) bool { return versions[one.ID] != one.Version })
}

// DeletePosition deletes a Position that no Jabatan of any Company uses. Errors: ErrPositionNotFound, ErrPositionInUse.
func (s *Service) DeletePosition(ctx context.Context, caller actor.Actor, id uuid.UUID) error {
	return s.changePositions(ctx, func(ctx context.Context, tx pgx.Tx) error {
		// The foreign key looks past the policy, so it also finds the Jabatan of a Company that is not set here.
		if err := deletePosition(ctx, tx, id); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Actor: caller, Action: "organization.position_deleted", EntityID: id})
	})
}
