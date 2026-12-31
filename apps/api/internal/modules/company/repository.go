package company

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/company/internal/store"
)

const (
	statusActive   = "active"
	statusInactive = "inactive"
)

func find(ctx context.Context, tx pgx.Tx, id uuid.UUID) (store.Company, error) {
	row, err := store.New(tx).GetCompany(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Company{}, ErrNotFound
	}
	if err != nil {
		return store.Company{}, fmt.Errorf("get company: %w", err)
	}
	return row, nil
}

func lock(ctx context.Context, tx pgx.Tx, id uuid.UUID) (store.Company, error) {
	row, err := store.New(tx).LockCompany(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Company{}, ErrNotFound
	}
	if err != nil {
		return store.Company{}, fmt.Errorf("lock company: %w", err)
	}
	return row, nil
}

// checkRoom holds the lock of the count until the end of the transaction. The count is a statement of its own, so it sees
// the commit that the lock waited for (D14).
func checkRoom(ctx context.Context, tx pgx.Tx) error {
	queries := store.New(tx)
	if err := queries.LockCompanyCount(ctx); err != nil {
		return fmt.Errorf("lock company count: %w", err)
	}
	count, err := queries.CountCompanies(ctx)
	if err != nil {
		return fmt.Errorf("count companies: %w", err)
	}
	if count >= maxCompanies {
		return ErrLimitReached
	}
	return nil
}

func insert(ctx context.Context, tx pgx.Tx, params store.InsertCompanyParams) (store.Company, error) {
	row, err := store.New(tx).InsertCompany(ctx, params)
	if err != nil {
		return store.Company{}, fmt.Errorf("insert company: %w", mapWriteError(err))
	}
	return row, nil
}

// update writes only on an active Company at the version that the caller read (D12).
func update(ctx context.Context, tx pgx.Tx, params store.UpdateActiveCompanyParams) (store.Company, error) {
	row, err := store.New(tx).UpdateActiveCompany(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Company{}, whyUnchanged(ctx, tx, params.ID, statusActive)
	}
	if err != nil {
		return store.Company{}, fmt.Errorf("update company: %w", mapWriteError(err))
	}
	return row, nil
}

// setLogo shows another logo, or none for an empty key. The caller holds the lock of the row and checked its status.
func setLogo(ctx context.Context, tx pgx.Tx, id uuid.UUID, key string) (store.Company, error) {
	row, err := store.New(tx).SetActiveCompanyLogo(ctx, store.SetActiveCompanyLogoParams{ID: id, LogoKey: optional(key)})
	if err != nil {
		return store.Company{}, fmt.Errorf("set company logo: %w", err)
	}
	return row, nil
}

// changeStatus is one statement, so of two parallel calls one finds no row in the old status (D12).
func changeStatus(ctx context.Context, tx pgx.Tx, params store.ChangeCompanyStatusParams) (store.Company, error) {
	row, err := store.New(tx).ChangeCompanyStatus(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Company{}, whyUnchanged(ctx, tx, params.ID, params.OldStatus)
	}
	if err != nil {
		return store.Company{}, fmt.Errorf("change company status: %w", err)
	}
	return row, nil
}

// whyUnchanged names the condition that a conditional update did not meet. The status comes first: a reload does not
// help when the step is not possible.
func whyUnchanged(ctx context.Context, tx pgx.Tx, id uuid.UUID, wanted string) error {
	row, err := find(ctx, tx, id)
	switch {
	case err != nil:
		return err
	case row.Status == wanted:
		return ErrStaleVersion
	case row.Status == statusActive:
		return ErrActive
	default:
		return ErrInactive
	}
}

// findGroupProfile returns the zero row before the first save.
func findGroupProfile(ctx context.Context, tx pgx.Tx) (store.GetGroupProfileRow, error) {
	row, err := store.New(tx).GetGroupProfile(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.GetGroupProfileRow{}, nil
	}
	if err != nil {
		return store.GetGroupProfileRow{}, fmt.Errorf("get group profile: %w", err)
	}
	return row, nil
}

// insertGroupProfile is the first save. A row of somebody else makes the caller stale.
func insertGroupProfile(ctx context.Context, tx pgx.Tx, name string) (store.GetGroupProfileRow, error) {
	row, err := store.New(tx).InsertGroupProfile(ctx, name)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.GetGroupProfileRow{}, ErrStaleVersion
	}
	if err != nil {
		return store.GetGroupProfileRow{}, fmt.Errorf("insert group profile: %w", err)
	}
	return store.GetGroupProfileRow(row), nil
}

func updateGroupProfile(ctx context.Context, tx pgx.Tx, params store.UpdateGroupProfileParams) (store.GetGroupProfileRow, error) {
	row, err := store.New(tx).UpdateGroupProfile(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.GetGroupProfileRow{}, ErrStaleVersion
	}
	if err != nil {
		return store.GetGroupProfileRow{}, fmt.Errorf("update group profile: %w", err)
	}
	return store.GetGroupProfileRow(row), nil
}

func listActive(ctx context.Context, tx pgx.Tx) ([]Company, error) {
	rows, err := store.New(tx).ListActiveCompanies(ctx)
	if err != nil {
		return nil, fmt.Errorf("list active companies: %w", err)
	}
	found := make([]Company, len(rows))
	for i, row := range rows {
		found[i] = Company{ID: row.ID, Name: row.Name, Active: true, logoKey: text(row.LogoKey)}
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
		found[i] = Company{ID: row.ID, Name: row.Name, Active: true, logoKey: text(row.LogoKey)}
	}
	return found, nil
}
