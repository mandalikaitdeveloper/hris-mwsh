// Package report makes the CSV file and the print data of a list: one cap, one gate, one audit entry, and one table for
// both (ADR 0028). It knows no module.
package report

import (
	"context"
	"fmt"
	"net/http"
	"net/netip"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/audit"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/pagination"
	"hris/api/internal/platform/ratelimit"
)

const (
	// MaxRows is the cap of one report. The owner chose it (S18).
	MaxRows = 5000

	parallelReports = 2 // per process (S22)
	perAccount      = 10
	perClient       = 60 // a whole office can share one address
	window          = time.Minute
)

// Table is the content of a report. Each cell is a text that a person reads.
type Table struct {
	Columns []Heading  `json:"columns" nullable:"false"`
	Rows    [][]string `json:"rows" nullable:"false" doc:"One text per column, in the order of columns. An empty text is no value"`
}

// Heading is one column of a Table.
type Heading struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// Print is the answer of a print operation.
type Print struct {
	Table
	Total     int       `json:"total"`
	PrintedAt time.Time `json:"printed_at"`
}

// NewPrint adds the count and the time to the table.
func NewPrint(table Table) Print {
	return Print{Table: table, Total: len(table.Rows), PrintedAt: time.Now().UTC()}
}

// Column says how a module writes one column of its rows.
type Column[R any] struct {
	Key, Label string
	Cell       func(R) string
}

// Fill makes the table from the chosen columns, in the chosen order. No key means every column.
// Errors: validation_failed for a key outside the list.
func Fill[R any](all []Column[R], keys []string, rows []R) (Table, error) {
	chosen, err := choose(all, keys)
	if err != nil {
		return Table{}, err
	}
	table := Table{Columns: make([]Heading, len(chosen)), Rows: make([][]string, len(rows))}
	for i, column := range chosen {
		table.Columns[i] = Heading{Key: column.Key, Label: column.Label}
	}
	for i, row := range rows {
		cells := make([]string, len(chosen))
		for j, column := range chosen {
			cells[j] = column.Cell(row)
		}
		table.Rows[i] = cells
	}
	return table, nil
}

func choose[R any](all []Column[R], keys []string) ([]Column[R], error) {
	if len(keys) == 0 {
		return all, nil
	}
	byKey := make(map[string]Column[R], len(all))
	for _, column := range all {
		byKey[column.Key] = column
	}
	chosen := make([]Column[R], len(keys))
	for i, key := range keys {
		column, known := byKey[key]
		if !known {
			return nil, apierror.ValidationFailed(apierror.Detail{Path: "columns", Code: "invalid", Message: "nilai tidak valid"})
		}
		chosen[i] = column
	}
	return chosen, nil
}

// Query is what a report reads. Scope is a query that ends in a WHERE clause and returns every row that the caller may
// see. Filter holds the conditions of the list, each with its AND.
type Query struct {
	Scope  string
	Filter string
	Args   pgx.NamedArgs
	Sort   pagination.Sort
	IDs    []uuid.UUID // the selected rows, each once; empty means every row of the filter
}

