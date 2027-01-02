package pagination

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// MaxPage bounds the offset of a numbered list (ADR 0028). The tags of the inputs hold the same number.
const MaxPage = 1000

// Number is the checked place of a numbered page.
type Number struct {
	Page  int
	Limit int
}

// NumberedPage is the body of a list with a total and page numbers (ADR 0028).
type NumberedPage[T any] struct {
	Items []T `json:"items" nullable:"false"`
	Total int `json:"total" doc:"Rows of the filter on all pages"`
	Page  int `json:"page"`
	Limit int `json:"limit"`
}

// Numbered makes the body from the rows of ReadNumbered.
func Numbered[R, T any](rows []R, total int, at Number, toDTO func(R) T) NumberedPage[T] {
	page := NumberedPage[T]{Items: make([]T, len(rows)), Total: total, Page: at.Page, Limit: at.Limit}
	for i, row := range rows {
		page.Items[i] = toDTO(row)
	}
	return page
}

// ReadNumbered counts the rows of a query that ends in a WHERE clause and reads one page of them. Call it in db.ListRead:
// both statements then see one snapshot. A page after the last one has no row and the true total.
func ReadNumbered[R any](
	ctx context.Context, tx pgx.Tx, sql string, args pgx.NamedArgs, sort Sort, at Number,
) ([]R, int, error) {
	total, err := Count(ctx, tx, sql, args)
	offset := (at.Page - 1) * at.Limit
	if err != nil || total <= offset {
		return nil, total, err
	}
	rows, err := tx.Query(ctx, Ordered(sql, sort)+fmt.Sprintf(" LIMIT %d OFFSET %d", at.Limit, offset), args)
	if err != nil {
		return nil, 0, fmt.Errorf("read numbered page: %w", err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByName[R])
	if err != nil {
		return nil, 0, fmt.Errorf("read numbered page: %w", err)
	}
	return found, total, nil
}

// Count returns the number of rows of a query.
func Count(ctx context.Context, tx pgx.Tx, sql string, args pgx.NamedArgs) (int, error) {
	var total int
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM ("+sql+") AS counted", args).Scan(&total); err != nil {
		return 0, fmt.Errorf("count rows: %w", err)
	}
	return total, nil
}

// Ordered adds the order to a query. The id makes it total, so rows with equal values keep one order (D05).
func Ordered(sql string, sort Sort) string {
	direction := "ASC"
	if sort.Desc {
		direction = "DESC"
	}
	return sql + " ORDER BY " + sort.Column.SQL + " " + direction + ", id " + direction
}
