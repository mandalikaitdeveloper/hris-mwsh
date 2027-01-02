package company

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/pagination"
	"hris/api/internal/platform/report"
)

// The sort keys of the list (docs/modules/company/api.md). A Group has at most 100 Companies, so they need no index.
var (
	byName      = pagination.Sort{Column: pagination.Column{Key: "name", SQL: "name", Kind: pagination.Text}}
	companySort = []pagination.Column{
		byName.Column, {Key: "code", SQL: "code", Kind: pagination.Text}, {Key: "status", SQL: "status", Kind: pagination.Text},
	}
)

const (
	maxOptions = 20
	// startsWith compares the start without a difference of capitals. A Group has few Companies, so it needs no index.
	startsWith = ` AND (lower(name) ^@ lower(@q) OR lower(code) ^@ lower(@q))`
)

type listRow struct {
	ID      uuid.UUID
	Code    string
	Name    string
	Status  string
	LogoKey *string
}

// listQuery builds the query of the list and of its reports. sqlc cannot check a query with optional filters.
func listQuery(q, status, sort string) (report.Query, error) {
	order, err := pagination.ParseSort(sort, companySort, byName)
	if err != nil {
		return report.Query{}, err
	}
	query := report.Query{
		Scope: `SELECT id, code, name, status, logo_key FROM companies WHERE true`, Args: pgx.NamedArgs{}, Sort: order,
	}
	if status != "" {
		query.Filter += ` AND status = @status`
		query.Args["status"] = status
	}
	if q != "" {
		query.Filter += startsWith
		query.Args["q"] = q
	}
	return query, nil
}

// list returns one page and the number of all matches.
func list(ctx context.Context, tx pgx.Tx, in CompanyListInput) ([]listRow, int, error) {
	query, err := listQuery(in.Q, in.Status, in.Sort)
	if err != nil {
		return nil, 0, err
	}
	return pagination.ReadNumbered[listRow](ctx, tx, query.Scope+query.Filter, query.Args, query.Sort, numberOf(in))
}

func numberOf(in CompanyListInput) pagination.Number {
	return pagination.Number{Page: in.Page, Limit: in.Limit}
}

// listOptions returns active Companies only: nobody can work in another one.
func listOptions(ctx context.Context, tx pgx.Tx, in CompanyOptionsInput) ([]listRow, error) {
	sql, args := `SELECT id, code, name, status, logo_key FROM companies WHERE status = 'active'`, pgx.NamedArgs{"limit": maxOptions}
	if len(in.IDs) > 0 {
		sql += ` AND id = ANY(@ids)`
		args["ids"] = in.IDs
	}
	if in.Q != "" {
		sql += startsWith
		args["q"] = in.Q
	}
	return collect(ctx, tx, sql+` ORDER BY name, id LIMIT @limit`, args)
}

func collect(ctx context.Context, tx pgx.Tx, sql string, args pgx.NamedArgs) ([]listRow, error) {
	rows, err := tx.Query(ctx, sql, args)
	if err != nil {
		return nil, fmt.Errorf("list companies: %w", err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByName[listRow])
	if err != nil {
		return nil, fmt.Errorf("list companies: %w", err)
	}
	return found, nil
}
