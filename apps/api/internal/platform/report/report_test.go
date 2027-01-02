package report_test

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"net/netip"
	"os"
	"strings"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/pagination"
	"hris/api/internal/platform/ratelimit"
	"hris/api/internal/platform/report"
	"hris/api/internal/platform/testkit"
)

type thing struct {
	ID   uuid.UUID
	Name string
}

var (
	byName  = pagination.Sort{Column: pagination.Column{Key: "name", SQL: "name", Kind: pagination.Text}}
	columns = []report.Column[thing]{
		{Key: "name", Label: "Nama", Cell: func(row thing) string { return row.Name }},
		{Key: "id", Label: "Nomor", Cell: func(row thing) string { return row.ID.String()[34:] }},
	}
)

// things returns a query over n rows. Row 1 has the name "n-00001".
func things(n int) report.Query {
	return report.Query{
		Scope: `SELECT id, name FROM (
			SELECT lpad(to_hex(n), 32, '0')::uuid AS id, 'n-' || lpad(n::text, 5, '0') AS name FROM generate_series(1, @n::int) AS n
		) AS things WHERE true`,
		Args: pgx.NamedArgs{"n": n}, Sort: byName,
	}
}

func idOf(t *testing.T, last string) uuid.UUID {
	t.Helper()
	id, err := uuid.Parse("00000000-0000-0000-0000-" + strings.Repeat("0", 12-len(last)) + last)
	require.NoError(t, err)
	return id
}

func read(t *testing.T, kit *testkit.DB, query report.Query) (rows []thing, statements int64, err error) {
	t.Helper()
	statements = testkit.CountStatements(t.Context(), func(ctx context.Context) {
		err = db.ListRead(ctx, kit.App, uuid.Nil(), func(ctx context.Context, tx pgx.Tx) (err error) {
			rows, err = report.Read[thing](ctx, tx, query)
			return err
		})
	})
	return rows, statements, err
}

func requireCode(t *testing.T, err error, status int, code apierror.Code) apierror.ErrorBody {
	t.Helper()
	body, ok := errors.AsType[*apierror.ErrorBody](err)
	require.True(t, ok, "%v", err)
	require.Equal(t, status, body.GetStatus())
	require.Equal(t, code, body.Code)
	return *body
}

