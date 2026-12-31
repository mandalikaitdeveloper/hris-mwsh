package auth

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/modules/auth/internal/store"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/pagination"
)

// byDisplayName is the only order of the people. accounts_display_name_id_idx serves it.
var byDisplayName = pagination.Sort{Column: pagination.Column{Key: "name", SQL: "lower(display_name)", Kind: pagination.Text}}

type personRow struct {
	ID          uuid.UUID
	Username    string
	DisplayName string
	Status      string
	HasPassword bool
}

// cursorOf leaves the name out of the cursor: the web app keeps the cursor in the URL (FS11).
func cursorOf(row personRow) (any, uuid.UUID) { return "", row.ID }

// peopleFilter limits the list to ids when limited is true. No id then gives an empty page.
type peopleFilter struct {
	limited bool
	ids     []uuid.UUID
}

// listPeople uses pgx directly: sqlc cannot check a query with optional filters. At most 17 576 Accounts exist (BR21),
// so the search for a part of a name needs no index.
func listPeople(ctx context.Context, tx pgx.Tx, in AccountSearch, filter peopleFilter) ([]personRow, error) {
	seek, err := pagination.ParseCursor(in.Cursor, byDisplayName)
	if err != nil {
		return nil, errBadCursor
	}
	sql, args := `SELECT id, username, display_name, status, password_hash IS NOT NULL AS has_password FROM accounts WHERE true`, pgx.NamedArgs{}
	if filter.limited {
		sql += ` AND id = ANY(@ids::uuid[])`
		args["ids"] = filter.ids
	}
	if in.Q != "" {
		sql += ` AND (strpos(lower(display_name), lower(@q)) > 0 OR username ^@ lower(@q))`
		args["q"] = in.Q
	}
	switch in.Access {
	case stateNoPassword:
		sql += ` AND status = 'active' AND password_hash IS NULL`
	case stateActive:
		sql += ` AND status = 'active' AND password_hash IS NOT NULL`
	case stateClosed:
		sql += ` AND status = 'closed'`
	}
	sql = pagination.Finish(sql, args, byDisplayName, seek, in.Limit)
	if last, paged := args["seek_id"].(uuid.UUID); paged {
		// An Account is never deleted, so its place in the order is known, also when it no longer matches the filter.
		if args["seek_value"], err = placeOf(ctx, tx, last); err != nil {
			return nil, err
		}
	}
	rows, err := tx.Query(ctx, sql, args)
	if err != nil {
		return nil, fmt.Errorf("list people: %w", err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByName[personRow])
	if err != nil {
		return nil, fmt.Errorf("list people: %w", err)
	}
	return found, nil
}

// placeOf returns the sort value of an Account. Errors: errBadCursor.
func placeOf(ctx context.Context, tx pgx.Tx, id uuid.UUID) (string, error) {
	place, err := store.New(tx).GetAccountPlace(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errBadCursor
	}
	if err != nil {
		return "", fmt.Errorf("get place of account: %w", err)
	}
	return place, nil
}

// findProfile reads the Account without its roles. The caller already holds the row or has just made it.
func findProfile(ctx context.Context, tx pgx.Tx, id uuid.UUID) (AccountProfile, error) {
	row, err := store.New(tx).GetAccountForHR(ctx, id)
	if err != nil {
		return AccountProfile{}, fmt.Errorf("get account for hr: %w", err)
	}
	return AccountProfile{
		ID: row.ID, Name: row.DisplayName, Username: row.Username, Email: row.Email,
		AccessState: stateOf(row.Status, row.HasPassword), Version: row.Version,
	}, nil
}

// insertNewAccount returns false when another Account has the username. Errors: errEmailTaken.
func insertNewAccount(ctx context.Context, tx pgx.Tx, params store.InsertNewAccountParams) (bool, error) {
	added, err := store.New(tx).InsertNewAccount(ctx, params)
	if err != nil {
		return false, fmt.Errorf("insert account: %w", mapAccountWrite(err))
	}
	return added == 1, nil
}

// updateProfile returns the new version. Errors: errStaleVersion, errEmailTaken.
func updateProfile(ctx context.Context, tx pgx.Tx, params store.UpdateAccountProfileParams) (int32, error) {
	version, err := store.New(tx).UpdateAccountProfile(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, errStaleVersion
	}
	if err != nil {
		return 0, fmt.Errorf("update account: %w", mapAccountWrite(err))
	}
	return version, nil
}

// raiseVersion returns the new version. Errors: errStaleVersion.
func raiseVersion(ctx context.Context, tx pgx.Tx, id uuid.UUID, version int32) (int32, error) {
	next, err := store.New(tx).RaiseAccountVersion(ctx, store.RaiseAccountVersionParams{ID: id, Version: version})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, errStaleVersion
	}
	if err != nil {
		return 0, fmt.Errorf("raise version of account: %w", err)
	}
	return next, nil
}

func namesOfAccounts(ctx context.Context, tx pgx.Tx, ids []uuid.UUID) ([]store.ListAccountNamesRow, error) {
	rows, err := store.New(tx).ListAccountNames(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list account names: %w", err)
	}
	return rows, nil
}

// mapAccountWrite turns a violated constraint into a business error (E03).
func mapAccountWrite(err error) error {
	if db.IsConstraint(err, "accounts_email_uq") {
		return errEmailTaken
	}
	return err
}
