package location_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/modules/location"
	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/imports"
	"hris/api/internal/platform/testkit"
)

func (i importer) start(t *testing.T, id, existing string) testkit.Response {
	t.Helper()
	return i.kit.Do(t, testkit.Request{
		Method: http.MethodPost, Path: i.m.importBase + "/" + id + "/start", Token: i.who.Token, CompanyID: i.company,
		Body: body{"existing": existing},
	})
}

func (i importer) started(t *testing.T, id, existing string) location.LocationImportDTO {
	t.Helper()
	return answer[location.LocationImportDTO](t, i.start(t, id, existing), http.StatusAccepted)
}

// queuedJob is a job of the run in the queue of River.
type queuedJob struct {
	Queue       string
	MaxAttempts int
	Args        map[string]string
}

func (i importer) jobs(t *testing.T) []queuedJob {
	t.Helper()
	rows, err := i.kit.Owner.Query(t.Context(),
		`SELECT queue, max_attempts, args::text FROM river_job WHERE kind = 'location.import' ORDER BY id`)
	require.NoError(t, err)
	defer rows.Close()
	out := []queuedJob{}
	for rows.Next() {
		var one queuedJob
		var args string
		require.NoError(t, rows.Scan(&one.Queue, &one.MaxAttempts, &args))
		require.NoError(t, json.Unmarshal([]byte(args), &one.Args))
		out = append(out, one)
	}
	require.NoError(t, rows.Err())
	return out
}

// twoCompanies is a Group importer with PT A and PT B, whose codes a file names.
func twoCompanies(t *testing.T) (importer, uuid.UUID) {
	t.Helper()
	i := newImporter(t, groupMode)
	ptB := i.kit.NewCompany(t)
	giveCode(t, i.kit, i.company, "PTA", "PT A")
	giveCode(t, i.kit, ptB, "PTB", "PT B")
	return i, ptB
}

// colleague is another person with the same key. An upload replaces only the previews of its own person.
func (i importer) colleague(t *testing.T) importer {
	t.Helper()
	i.who = i.m.signIn(t, i.kit, i.company, i.m.imports)
	return i
}

// oneRun is a preview of one right row, in the mode of the importer.
func (i importer) oneRun(t *testing.T) location.LocationImportDTO {
	t.Helper()
	row, header := lokasi("A"), headerOf(i.m)
	if i.m.name == groupMode.name {
		giveCode(t, i.kit, i.company, "PTA", "PT A")
		row = "PTA;" + row
	}
	return i.preview(t, csvOf(header, row))
}

// J02, J04, BR20: the start makes the run pending and inserts one job that holds two ids only.
func TestAStartMakesTheRunPendingWithOneJob(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		i := newImporter(t, m)
		found := i.oneRun(t)

		got := i.started(t, found.ID, "skip")

		require.Equal(t, "running", got.Status)
		require.Equal(t, "pending", got.Companies[0].Status)
		var runID uuid.UUID
		require.NoError(t, i.kit.Owner.QueryRow(t.Context(), `SELECT id FROM import_runs`).Scan(&runID))
		require.Equal(t, []queuedJob{{
			Queue: "heavy", MaxAttempts: 5,
			Args: map[string]string{"company_id": i.company.String(), "run_id": runID.String()},
		}}, i.jobs(t))
		require.Equal(t, []string{"location_import.uploaded", "location_import.started"}, i.kit.AuditActions(t, runID))
		require.Equal(t, 1, i.count(t, `SELECT count(*) FROM audit_logs WHERE action = 'location_import.started'
			AND company_id = $1 AND account_id = $2 AND details = '{"existing": "skip"}'`, i.company, i.who.AccountID))
	})
}

// BR25, AC21: a file with a wrong row cannot start, and no job exists.
func TestAFileWithAWrongRowCannotStart(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		i := newImporter(t, m)
		row, header := lokasi("A"), headerOf(m)
		wrong := "B;Lokasi B;Jalan;Kebun;55271;Gedongtengen;;;;;;"
		if m.name == groupMode.name {
			giveCode(t, i.kit, i.company, "PTA", "PT A")
			row, wrong = "PTA;"+row, "PTA;"+wrong
		}
		found := i.preview(t, csvOf(header, row, wrong))

		for _, existing := range []string{"skip", "update"} {
			testkit.RequireError(t, i.start(t, found.ID, existing), http.StatusConflict, apierror.CodeImportHasErrors)
		}
		require.Empty(t, i.jobs(t))
		require.Equal(t, 1, i.count(t, `SELECT count(*) FROM import_runs WHERE status = 'previewed'`))
	})
}

