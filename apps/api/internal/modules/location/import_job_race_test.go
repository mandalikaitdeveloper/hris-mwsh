package location_test

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/location"
	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/imports"
	"hris/api/internal/platform/permission"
	"hris/api/internal/platform/testkit"
)

// N4: the races of the worker, each with real parallel transactions.

func (i importer) startedRun(t *testing.T, existing string, rows ...string) {
	t.Helper()
	found := i.preview(t, csvOf(companyHeader, rows...))
	i.started(t, found.ID, existing)
}

// writerActor is a person who may change Locations in the Company.
func (i importer) writerActor(t *testing.T) actor.Actor {
	t.Helper()
	return companyActor(t, i.kit.DB, i.company, permission.LocationWrite, permission.LocationDelete)
}

// AB9, J03: the job twice at once writes once.
func TestTheJobTwiceAtOnceWritesOnce(t *testing.T) {
	i := newImporter(t, companyMode)
	i.startedRun(t, "skip", lokasi("A"), lokasi("B"))
	svc, runID := i.writer(t), i.runOf(t, i.company)
	release := i.holdCount(t)

	errs := make([]error, 2)
	var wg sync.WaitGroup
	for n := range errs {
		wg.Go(func() { errs[n] = svc.RunImport(t.Context(), i.company, runID, 4) })
	}
	i.kit.WaitForLockWaiters(t, 2)
	release()
	wg.Wait()

	if errs[0] != nil {
		errs[0], errs[1] = errs[1], errs[0]
	}
	require.NoError(t, errs[0])
	require.ErrorIs(t, errs[1], imports.ErrEnded)
	require.Len(t, i.stored(t, i.company), 2)
	require.Equal(t, 1, i.count(t, `SELECT count(*) FROM audit_logs WHERE action = 'location_import.finished'`))
}

// An add of the same code that holds the count lock first wins; the import then sees it.
func TestAnImportAgainstAnAddWithTheSameCodeNeverStoresTwo(t *testing.T) {
	i := newImporter(t, companyMode)
	i.startedRun(t, "skip", lokasi("A"))
	svc, runID := i.writer(t), i.runOf(t, i.company)
	release := i.holdCount(t)

	var importErr, addErr error
	var wg sync.WaitGroup
	wg.Go(func() { importErr = svc.RunImport(t.Context(), i.company, runID, 4) })
	wg.Go(func() {
		_, addErr = svc.Add(t.Context(), i.writerActor(t), i.company, raceInput("a", "Nama Lain"))
	})
	i.kit.WaitForLockWaiters(t, 2)
	release()
	wg.Wait()

	require.Len(t, i.stored(t, i.company), 1)
	require.NoError(t, importErr, "a row that matches the Location of the add is left with skip")
	if addErr != nil {
		require.ErrorIs(t, addErr, location.ErrCodeTaken)
	}
}

// A change by the form that takes a code of the file between the check and the write stops the transaction, and the
// next attempt finds the row existing.
func TestAUniqueViolationRollsBackAndTheNextAttemptDecidesAgain(t *testing.T) {
	i := newImporter(t, companyMode)
	admin := companyMode.admin(t, i.kit, i.company)
	other := admin.add(t, newBody("Z"))
	i.startedRun(t, "skip", lokasi("A"), lokasi("B"))
	svc, runID := i.writer(t), i.runOf(t, i.company)

	tx, err := i.kit.Owner.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(context.WithoutCancel(t.Context())) })
	_, err = tx.Exec(t.Context(), `UPDATE locations SET code = 'A' WHERE id = $1`, other.ID)
	require.NoError(t, err)
	var first error
	var wg sync.WaitGroup
	wg.Go(func() { first = svc.RunImport(t.Context(), i.company, runID, 4) })
	i.kit.WaitForLockWaiters(t, 1)
	require.NoError(t, tx.Commit(t.Context()))
	wg.Wait()

	require.ErrorIs(t, first, location.ErrCodeTaken)
	require.Len(t, i.stored(t, i.company), 1, "the whole transaction went back")

	require.NoError(t, svc.RunImport(t.Context(), i.company, runID, 4))
	require.Len(t, i.stored(t, i.company), 2)
	require.Equal(t, 1, i.count(t, `SELECT count(*) FROM import_runs WHERE status = 'done'
		AND counts->>'added' = '1' AND counts->>'skipped' = '1'`))
}

