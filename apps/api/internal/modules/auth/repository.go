package auth

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/platform/permission"
)

// role is what one role of an Account gives. Keys can hold a key that the registry no longer knows.
type role struct {
	System bool
	Keys   []permission.Key
}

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

// companyRole returns the role of the Account in the Company. The second result is false without a role.
func companyRole(ctx context.Context, tx pgx.Tx, companyID, accountID uuid.UUID) (role, bool, error) {
	keys, err := store.New(tx).ListCompanyRoleKeys(ctx, store.ListCompanyRoleKeysParams{
		CompanyID: companyID, AccountID: accountID,
	})
	if err != nil {
		return role{}, false, fmt.Errorf("list company role keys: %w", err)
	}
	var found role
	for _, key := range keys {
		found.add(key)
	}
	return found, len(keys) > 0, nil
}

// groupRole returns the Group role of the Account. The second result is false without one.
func groupRole(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) (role, bool, error) {
	rows, err := store.New(tx).ListGroupRoleKeys(ctx, accountID)
	if err != nil {
		return role{}, false, fmt.Errorf("list group role keys: %w", err)
	}
	var found role
	for _, row := range rows {
		found.System = row.IsSystem
		found.add(row.Key)
	}
	return found, len(rows) > 0, nil
}

// add skips the NULL key that stands for a role without keys.
func (r *role) add(key *string) {
	if key != nil {
		r.Keys = append(r.Keys, permission.Key(*key))
	}
}