// Read returns the rows of a report. Call it in db.ListRead: each statement then sees one snapshot. It counts first, so a
// refusal reads no row. Errors: not_found, invalid_state, validation_failed.
func Read[R any](ctx context.Context, tx pgx.Tx, query Query) ([]R, error) {
	scope, args := query.Scope, query.Args
	if len(query.IDs) > 0 {
		scope += ` AND id = ANY(@report_ids::uuid[])`
		args["report_ids"] = query.IDs
		known, err := pagination.Count(ctx, tx, scope, args)
		if err != nil {
			return nil, err
		}
		if known < len(query.IDs) {
			return nil, apierror.NotFound(staleSelection)
		}
	}
	sql := scope + query.Filter
	total, err := pagination.Count(ctx, tx, sql, args)
	if err != nil {
		return nil, err
	}
	if len(query.IDs) > 0 && total < len(query.IDs) {
		return nil, apierror.InvalidState(staleSelection)
	}
	if total > MaxRows {
		return nil, tooManyRows(total)
	}
	rows, err := tx.Query(ctx, pagination.Ordered(sql, query.Sort), args)
	if err != nil {
		return nil, fmt.Errorf("read report: %w", err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByName[R])
	if err != nil {
		return nil, fmt.Errorf("read report: %w", err)
	}
	return found, nil
}

const staleSelection = "Sebagian baris terpilih sudah berubah. Pilih ulang barisnya."

func tooManyRows(total int) error {
	text := fmt.Sprintf("Ada %s baris. Batasnya %s baris. Persempit filter.", thousands(total), thousands(MaxRows))
	return apierror.New(http.StatusUnprocessableEntity, apierror.CodeValidationFailed, text,
		apierror.Detail{Path: "rows", Code: "invalid", Message: text})
}

// thousands writes 5001 as "5.001", the Indonesian way.
func thousands(n int) string {
	if n < 1000 {
		return fmt.Sprint(n)
	}
	return fmt.Sprintf("%s.%03d", thousands(n/1000), n%1000)
}

// Maker runs the reports of every module, so their limits count together.
type Maker struct {
	pool    *pgxpool.Pool
	limiter *ratelimit.Limiter
	slots   chan struct{}
}

// NewMaker makes the one Maker of the process.
func NewMaker(pool *pgxpool.Pool, limiter *ratelimit.Limiter) *Maker {
	return &Maker{pool: pool, limiter: limiter, slots: make(chan struct{}, parallelReports)}
}

// Run describes one report for its limits and its audit entry. It holds names, never a value of a filter (S28).
type Run struct {
	Actor    actor.Actor
	Client   netip.Addr
	Action   string   // "<module>.<verb>" of the audit entry
	Filters  []string // names of the filters in use
	Selected bool     // the caller selected the rows
}

// Make counts the call, takes a place, reads, and writes the audit entry before it returns the table. Without the entry
// there is no report (S02). Errors: rate_limited, unavailable, and the errors of read.
func (m *Maker) Make(ctx context.Context, run Run, read func(ctx context.Context) (Table, error)) (Table, error) {
	if err := m.count(ctx, run); err != nil {
		return Table{}, err
	}
	select {
	case m.slots <- struct{}{}:
		defer func() { <-m.slots }()
	default:
		return Table{}, apierror.Overloaded() // waiting would hold the request of a person and its memory
	}
	table, err := read(ctx)
	if err != nil {
		return Table{}, err
	}
	if err := m.record(ctx, run, table); err != nil {
		return Table{}, err
	}
	return table, nil
}

func (m *Maker) count(ctx context.Context, run Run) error {
	account := m.limiter.NewKey("report", run.Actor.AccountID.String())
	if err := m.limiter.Allow(ctx, account, perAccount, window); err != nil {
		return err
	}
	return m.limiter.Allow(ctx, m.limiter.NewKey("report-client", ratelimit.ClientBucket(run.Client)), perClient, window)
}

// record needs a transaction of its own, because the read is read-only.
func (m *Maker) record(ctx context.Context, run Run, table Table) error {
	columns := make([]string, len(table.Columns))
	for i, column := range table.Columns {
		columns[i] = column.Key
	}
	filters := run.Filters
	if filters == nil {
		filters = []string{}
	}
	entry := audit.Entry{
		Actor: run.Actor, Action: run.Action,
		EntityID: uuid.NewV7(), // the id of the report: it changes no record
		Details: map[string]any{
			"columns": columns, "filters": filters, "rows": len(table.Rows), "selected": run.Selected,
		},
	}
	write := func(ctx context.Context, tx pgx.Tx) error { return audit.Record(ctx, tx, entry) }
	if run.Actor.CompanyID == uuid.Nil() {
		return db.InTx(ctx, m.pool, write)
	}
	return db.InCompany(ctx, m.pool, run.Actor.CompanyID, write)
}