// BR27, D14: at 499 Locations, an import and an add give exactly 500.
func TestAnImportAndAnAddAt499LocationsKeepTheLimit(t *testing.T) {
	i := newImporter(t, companyMode)
	i.exec(t, fmt.Sprintf(`INSERT INTO locations (id, company_id, code, name, kind, address, district_code, time_zone)
		SELECT gen_random_uuid(), '%s', 'K' || n, 'Nama ' || n, 'office', 'Jalan', '34.71.05', 'Asia/Jakarta'
		FROM generate_series(1, 499) n`, i.company))
	i.startedRun(t, "skip", lokasi("BARU"))
	svc, runID := i.writer(t), i.runOf(t, i.company)
	release := i.holdCount(t)

	var importErr, addErr error
	var wg sync.WaitGroup
	wg.Go(func() { importErr = svc.RunImport(t.Context(), i.company, runID, 4) })
	wg.Go(func() {
		_, addErr = svc.Add(t.Context(), i.writerActor(t), i.company, raceInput("TAMBAH", "Nama Tambah"))
	})
	i.kit.WaitForLockWaiters(t, 2)
	release()
	wg.Wait()

	require.Equal(t, 500, i.count(t, `SELECT count(*) FROM locations WHERE company_id = $1`, i.company))
	if addErr == nil {
		require.Error(t, importErr)
		require.Equal(t, 1, i.count(t, `SELECT count(*) FROM import_runs WHERE failure = 'rows_changed'`))
		return
	}
	require.ErrorIs(t, addErr, location.ErrLimitReached)
	require.NoError(t, importErr)
}

// BR31: a row that passed at the preview fails when the Company has no room now.
func TestAPreviewWithoutRoomAtTheJobIsRefused(t *testing.T) {
	i := newImporter(t, companyMode)
	i.exec(t, fmt.Sprintf(`INSERT INTO locations (id, company_id, code, name, kind, address, district_code, time_zone)
		SELECT gen_random_uuid(), '%s', 'K' || n, 'Nama ' || n, 'office', 'Jalan', '34.71.05', 'Asia/Jakarta'
		FROM generate_series(1, 499) n`, i.company))
	i.startedRun(t, "skip", lokasi("BARU"))
	companyMode.admin(t, i.kit, i.company).add(t, with(newBody("K500"), body{"district_code": "34.71.05"}))

	i.work(t)

	require.Equal(t, 1, i.count(t, `SELECT count(*) FROM import_runs WHERE failure = 'rows_changed' AND wrong = 1`))
	require.Equal(t, 500, i.count(t, `SELECT count(*) FROM locations WHERE company_id = $1`, i.company))
}