// AC15, S18: the cap itself passes. One row more is refused before a row is read.
func TestOneRowOverTheCapReadsNoRow(t *testing.T) {
	kit := testkit.NewDB(t)
	rows, full, err := read(t, kit, things(report.MaxRows))
	require.NoError(t, err)
	require.Len(t, rows, report.MaxRows)

	rows, refused, err := read(t, kit, things(report.MaxRows+1))
	require.Empty(t, rows)
	body := requireCode(t, err, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
	require.Equal(t, "Ada 5.001 baris. Batasnya 5.000 baris. Persempit filter.", body.Message)
	require.Equal(t, "rows", body.Details[0].Path)
	require.Less(t, refused, full)
}

func TestSelectedRowsAreAllThereOrTheReportIsRefused(t *testing.T) {
	kit := testkit.NewDB(t)
	query := func(filter string, ids ...string) report.Query {
		q := things(20)
		q.Filter = filter
		for _, id := range ids {
			q.IDs = append(q.IDs, idOf(t, id))
		}
		return q
	}

	rows, _, err := read(t, kit, query("", "a", "2"))
	require.NoError(t, err)
	require.Equal(t, []thing{{idOf(t, "2"), "n-00002"}, {idOf(t, "a"), "n-00010"}}, rows)

	_, _, err = read(t, kit, query("", "2", "ff"))
	requireCode(t, err, http.StatusNotFound, apierror.CodeNotFound)
	_, _, err = read(t, kit, query(" AND name < 'n-00005'", "2", "a"))
	requireCode(t, err, http.StatusConflict, apierror.CodeInvalidState)
}

func TestTheTableHoldsTheChosenColumnsInTheirOrder(t *testing.T) {
	rows := []thing{{idOf(t, "1"), "Budi"}}
	table, err := report.Fill(columns, []string{"id", "name"}, rows)
	require.NoError(t, err)
	require.Equal(t, report.Table{
		Columns: []report.Heading{{Key: "id", Label: "Nomor"}, {Key: "name", Label: "Nama"}}, Rows: [][]string{{"01", "Budi"}},
	}, table)

	table, err = report.Fill(columns, nil, rows)
	require.NoError(t, err)
	require.Equal(t, [][]string{{"Budi", "01"}}, table.Rows)

	_, err = report.Fill(columns, []string{"name", "email"}, rows)
	requireCode(t, err, http.StatusUnprocessableEntity, apierror.CodeValidationFailed)
}

func newMaker(t *testing.T, kit *testkit.DB) *report.Maker {
	t.Helper()
	settings, err := redis.ParseURL(os.Getenv("REDIS_TEST_URL"))
	require.NoError(t, err)
	cache := redis.NewClient(settings)
	t.Cleanup(func() { require.NoError(t, cache.Close()) })
	key := make([]byte, 32) // of its own, so the counters of another run do not count here
	_, _ = rand.Read(key)   // never fails
	return report.NewMaker(kit.App, ratelimit.New(cache, key))
}

func aRun(client string) report.Run {
	return report.Run{
		Actor: actor.Actor{AccountID: uuid.NewV7(), SessionID: uuid.NewV7()}, Client: netip.MustParseAddr(client),
		Action: "thing.exported", Filters: []string{"q"}, Selected: true,
	}
}

func aTable(context.Context) (report.Table, error) {
	return report.Fill(columns, []string{"name"}, []thing{{uuid.NewV7(), "Budi Santoso"}})
}

// AC14, S02, S28: one entry per report, with names and counts only. It belongs to the Company of the caller.
func TestAReportLeavesOneEntryWithoutAValue(t *testing.T) {
	kit := testkit.NewDB(t)
	maker := newMaker(t, kit)
	companyID := uuid.NewV7()
	_, err := kit.Owner.Exec(t.Context(), `INSERT INTO companies (id, code, name) VALUES ($1, 'PTA', 'PT A')`, companyID)
	require.NoError(t, err)

	for _, one := range []*uuid.UUID{nil, &companyID} {
		run := aRun("203.0.113.1")
		if one != nil {
			run.Actor.CompanyID = *one
		}
		table, err := maker.Make(t.Context(), run, aTable)
		require.NoError(t, err)
		require.Equal(t, [][]string{{"Budi Santoso"}}, table.Rows)

		var entries int
		require.NoError(t, kit.Owner.QueryRow(t.Context(),
			`SELECT count(*) FROM audit_logs WHERE account_id = $1`, run.Actor.AccountID).Scan(&entries))
		require.Equal(t, 1, entries)
		var company *uuid.UUID
		var details map[string]any
		require.NoError(t, kit.Owner.QueryRow(t.Context(),
			`SELECT company_id, details FROM audit_logs WHERE account_id = $1 AND action = 'thing.exported'`,
			run.Actor.AccountID).Scan(&company, &details))
		require.Equal(t, one, company)
		require.Equal(t, map[string]any{
			"columns": []any{"name"}, "filters": []any{"q"}, "rows": float64(1), "selected": true,
		}, details)
	}
}

func TestWithoutItsEntryThereIsNoReport(t *testing.T) {
	kit := testkit.NewDB(t)
	_, err := kit.Owner.Exec(t.Context(), `REVOKE INSERT ON audit_logs FROM hris_app`)
	require.NoError(t, err)
	table, err := newMaker(t, kit).Make(t.Context(), aRun("203.0.113.1"), aTable)
	require.Error(t, err)
	require.Empty(t, table)
}

// S22: the third report at once is refused, and a place comes back also after a failed report.
func TestAtMostTwoReportsRunAtOnce(t *testing.T) {
	kit := testkit.NewDB(t)
	maker := newMaker(t, kit)
	started, finish, done := make(chan struct{}), make(chan struct{}), make(chan error, 2)
	failed := errors.New("read failed")
	for range 2 {
		go func() {
			_, err := maker.Make(t.Context(), aRun("203.0.113.1"), func(context.Context) (report.Table, error) {
				started <- struct{}{}
				<-finish
				return report.Table{}, failed
			})
			done <- err
		}()
		<-started
	}
	_, err := maker.Make(t.Context(), aRun("203.0.113.1"), aTable)
	requireCode(t, err, http.StatusServiceUnavailable, apierror.CodeUnavailable)
	close(finish)
	for range 2 {
		require.ErrorIs(t, <-done, failed)
	}
	_, err = maker.Make(t.Context(), aRun("203.0.113.1"), aTable)
	require.NoError(t, err)
}

// AB5, S15.
func TestReportsAreCountedPerAccountAndPerAddress(t *testing.T) {
	kit := testkit.NewDB(t)
	maker := newMaker(t, kit)
	run := aRun("203.0.113.1")
	for range 10 {
		_, err := maker.Make(t.Context(), run, aTable)
		require.NoError(t, err)
	}
	_, err := maker.Make(t.Context(), run, aTable)
	requireCode(t, err, http.StatusTooManyRequests, apierror.CodeRateLimited)

	for range 50 {
		_, err := maker.Make(t.Context(), aRun("203.0.113.1"), aTable)
		require.NoError(t, err)
	}
	_, err = maker.Make(t.Context(), aRun("203.0.113.1"), aTable)
	requireCode(t, err, http.StatusTooManyRequests, apierror.CodeRateLimited)
	_, err = maker.Make(t.Context(), aRun("203.0.113.2"), aTable)
	require.NoError(t, err)
}
