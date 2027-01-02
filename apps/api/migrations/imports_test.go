package migrations_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

// importRun holds the columns of a run that a test changes.
type importRun struct {
	module, status, existing string
	failure                  any
	rows, counts             string
	wrong, wrongOnUpdate     int
	finished                 bool
	starter                  func(account uuid.UUID) any // nil: the account for a started run, none for a preview
}

func validRun() importRun {
	return importRun{module: "contoh", status: "previewed", existing: "skip", rows: "isi", counts: "{}"}
}

// The limit of the ignored columns holds for both tables.
func TestAnImportKeepsAtMostTwentyIgnoredColumns(t *testing.T) {
	kit := testkit.NewDB(t)
	account := newAccount(t, kit, "sri")
	require.NoError(t, addImportRun(t, kit, newCompany(t, kit, "PTA"), account, nil, validRun()))
	require.NoError(t, addImportBatch(t, kit, account, []uuid.UUID{}, "[]"))
	for table, constraint := range map[string]string{
		"import_runs": "import_runs_ignored_columns_ck", "import_batches": "import_batches_ignored_columns_ck",
	} {
		assert.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM `+table+` WHERE ignored_columns = '{}'`), table)
		set := func(n int) error {
			return run(t, kit, `UPDATE `+table+` SET ignored_columns = array_fill('x'::text, ARRAY[$1::int])`, n)
		}
		require.NoError(t, set(20), table)
		requireViolation(t, set(21), constraint)
	}
}

func addImportRun(t *testing.T, kit *testkit.DB, company, account uuid.UUID, batch any, r importRun) error {
	t.Helper()
	var starter any
	switch {
	case r.starter != nil:
		starter = r.starter(account)
	case r.status != "previewed":
		starter = account
	}
	return run(t, kit, `INSERT INTO import_runs
		(id, company_id, batch_id, module, status, existing, rows, wrong, wrong_on_update, counts, failure, created_by,
			finished_at, started_by)
		VALUES ($1, $2, $3, $4, $5, $6, convert_to($7, 'UTF8'), $8, $9, $10, $11, $12, CASE WHEN $13 THEN now() END, $14)`,
		uuid.NewV7(), company, batch, r.module, r.status, r.existing, r.rows, r.wrong, r.wrongOnUpdate, r.counts, r.failure,
		account, r.finished, starter)
}

func addImportBatch(t *testing.T, kit *testkit.DB, account uuid.UUID, companies []uuid.UUID, rejected string) error {
	t.Helper()
	return run(t, kit, `INSERT INTO import_batches (id, module, created_by, company_ids, rejected)
		VALUES ($1, 'contoh', $2, $3, $4)`, uuid.NewV7(), account, companies, rejected)
}

func TestTheChecksOfAnImportRun(t *testing.T) {
	kit := testkit.NewDB(t)
	account := newAccount(t, kit, "sri")
	ended := func(status string, failure any, rows string) func(*importRun) {
		return func(r *importRun) { r.status, r.failure, r.rows, r.finished = status, failure, rows, true }
	}

	accepted := map[string]func(*importRun){
		"a preview":                    func(*importRun) {},
		"a busy preview":               func(r *importRun) { r.failure = "busy" },
		"pending":                      func(r *importRun) { r.status = "pending" },
		"running":                      func(r *importRun) { r.status = "running" },
		"done":                         ended("done", nil, ""),
		"a failed run":                 ended("failed", "stopped", ""),
		"a run with rows that changed": ended("failed", "rows_changed", "isi"),
		"a changed run without rows":   ended("failed", "rows_changed", ""),
		"update":                       func(r *importRun) { r.existing = "update" },
		"wrong rows":                   func(r *importRun) { r.wrong, r.wrongOnUpdate = 2, 1 },
		"counts":                       func(r *importRun) { r.counts = `{"new": 3}` },
	}
	for name, change := range accepted {
		t.Run(name, func(t *testing.T) {
			r := validRun()
			change(&r)
			require.NoError(t, addImportRun(t, kit, newCompany(t, kit, uuid.New().String()[:8]), account, nil, r))
		})
	}

	company := newCompany(t, kit, "PTA")
	nobody := func(uuid.UUID) any { return nil }
	without := func(change func(*importRun)) func(*importRun) {
		return func(r *importRun) { change(r); r.starter = nobody }
	}
	refused := []struct {
		name, constraint string
		change           func(*importRun)
	}{
		{"empty module", "import_runs_module_ck", func(r *importRun) { r.module = "" }},
		{"module with a dot", "import_runs_module_ck", func(r *importRun) { r.module = "a.b" }},
		{"unknown status", "import_runs_status_ck", func(r *importRun) { r.status = "gone" }},
		{"unknown existing", "import_runs_existing_ck", func(r *importRun) { r.existing = "replace" }},
		{"negative wrong", "import_runs_wrong_ck", func(r *importRun) { r.wrong = -1 }},
		{"negative wrong on update", "import_runs_wrong_on_update_ck", func(r *importRun) { r.wrongOnUpdate = -1 }},
		{"counts as a list", "import_runs_counts_ck", func(r *importRun) { r.counts = "[]" }},
		{"a long failure", "import_runs_failure_code_ck", func(r *importRun) { r.status, r.finished, r.rows, r.failure = "failed", true, "", "Sebuah Teks" }},
		{"done without an end", "import_runs_finished_at_ck", func(r *importRun) { r.status, r.rows = "done", "" }},
		{"pending with an end", "import_runs_finished_at_ck", func(r *importRun) { r.status, r.finished = "pending", true }},
		{"failed without a code", "import_runs_failure_ck", ended("failed", nil, "")},
		{"done with a code", "import_runs_failure_ck", ended("done", "stopped", "")},
		{"a running run with a code", "import_runs_failure_ck", func(r *importRun) { r.status, r.failure = "running", "busy" }},
		{"a preview with another code", "import_runs_failure_ck", func(r *importRun) { r.failure = "stopped" }},
		{"done with rows", "import_runs_rows_ck", ended("done", nil, "isi")},
		{"stopped with rows", "import_runs_rows_ck", ended("failed", "stopped", "isi")},
		{"a preview with a starter", "import_runs_started_by_ck", func(r *importRun) {
			r.starter = func(account uuid.UUID) any { return account }
		}},
		{"pending without a starter", "import_runs_started_by_ck", without(func(r *importRun) { r.status = "pending" })},
		{"running without a starter", "import_runs_started_by_ck", without(func(r *importRun) { r.status = "running" })},
		{"done without a starter", "import_runs_started_by_ck", without(ended("done", nil, ""))},
		{"failed without a starter", "import_runs_started_by_ck", without(ended("failed", "stopped", ""))},
		{"an unknown starter", "import_runs_started_by_fk", func(r *importRun) {
			r.status, r.starter = "pending", func(uuid.UUID) any { return uuid.NewV7() }
		}},
	}
	for _, tc := range refused {
		t.Run(tc.name, func(t *testing.T) {
			r := validRun()
			tc.change(&r)
			requireViolation(t, addImportRun(t, kit, company, account, nil, r), tc.constraint)
		})
	}

	requireViolation(t, addImportRun(t, kit, uuid.NewV7(), account, nil, validRun()), "import_runs_company_id_fk")
	requireViolation(t, addImportRun(t, kit, company, uuid.NewV7(), nil, validRun()), "import_runs_created_by_fk")
	requireViolation(t, addImportRun(t, kit, company, account, uuid.NewV7(), validRun()), "import_runs_batch_id_fk")
}

// D13: one import at a time per Company and module.
func TestOnlyOneImportOfAModuleRunsInACompany(t *testing.T) {
	kit := testkit.NewDB(t)
	account := newAccount(t, kit, "sri")
	ptA, ptB := newCompany(t, kit, "PTA"), newCompany(t, kit, "PTB")
	with := func(module, status string) importRun {
		r := validRun()
		r.module, r.status = module, status
		return r
	}
	require.NoError(t, addImportRun(t, kit, ptA, account, nil, with("contoh", "pending")))

	const index = "import_runs_company_id_module_active_uq"
	requireViolation(t, addImportRun(t, kit, ptA, account, nil, with("contoh", "pending")), index)
	requireViolation(t, addImportRun(t, kit, ptA, account, nil, with("contoh", "running")), index)
	require.NoError(t, addImportRun(t, kit, ptB, account, nil, with("contoh", "pending")))
	require.NoError(t, addImportRun(t, kit, ptA, account, nil, with("lain", "running")))
	require.NoError(t, addImportRun(t, kit, ptA, account, nil, validRun()))
}

func TestTheChecksOfAnImportBatch(t *testing.T) {
	kit := testkit.NewDB(t)
	account := newAccount(t, kit, "sri")
	ids := func(n int) []uuid.UUID {
		found := make([]uuid.UUID, n)
		for i := range found {
			found[i] = uuid.NewV7()
		}
		return found
	}

	require.NoError(t, addImportBatch(t, kit, account, ids(0), "[]"))
	require.NoError(t, addImportBatch(t, kit, account, ids(100), `[{"line": 2}]`))
	requireViolation(t, addImportBatch(t, kit, account, ids(101), "[]"), "import_batches_company_ids_ck")
	requireViolation(t, addImportBatch(t, kit, account, ids(1), "{}"), "import_batches_rejected_ck")
	requireViolation(t, addImportBatch(t, kit, uuid.NewV7(), ids(1), "[]"), "import_batches_created_by_fk")
}

// S09, D16: a run is visible and writable only in its Company. A batch holds no data of a Company, so it has no policy.
func TestAnImportRunIsVisibleAndWritableOnlyInItsCompany(t *testing.T) {
	kit := testkit.NewDB(t)
	account := newAccount(t, kit, "sri")
	ptA, ptB := newCompany(t, kit, "PTA"), newCompany(t, kit, "PTB")
	require.NoError(t, addImportRun(t, kit, ptA, account, nil, validRun()))
	require.NoError(t, addImportRun(t, kit, ptB, account, nil, validRun()))
	companies := func(ctx context.Context, tx pgx.Tx) []uuid.UUID {
		rows, err := tx.Query(ctx, `SELECT company_id FROM import_runs`)
		require.NoError(t, err)
		found, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		require.NoError(t, err)
		return found
	}
	inA := func(fn func(ctx context.Context, tx pgx.Tx) error) error {
		return db.InCompany(t.Context(), kit.App, ptA, fn)
	}
	nothing := func(fn func(ctx context.Context, tx pgx.Tx) error) error { return db.InTx(t.Context(), kit.App, fn) }

	require.NoError(t, inA(func(ctx context.Context, tx pgx.Tx) error {
		assert.Equal(t, []uuid.UUID{ptA}, companies(ctx, tx))
		return nil
	}))
	require.NoError(t, nothing(func(ctx context.Context, tx pgx.Tx) error {
		assert.Empty(t, companies(ctx, tx))
		return nil
	}))
	require.NoError(t, inA(affected(0, `UPDATE import_runs SET status = 'pending' WHERE company_id = $1`, ptB)(t)))
	require.NoError(t, inA(affected(0, `DELETE FROM import_runs WHERE company_id = $1`, ptB)(t)))
	requireCode(t, inA(func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE import_runs SET company_id = $1`, ptB)
		return err
	}), codeDenied)
	requireCode(t, inA(func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO import_runs (id, company_id, module, created_by, rows)
			VALUES ($1, $2, 'contoh', $3, '')`, uuid.NewV7(), ptB, account)
		return err
	}), codeDenied)
}

// D02: the schedules and the status read an index.
func TestTheIndexesOfTheImportTables(t *testing.T) {
	kit := testkit.NewDB(t)

	require.Equal(t, []string{
		"import_batches_created_at_idx",
		"import_batches_created_by_idx",
		"import_batches_pkey",
		"import_runs_batch_id_idx",
		"import_runs_company_id_created_at_idx",
		"import_runs_company_id_id_uq",
		"import_runs_company_id_module_active_uq",
		"import_runs_created_by_idx",
		"import_runs_pkey",
		"import_runs_started_by_idx",
		"import_runs_updated_at_active_idx",
	}, names(t, kit, `SELECT indexname FROM pg_indexes WHERE tablename IN ('import_batches', 'import_runs') ORDER BY 1`))
}