// BR26, AC26: a row that only an update refuses locks "update" and not "skip".
func TestARowThatOnlyAnUpdateRefusesStartsWithSkip(t *testing.T) {
	i := newImporter(t, companyMode)
	admin := companyMode.admin(t, i.kit, i.company)
	closed := admin.add(t, newBody("JKT-02"))
	answer[location.LocationDTO](t, admin.do(t, http.MethodPost, "/"+closed.ID.String()+"/deactivate",
		body{"version": closed.Version}), http.StatusOK)
	found := i.preview(t, csvOf(companyHeader, lokasi("JKT-02")))

	testkit.RequireError(t, i.start(t, found.ID, "update"), http.StatusConflict, apierror.CodeImportHasErrors)
	require.Empty(t, i.jobs(t))
	require.Equal(t, "pending", i.started(t, found.ID, "skip").Companies[0].Status)
}

// api.md: a second start is invalid_state, and a wrong row comes first.
func TestAStartOfARunThatIsNoPreviewIsRefused(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		i := newImporter(t, m)
		found := i.oneRun(t)
		i.started(t, found.ID, "skip")

		testkit.RequireError(t, i.start(t, found.ID, "skip"), http.StatusConflict, apierror.CodeInvalidState)
		require.Len(t, i.jobs(t), 1)
	})
}

// AB7: the id of another Company, mode, or module is not found at the start.
func TestAStartOfAnotherCompanyOrModeIsNotFound(t *testing.T) {
	company := newImporter(t, companyMode)
	kit := company.kit
	ptB := kit.NewCompany(t)
	other := importer{kit: kit, handler: company.handler, m: companyMode, company: ptB, who: companyMode.signIn(t, kit, ptB, companyMode.imports)}
	group := importer{kit: kit, handler: company.handler, m: groupMode, company: company.company, who: groupMode.signIn(t, kit, company.company, groupMode.imports)}
	ofB := other.preview(t, csvOf(companyHeader, lokasi("A"))).ID
	giveCode(t, kit, ptB, "PTB", "PT B")
	batch := group.preview(t, csvOf(groupHeader, "PTB;"+lokasi("Z"))).ID
	var runOfBatch string
	require.NoError(t, kit.Owner.QueryRow(t.Context(), `SELECT id FROM import_runs WHERE batch_id = $1`, batch).Scan(&runOfBatch))

	for _, one := range []struct {
		name string
		by   importer
		id   string
	}{
		{"another Company", company, ofB},
		{"a batch in the Company mode", company, batch},
		{"a run of a batch in the Company mode", other, runOfBatch},
		{"a run in the Group mode", group, ofB},
		{"an unknown id", company, anImportID},
		{"an unknown id in the Group mode", group, anImportID},
	} {
		t.Run(one.name, func(t *testing.T) {
			testkit.RequireError(t, one.by.start(t, one.id, "skip"), http.StatusNotFound, apierror.CodeNotFound)
		})
	}
	require.Empty(t, company.jobs(t))
}

// J11, data.md: one import of Locations at a time in a Company; the refused preview says so.
func TestAStartWhileAnotherImportRunsIsRefusedAndKeptAsBusy(t *testing.T) {
	i := newImporter(t, companyMode)
	first := i.preview(t, csvOf(companyHeader, lokasi("A"))).ID
	second := i.colleague(t).preview(t, csvOf(companyHeader, lokasi("B"))).ID
	i.started(t, first, "skip")

	testkit.RequireError(t, i.start(t, second, "skip"), http.StatusConflict, apierror.CodeInvalidState)

	got := answer[location.LocationImportDTO](t, i.get(t, "/"+second), http.StatusOK)
	require.Equal(t, "previewed", got.Companies[0].Status)
	require.Equal(t, ptr(imports.FailureBusy), got.Companies[0].Failure)
	require.Len(t, i.jobs(t), 1)
	require.Equal(t, 1, i.count(t, `SELECT count(*) FROM audit_logs WHERE action = 'location_import.started'`))
}

