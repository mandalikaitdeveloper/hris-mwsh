package company

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"hris/api/internal/platform/pagination"
)

// byName is the only order of the list (docs/modules/company/api.md). companies_name_id_idx serves it.
var byName = pagination.Sort{Column: pagination.Column{Key: "name", SQL: "name", Kind: pagination.Text}}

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

func position(row listRow) (any, uuid.UUID) { return row.Name, row.ID }

// list uses pgx directly: sqlc cannot check a query with optional filters.
func list(ctx context.Context, tx pgx.Tx, in CompanyListInput, seek pagination.Seek) ([]listRow, error) {
	sql, args := `SELECT id, code, name, status, logo_key FROM companies WHERE true`, pgx.NamedArgs{}
	if in.Status != "" {
		sql += ` AND status = @status`
		args["status"] = in.Status
	}
	if in.Q != "" {
		sql += startsWith
		args["q"] = in.Q
	}
	return collect(ctx, tx, pagination.Finish(sql, args, byName, seek, in.Limit), args)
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