// D14: the Location that a row updates is locked from the read to the write. The change of the form waits and then
// finds a newer version. A trigger holds the worker between the two.
func TestAChangeByTheFormCannotSlipBetweenTheReadAndTheWrite(t *testing.T) {
	i := newImporter(t, companyMode)
	admin := companyMode.admin(t, i.kit, i.company)
	stored := admin.add(t, with(newBody("JKT-01"), body{"district_code": "34.71.05", "phone": "021 1"}))
	// The new row is inserted before the matched row is updated, so the worker waits after it locked and read.
	i.startedRun(t, "update",
		"JKT-01;Nama Dari Berkas;Jalan Contoh 1;Kantor;55271;Gedongtengen;;;;;;",
		lokasi("BARU"))
	i.exec(t, `CREATE FUNCTION pause_insert() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
			PERFORM pg_advisory_xact_lock(4242); RETURN NEW; END $$;
		CREATE TRIGGER pause_insert BEFORE INSERT ON locations FOR EACH ROW EXECUTE FUNCTION pause_insert()`)
	pause, err := i.kit.Owner.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = pause.Rollback(context.WithoutCancel(t.Context())) })
	_, err = pause.Exec(t.Context(), `SELECT pg_advisory_xact_lock(4242)`)
	require.NoError(t, err)
	svc, runID := i.writer(t), i.runOf(t, i.company)
	who := i.writerActor(t)

	var importErr, changeErr error
	var wg sync.WaitGroup
	wg.Go(func() { importErr = svc.RunImport(t.Context(), i.company, runID, 4) })
	i.kit.WaitForLockWaiters(t, 1)
	change := location.LocationChange{LocationInput: raceInput("JKT-01", "Nama Dari Form"), Version: stored.Version}
	change.DistrictCode = "34.71.05"
	wg.Go(func() { _, changeErr = svc.Change(t.Context(), who, i.company, stored.ID, change) })
	i.kit.WaitForLockWaiters(t, 2)
	require.NoError(t, pause.Commit(t.Context()))
	wg.Wait()

	require.NoError(t, importErr)
	require.ErrorIs(t, changeErr, location.ErrStaleVersion)
	require.Equal(t, "Nama Dari Berkas", i.stored(t, i.company)[1].Name)
}

// BR24: the worker takes the stored values of the moment of the write, also when they changed after the preview.
func TestTheWorkerUsesTheStoredLocationOfTheMoment(t *testing.T) {
	i := newImporter(t, companyMode)
	admin := companyMode.admin(t, i.kit, i.company)
	stored := admin.add(t, with(newBody("JKT-01"), body{"district_code": "34.71.05", "phone": "021 1"}))
	i.startedRun(t, "update", "JKT-01;Nama Dari Berkas;Jalan Contoh 1;Kantor;55271;Gedongtengen;;;;;;")
	admin.replace(t, stored.ID, with(newBody("JKT-01"), body{"district_code": "34.71.05", "phone": "021 9", "version": stored.Version}))

	i.work(t)

	after := i.stored(t, i.company)[0]
	require.Equal(t, ptr("021 9"), after.Phone)
	require.Equal(t, "Nama Dari Berkas", after.Name)
	require.Equal(t, int32(3), after.Version)
}

// D09, T09: the worker costs the same statements for 20 rows and for 500, with rows to add and to update in both.
func TestTheWorkerRunsTheSameStatementsForTwentyAndFiveHundredRows(t *testing.T) {
	count := func(rows int) int64 {
		i := newImporter(t, companyMode)
		i.exec(t, fmt.Sprintf(`INSERT INTO locations (id, company_id, code, name, kind, address, district_code, time_zone)
			SELECT gen_random_uuid(), '%s', 'K' || n, 'Lokasi K' || n, 'office', 'Jalan', '34.71.05', 'Asia/Jakarta'
			FROM generate_series(0, 4) n`, i.company))
		lines := make([]string, rows)
		for n := range lines {
			lines[n] = lokasi("K" + strconv.Itoa(n))
		}
		i.startedRun(t, "update", lines...)
		svc, runID := i.writer(t), i.runOf(t, i.company)
		total := testkit.CountStatements(t.Context(), func(ctx context.Context) {
			require.NoError(t, svc.RunImport(ctx, i.company, runID, 4))
		})
		require.Equal(t, 1, i.count(t, `SELECT count(*) FROM import_runs WHERE status = 'done'
			AND counts->>'added' = $1 AND counts->>'updated' = '5'`, strconv.Itoa(rows-5)))
		return total
	}

	twenty := count(20)
	require.Positive(t, twenty)
	require.Equal(t, twenty, count(500))
}