// AB9, D12, T07: ten parallel starts of one run give one start and one job.
func TestTenParallelStartsInsertOneJob(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		i := newImporter(t, m)
		found := i.oneRun(t)
		release := i.holdRuns(t)

		statuses := make([]int, 10)
		var wg sync.WaitGroup
		for n := range statuses {
			wg.Go(func() { statuses[n] = i.start(t, found.ID, "skip").Status })
		}
		i.kit.WaitForLockWaiters(t, 10)
		release()
		wg.Wait()

		slices.Sort(statuses)
		require.Equal(t, append([]int{http.StatusAccepted}, slices.Repeat([]int{http.StatusConflict}, 9)...), statuses)
		require.Len(t, i.jobs(t), 1)
		require.Equal(t, 1, i.count(t, `SELECT count(*) FROM audit_logs WHERE action = 'location_import.started'`))
	})
}

// holdRuns locks every run in a transaction of the owner. The returned function releases it.
func (i importer) holdRuns(t *testing.T) (release func()) {
	t.Helper()
	tx, err := i.kit.Owner.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	_, err = tx.Exec(t.Context(), `SELECT id FROM import_runs FOR UPDATE`)
	require.NoError(t, err)
	return func() {
		t.Helper()
		require.NoError(t, tx.Commit(t.Context()))
	}
}

// BR28: a start against the clean-up gives a started run with its job, or no run and no job.
func TestAStartAgainstTheCleanUpNeverLeavesAHalfResult(t *testing.T) {
	i := newImporter(t, companyMode)
	found := i.oneRun(t)
	_, err := i.kit.Owner.Exec(t.Context(), `UPDATE import_runs SET created_at = now() - interval '2 days'`)
	require.NoError(t, err)
	release := i.holdRuns(t)

	var status int
	var cleanupErr error
	var wg sync.WaitGroup
	wg.Go(func() { status = i.start(t, found.ID, "skip").Status })
	wg.Go(func() { _, cleanupErr = imports.New(i.kit.App).Cleanup(t.Context()) })
	i.kit.WaitForLockWaiters(t, 2)
	release()
	wg.Wait()

	require.NoError(t, cleanupErr)
	pending := i.count(t, `SELECT count(*) FROM import_runs WHERE status = 'pending'`)
	if status == http.StatusAccepted {
		require.Equal(t, 1, pending)
		require.Len(t, i.jobs(t), 1)
		return
	}
	require.Equal(t, http.StatusNotFound, status)
	require.Zero(t, i.count(t, `SELECT count(*) FROM import_runs`))
	require.Empty(t, i.jobs(t))
}

// api.md: the Group start starts each Company alone. A busy one stays a preview and says so.
func TestAGroupStartStartsEachCompanyAlone(t *testing.T) {
	i, ptB := twoCompanies(t)
	busy := i.preview(t, csvOf(groupHeader, "PTB;"+lokasi("Z")))
	i.started(t, busy.ID, "skip")
	found := i.preview(t, csvOf(groupHeader, "PTA;"+lokasi("A"), "PTB;"+lokasi("B")))

	got := i.started(t, found.ID, "skip")

	require.Equal(t, "running", got.Status)
	require.Equal(t, "pending", got.Companies[0].Status)
	require.Equal(t, "previewed", got.Companies[1].Status)
	require.Equal(t, ptr(imports.FailureBusy), got.Companies[1].Failure)
	require.Len(t, i.jobs(t), 2)
	require.Equal(t, ptB.String(), i.jobs(t)[0].Args["company_id"])

	// The same call again starts only what is still a preview; a batch without one is invalid_state.
	again := i.started(t, found.ID, "skip")
	require.Equal(t, "previewed", again.Companies[1].Status, "202 while each preview is busy")
	_, err := i.kit.Owner.Exec(t.Context(), `UPDATE import_runs SET status = 'failed', failure = 'stopped', rows = '',
		finished_at = now() WHERE status = 'pending'`)
	require.NoError(t, err)
	done := i.started(t, found.ID, "skip")
	require.Equal(t, "pending", done.Companies[1].Status)
	testkit.RequireError(t, i.start(t, found.ID, "skip"), http.StatusConflict, apierror.CodeInvalidState)
}

