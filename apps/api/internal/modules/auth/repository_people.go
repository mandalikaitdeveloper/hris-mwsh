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
	"hris/api/internal/platform/report"
)

// The sort keys of the people. accounts_display_name_id_idx and the unique username serve them.
var (
	byDisplayName = pagination.Sort{Column: pagination.Column{Key: "name", SQL: "lower(display_name)", Kind: pagination.Text}}
	peopleSorts   = []pagination.Column{byDisplayName.Column, {Key: "username", SQL: "username", Kind: pagination.Text}}
)

// accountOpen is the same condition as in queries.sql: a planned close that has come closes the Account (ADR 0031).
const accountOpen = `(status = 'active' AND (closes_at IS NULL OR closes_at > statement_timestamp()))`

type personRow struct {
	ID          uuid.UUID
	Username    string
	DisplayName string
	Active      bool
	HasPassword bool
}

// peopleScope limits the people to ids when limited is true. No id then gives nobody.
type peopleScope struct {
	limited bool
	ids     []uuid.UUID
}

// peopleQuery builds the query of the list and of its reports. sqlc cannot check a query with optional filters. At most
// 17 576 Accounts exist (BR21), so the search for a part of a name needs no index.
func peopleQuery(scope peopleScope, in AccountFilter) (report.Query, error) {
	sort, err := pagination.ParseSort(in.Sort, peopleSorts, byDisplayName)
	if err != nil {
		return report.Query{}, err
	}
	query := report.Query{
		Scope: `SELECT id, username, display_name, ` + accountOpen + ` AS active, password_hash IS NOT NULL AS has_password
			FROM accounts WHERE true`,
		Args: pgx.NamedArgs{}, Sort: sort,
	}
	if scope.limited {
		query.Scope += ` AND id = ANY(@ids::uuid[])`
		query.Args["ids"] = scope.ids
	}
	if in.Q != "" {
		query.Filter += ` AND (strpos(lower(display_name), lower(@q)) > 0 OR username ^@ lower(@q))`
		query.Args["q"] = in.Q
	}
	switch in.Access {
	case stateNoPassword:
		query.Filter += ` AND ` + accountOpen + ` AND password_hash IS NULL`
	case stateActive:
		query.Filter += ` AND ` + accountOpen + ` AND password_hash IS NOT NULL`
	case stateClosed:
		query.Filter += ` AND NOT ` + accountOpen
	}
	return query, nil
}

// listPeople returns one page and the number of all matches.
func listPeople(ctx context.Context, tx pgx.Tx, scope peopleScope, in AccountSearch) ([]personRow, int, error) {
	query, err := peopleQuery(scope, in.AccountFilter)
	if err != nil {
		return nil, 0, err
	}
	return pagination.ReadNumbered[personRow](ctx, tx, query.Scope+query.Filter, query.Args, query.Sort, numberOf(in))
}

func numberOf(in AccountSearch) pagination.Number {
	return pagination.Number{Page: in.Page, Limit: in.Limit}
}

// findProfile reads the Account without its roles. The caller already holds the row or has just made it.
func findProfile(ctx context.Context, tx pgx.Tx, id uuid.UUID) (AccountProfile, error) {
	row, err := store.New(tx).GetAccountForHR(ctx, id)
	if err != nil {
		return AccountProfile{}, fmt.Errorf("get account for hr: %w", err)
	}
	return AccountProfile{
		ID: row.ID, Name: row.DisplayName, Username: row.Username, Email: row.Email,
		AccessState: stateOf(row.Active, row.HasPassword), Version: row.Version,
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