// BR25: a wrong row of one Company, or an unknown code, refuses the whole batch.
func TestAGroupStartWithAWrongRowStartsNothing(t *testing.T) {
	i, _ := twoCompanies(t)
	found := i.preview(t, csvOf(groupHeader, "PTA;"+lokasi("A"), "XXX;"+lokasi("B")))

	testkit.RequireError(t, i.start(t, found.ID, "skip"), http.StatusConflict, apierror.CodeImportHasErrors)
	require.Empty(t, i.jobs(t))
	require.Equal(t, 1, i.count(t, `SELECT count(*) FROM import_runs WHERE status = 'previewed'`))
}

// api.md: one Company with an unexpected error does not hide what already started.
func TestACompanyThatFailsAtTheGroupStartDoesNotHideTheStartedOne(t *testing.T) {
	i, ptB := twoCompanies(t)
	found := i.preview(t, csvOf(groupHeader, "PTA;"+lokasi("A"), "PTB;"+lokasi("B")))
	i.failStartOf(t, ptB)

	got := i.started(t, found.ID, "skip")

	require.Equal(t, "pending", got.Companies[0].Status)
	require.Equal(t, "previewed", got.Companies[1].Status)
	require.Len(t, i.jobs(t), 1)
}

// With nothing started, an unexpected error stays an error.
func TestAGroupStartThatStartsNothingAfterAnErrorIsAServerError(t *testing.T) {
	i, ptB := twoCompanies(t)
	found := i.preview(t, csvOf(groupHeader, "PTB;"+lokasi("B")))
	i.failStartOf(t, ptB)

	testkit.RequireError(t, i.start(t, found.ID, "skip"), http.StatusInternalServerError, apierror.CodeInternal)
	require.Empty(t, i.jobs(t))
}

// failStartOf makes the start of the runs of one Company fail in the database.
func (i importer) failStartOf(t *testing.T, companyID uuid.UUID) {
	t.Helper()
	_, err := i.kit.Owner.Exec(t.Context(), fmt.Sprintf(`
		CREATE FUNCTION refuse_start() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'refused'; END $$;
		CREATE TRIGGER refuse_start BEFORE UPDATE ON import_runs FOR EACH ROW
			WHEN (NEW.company_id = '%s' AND NEW.status = 'pending') EXECUTE FUNCTION refuse_start()`, companyID))
	require.NoError(t, err)
}

// N4: two batches that share a Company start at once. That Company gets one import, and the other run of it stays a
// preview that says busy. The other Company of the batch starts.
func TestTwoBatchesThatShareACompanyStartedAtOnceGiveItOneImport(t *testing.T) {
	i, ptB := twoCompanies(t)
	first := i.preview(t, csvOf(groupHeader, "PTA;"+lokasi("A"), "PTB;"+lokasi("B")))
	second := i.colleague(t).preview(t, csvOf(groupHeader, "PTB;"+lokasi("C")))
	release := i.holdRuns(t)

	statuses := make([]int, 2)
	var wg sync.WaitGroup
	for n, id := range []string{first.ID, second.ID} {
		wg.Go(func() { statuses[n] = i.start(t, id, "skip").Status })
	}
	i.kit.WaitForLockWaiters(t, 2)
	release()
	wg.Wait()

	require.Equal(t, []int{http.StatusAccepted, http.StatusAccepted}, statuses)
	require.Equal(t, 1, i.count(t, `SELECT count(*) FROM import_runs WHERE company_id = $1 AND status = 'pending'`, ptB))
	require.Equal(t, 1, i.count(t, `SELECT count(*) FROM import_runs WHERE company_id = $1 AND status = 'previewed'
		AND failure = 'busy'`, ptB))
	require.Equal(t, 1, i.count(t, `SELECT count(*) FROM import_runs WHERE company_id = $1 AND status = 'pending'`, i.company))
	require.Len(t, i.jobs(t), 2)
}
