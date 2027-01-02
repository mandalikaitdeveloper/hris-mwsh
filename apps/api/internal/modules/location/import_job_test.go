package location_test

import (
	"context"
	"log/slog"
	"net/http"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/app"
	"hris/api/internal/modules/auth"
	companies "hris/api/internal/modules/company"
	"hris/api/internal/modules/location"
	"hris/api/internal/modules/organization"
	"hris/api/internal/platform/geozone"
	"hris/api/internal/platform/jobs"
)

// work runs the worker as cmd/worker does until no import job waits or runs.
func (i importer) work(t *testing.T) {
	t.Helper()
	wired, err := app.New(app.Deps{Pool: i.kit.App})
	require.NoError(t, err)
	registrations, _ := wired.Jobs()
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	ended := make(chan error, 1)
	go func() {
		ended <- jobs.Work(ctx, i.kit.App, registrations, nil, slog.New(slog.DiscardHandler))
	}()
	require.Eventually(t, func() bool {
		var open int
		err := i.kit.Owner.QueryRow(t.Context(), `SELECT count(*) FROM river_job WHERE kind = 'location.import'
			AND state IN ('available', 'pending', 'running', 'retryable', 'scheduled')`).Scan(&open)
		return err == nil && open == 0
	}, 60*time.Second, 50*time.Millisecond)
	stop()
	require.NoError(t, <-ended)
}

// writer is the service that a worker calls, for a test that calls it without River.
func (i importer) writer(t *testing.T) *location.Service {
	t.Helper()
	zones, err := geozone.NewFinder()
	require.NoError(t, err)
	group := companies.New(companies.Deps{Pool: i.kit.App})
	return location.New(location.Deps{
		Pool: i.kit.App, Companies: group, Zones: zones, AccountActive: auth.AccountActive,
		Organizations: organization.New(organization.Deps{Pool: i.kit.App, Companies: group}),
	})
}

// runOf is the id of the run of the Company.
func (i importer) runOf(t *testing.T, companyID uuid.UUID) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	require.NoError(t, i.kit.Owner.QueryRow(t.Context(),
		`SELECT id FROM import_runs WHERE company_id = $1 ORDER BY created_at DESC LIMIT 1`, companyID).Scan(&id))
	return id
}

// imported uploads, starts, and works one file, and returns the answer after the end.
func (i importer) imported(t *testing.T, existing string, content []byte) location.LocationImportDTO {
	t.Helper()
	found := i.preview(t, content)
	i.started(t, found.ID, existing)
	i.work(t)
	return answer[location.LocationImportDTO](t, i.get(t, "/"+found.ID), http.StatusOK)
}

func counts(c location.LocationImportCompanyDTO) []int32 {
	return []int32{c.Added, c.Updated, c.Unchanged, c.Skipped}
}

type storedLocation struct {
	Code, Name, Kind, District, Zone string
	Village, Postal, Phone           *string
	Latitude, Longitude              *float64
	Radius                           *int32
	Version                          int32
}

func (i importer) stored(t *testing.T, companyID uuid.UUID) []storedLocation {
	t.Helper()
	rows, err := i.kit.Owner.Query(t.Context(), `
		SELECT code, name, kind, district_code, time_zone, village_code, postal_code, phone, latitude, longitude,
			radius_m, version
		FROM locations WHERE company_id = $1 ORDER BY code`, companyID)
	require.NoError(t, err)
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[storedLocation])
	require.NoError(t, err)
	return out
}

const gedongtengen = "34.71.05"

// BR20, BR22, AC21: a full run from the upload to the end of the job, in both modes. The run keeps its counts and no
// rows.
func TestAnImportWritesTheRowsOfTheFile(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		i := newImporter(t, m)
		rows := []string{
			"A;Lokasi A;Jalan Contoh 1;Kantor;55271;Gedongtengen;;;0274 1;-7,7925119;110,3658;",
			"B;Lokasi B;Jalan Contoh 2;Gudang;55271;Gedongtengen;;WITA;;;;",
		}
		if m.name == groupMode.name {
			giveCode(t, i.kit, i.company, "PTA", "PT A")
			rows[0], rows[1] = "PTA;"+rows[0], "PTA;"+rows[1]
		}

		got := i.imported(t, "skip", csvOf(headerOf(m), rows...))

		require.Equal(t, "done", got.Status)
		require.Equal(t, "done", got.Companies[0].Status)
		require.Nil(t, got.Companies[0].Failure)
		require.Equal(t, []int32{2, 0, 0, 0}, counts(got.Companies[0]))
		require.Equal(t, []storedLocation{
			{
				Code: "A", Name: "Lokasi A", Kind: "office", District: gedongtengen, Zone: "Asia/Jakarta",
				Postal: ptr("55271"), Phone: ptr("0274 1"), Latitude: ptr(-7.792512), Longitude: ptr(110.3658),
				Radius: ptr(int32(100)), Version: 1,
			},
			{
				Code: "B", Name: "Lokasi B", Kind: "warehouse", District: gedongtengen, Zone: "Asia/Makassar",
				Postal: ptr("55271"), Version: 1,
			},
		}, i.stored(t, i.company))
		runID := i.runOf(t, i.company)
		require.Equal(t, []string{"location_import.uploaded", "location_import.started", "location_import.finished"},
			i.kit.AuditActions(t, runID))
		require.Equal(t, 1, i.count(t, `SELECT count(*) FROM import_runs WHERE octet_length(rows) = 0`))
		require.Zero(t, i.count(t, `SELECT count(*) FROM audit_logs WHERE action LIKE 'location.%'
			OR details::text LIKE '%Lokasi%'`))
		require.Equal(t, 1, i.count(t, `SELECT count(*) FROM river_job WHERE state = 'completed'`))
	})
}

// BR23, BR24, AC25: skip leaves a match; update changes the sent values, keeps an empty optional cell, and raises the
// version only for a change.
func TestAnImportSkipsOrUpdatesTheMatches(t *testing.T) {
	setup := func(t *testing.T) importer {
		t.Helper()
		i := newImporter(t, companyMode)
		admin := companyMode.admin(t, i.kit, i.company)
		admin.add(t, with(newBody("JKT-01"), body{
			"district_code": "31.71.01", "village_code": "31.71.01.1001", "phone": "021 1", "time_zone": "Asia/Makassar",
		}))
		admin.add(t, with(newBody("JKT-02"), body{"district_code": gedongtengen, "phone": "021 2",
			"point": body{"latitude": -7.79, "longitude": 110.36, "radius_m": 250}}))
		admin.add(t, with(newBody("JKT-03"), body{"district_code": gedongtengen, "postal_code": "55271"}))
		return i
	}

	t.Run("skip", func(t *testing.T) {
		i := setup(t)
		found := i.preview(t, csvOf(companyHeader,
			"jkt-01;Nama Baru;Jalan Baru;Outlet;55271;Gedongtengen;;;;;;",
			"NEW;Lokasi Baru;Jalan;Kantor;55271;Gedongtengen;;;;;;"))
		before := i.stored(t, i.company)
		i.started(t, found.ID, "skip")
		i.work(t)

		got := answer[location.LocationImportDTO](t, i.get(t, "/"+found.ID), http.StatusOK)
		require.Equal(t, []int32{1, 0, 0, 1}, counts(got.Companies[0]))
		after := i.stored(t, i.company)
		require.Len(t, after, 4)
		require.Equal(t, before, after[:3], "a skipped row changes nothing")
	})

	t.Run("update", func(t *testing.T) {
		i := setup(t)
		got := i.imported(t, "update", csvOf(companyHeader,
			"jkt-01;Nama Baru;Jalan Baru;Outlet;55271;Gedongtengen;;;;;;",
			"JKT-02;Lokasi JKT-02;Jalan Contoh 1;Kantor;55271;Gedongtengen;;;;-7,8;110,36;",
			"JKT-03;Lokasi JKT-03;Jalan Contoh 1;Kantor;55271;Gedongtengen;;;;;;",
			"NEW;Lokasi Baru;Jalan;Kantor;55271;Gedongtengen;;;;;;"))

		require.Equal(t, []int32{1, 2, 1, 0}, counts(got.Companies[0]))
		after := i.stored(t, i.company)
		require.Equal(t, storedLocation{
			Code: "JKT-01", Name: "Nama Baru", Kind: "store", District: gedongtengen, Zone: "Asia/Jakarta",
			Postal: ptr("55271"), Phone: ptr("021 1"), Version: 2,
		}, after[0], "the code keeps its capitals; another district clears the village and takes the zone of the province")
		require.Equal(t, int32(2), after[1].Version)
		require.Equal(t, ptr(-7.8), after[1].Latitude)
		require.Equal(t, ptr(int32(250)), after[1].Radius, "an empty radius keeps the stored one")
		require.Equal(t, ptr("021 2"), after[1].Phone)
		require.Equal(t, int32(1), after[2].Version, "an equal row is unchanged")
		require.Equal(t, int32(1), after[3].Version)
	})
}

// BR26, AC26: an inactive Location stays as it is with "skip".
func TestAnImportWithSkipLeavesAnInactiveLocation(t *testing.T) {
	i := newImporter(t, companyMode)
	admin := companyMode.admin(t, i.kit, i.company)
	closed := admin.add(t, newBody("JKT-02"))
	answer[location.LocationDTO](t, admin.do(t, http.MethodPost, "/"+closed.ID.String()+"/deactivate",
		body{"version": closed.Version}), http.StatusOK)
	before := i.stored(t, i.company)

	got := i.imported(t, "skip", csvOf(companyHeader, lokasi("JKT-02"), lokasi("NEW")))

	require.Equal(t, []int32{1, 0, 0, 1}, counts(got.Companies[0]))
	require.Equal(t, before[0], i.stored(t, i.company)[0])
}

// requireFailed checks a run that ended as failed with this code, without a second attempt.
func (i importer) requireFailed(t *testing.T, id, code string, companyIndex int) location.LocationImportDTO {
	t.Helper()
	got := answer[location.LocationImportDTO](t, i.get(t, "/"+id), http.StatusOK)
	require.Equal(t, "failed", got.Companies[companyIndex].Status)
	require.Equal(t, ptr(code), got.Companies[companyIndex].Failure)
	return got
}

func (i importer) attempts(t *testing.T) []int {
	t.Helper()
	rows, err := i.kit.Owner.Query(t.Context(), `SELECT attempt FROM river_job WHERE kind = 'location.import' ORDER BY id`)
	require.NoError(t, err)
	out, err := pgx.CollectRows(rows, pgx.RowTo[int])
	require.NoError(t, err)
	return out
}

// BR31, AC32: a name taken after the preview stores nothing of the file, ends the run, and names the line. It is not
// tried again. In the Group mode the other Company gets its rows.
func TestARowThatBecameWrongStoresNothingOfTheCompany(t *testing.T) {
	inBothModes(t, func(t *testing.T, m mode) {
		var i importer
		var ptB uuid.UUID
		rows := []string{lokasi("A"), lokasi("B")}
		if m.name == groupMode.name {
			i, ptB = twoCompanies(t)
			rows = []string{"PTA;" + lokasi("A"), "PTA;" + lokasi("B"), "PTB;" + lokasi("C")}
		} else {
			i = newImporter(t, m)
		}
		found := i.preview(t, csvOf(headerOf(m), rows...))
		i.started(t, found.ID, "skip")
		companyMode.admin(t, i.kit, i.company).add(t, with(newBody("X"), body{"name": "Lokasi B"}))

		i.work(t)

		got := i.requireFailed(t, found.ID, "rows_changed", 0)
		require.Len(t, i.stored(t, i.company), 1, "only the Location of the form")
		require.Len(t, got.RejectedRows, 1)
		require.Equal(t, "Nama ini sudah dipakai Lokasi lain.", got.RejectedRows[0].Message)
		require.Equal(t, int32(1), got.Companies[0].Wrong)
		if m.name == groupMode.name {
			require.Equal(t, "done", got.Companies[1].Status)
			require.Len(t, i.stored(t, ptB), 1)
			require.Equal(t, []int{1, 1}, i.attempts(t))
		} else {
			require.Equal(t, []int{1}, i.attempts(t))
		}
		require.Equal(t, 1, i.count(t, `SELECT count(*) FROM import_runs WHERE octet_length(rows) > 0`))
		require.Equal(t, 1, i.count(t, `SELECT count(*) FROM audit_logs WHERE action = 'location_import.failed'
			AND details = '{"code": "rows_changed"}'`))
		rowsCSV := i.get(t, "/"+found.ID+"/rows")
		require.Equal(t, http.StatusOK, rowsCSV.Status)
		require.Contains(t, string(rowsCSV.Body), "Nama ini sudah dipakai")
	})
}

// A run with "skip" that fails keeps only the reasons that block "skip", because an update_only reason would tell the
// person to correct a row that was right. A run with "update" keeps all of them.
func TestTheReasonsOfAFailedRunFollowTheChoice(t *testing.T) {
	for existing, want := range map[string]struct {
		lines         []int32
		wrongOnUpdate int32
	}{
		"skip":   {[]int32{3}, 0},
		"update": {[]int32{2, 3}, 1},
	} {
		t.Run(existing, func(t *testing.T) {
			i := newImporter(t, companyMode)
			admin := companyMode.admin(t, i.kit, i.company)
			kept := admin.add(t, newBody("JKT-01"))
			found := i.preview(t, csvOf(companyHeader, lokasi("JKT-01"), lokasi("B")))
			i.started(t, found.ID, existing)
			// Now the first row matches an inactive Location, and the second takes a name.
			answer[location.LocationDTO](t, admin.do(t, http.MethodPost, "/"+kept.ID.String()+"/deactivate",
				body{"version": kept.Version}), http.StatusOK)
			admin.add(t, with(newBody("X"), body{"name": "Lokasi B"}))

			i.work(t)

			got := i.requireFailed(t, found.ID, "rows_changed", 0)
			require.Equal(t, []int32{1, want.wrongOnUpdate}, []int32{got.Companies[0].Wrong, got.Companies[0].WrongOnUpdate})
			var lines []int32
			for _, row := range got.RejectedRows {
				lines = append(lines, row.Line)
				require.Equal(t, existing == "update" && row.Line == 2, row.UpdateOnly)
			}
			require.Equal(t, want.lines, lines)
		})
	}
}

// AB10, N5: the starter needs an open Account and the key of the mode at the moment of the write. Without it, the run
// fails, nothing is written, and the job is not tried again.
func TestAStarterWithoutTheRightWritesNothing(t *testing.T) {
	for name, lose := range map[string]func(t *testing.T, i importer){
		"the key is gone": func(t *testing.T, i importer) {
			i.exec(t, `DELETE FROM company_role_keys WHERE key = 'location:import';
				DELETE FROM group_role_keys WHERE key = 'location_setup:import'`)
		},
		"the Account is closed and keeps its key": func(t *testing.T, i importer) {
			i.exec(t, `UPDATE accounts SET status = 'closed' WHERE id = '`+i.who.AccountID.String()+`'`)
		},
		"the Company is closed": func(t *testing.T, i importer) {
			i.exec(t, `UPDATE companies SET status = 'inactive' WHERE id = '`+i.company.String()+`'`)
		},
	} {
		t.Run(name, func(t *testing.T) {
			inBothModes(t, func(t *testing.T, m mode) {
				i := newImporter(t, m)
				found := i.oneRun(t)
				i.started(t, found.ID, "skip")
				lose(t, i)

				i.work(t)

				require.Empty(t, i.stored(t, i.company))
				require.Equal(t, []string{"location_import.uploaded", "location_import.started", "location_import.failed"},
					i.kit.AuditActions(t, i.runOf(t, i.company)))
				require.Equal(t, 1, i.count(t, `SELECT count(*) FROM import_runs WHERE status = 'failed'
					AND failure = 'right_lost' AND octet_length(rows) = 0`))
				require.Equal(t, []int{1}, i.attempts(t))
			})
		})
	}
}

func (i importer) exec(t *testing.T, sql string) {
	t.Helper()
	_, err := i.kit.Owner.Exec(t.Context(), sql)
	require.NoError(t, err)
}

// The starter counts, not the uploader: another holder of the key may start a run.
func TestTheRightOfTheStarterCountsNotTheOneOfTheUploader(t *testing.T) {
	uploader := newImporter(t, companyMode)
	starter := uploader
	starter.who = companyMode.signIn(t, uploader.kit, uploader.company, companyMode.imports)
	found := uploader.preview(t, csvOf(companyHeader, lokasi("A")))
	starter.started(t, found.ID, "skip")
	uploader.exec(t, `UPDATE accounts SET status = 'closed' WHERE id = '`+uploader.who.AccountID.String()+`'`)

	starter.work(t)

	require.Len(t, uploader.stored(t, uploader.company), 1)

	second := starter.preview(t, csvOf(companyHeader, lokasi("B")))
	starter.started(t, second.ID, "skip")
	starter.exec(t, `UPDATE accounts SET status = 'closed' WHERE id = '`+starter.who.AccountID.String()+`'`)
	starter.work(t)
	require.Len(t, uploader.stored(t, uploader.company), 1)
}

// The run names its starter. The audit is a record, so a change of it does not change what the job may do.
func TestTheJobReadsTheStarterFromTheRunNotFromTheAudit(t *testing.T) {
	uploader := newImporter(t, companyMode)
	starter := uploader
	starter.who = companyMode.signIn(t, uploader.kit, uploader.company, companyMode.imports)
	found := uploader.preview(t, csvOf(companyHeader, lokasi("A")))
	starter.started(t, found.ID, "skip")
	uploader.exec(t, `DELETE FROM audit_logs WHERE action = 'location_import.started'`)
	uploader.exec(t, `UPDATE accounts SET status = 'closed' WHERE id = '`+uploader.who.AccountID.String()+`'`)

	starter.work(t)

	require.Len(t, uploader.stored(t, uploader.company), 1)
}

// The system role holds every key without a Jabatan, also location_setup:import.
func TestAStarterWithTheSystemRoleWritesInTheGroupMode(t *testing.T) {
	i := newImporter(t, groupMode)
	giveCode(t, i.kit, i.company, "PTA", "PT A")
	i.who = i.kit.System(t)

	got := i.imported(t, "skip", csvOf(groupHeader, "PTA;"+lokasi("A")))

	require.Equal(t, "done", got.Companies[0].Status)
}

// J11: a run that the schedule ended writes nothing, and its late job does not try again.
func TestAJobOfAnEndedRunWritesNothing(t *testing.T) {
	i := newImporter(t, companyMode)
	found := i.oneRun(t)
	i.started(t, found.ID, "skip")
	i.exec(t, `UPDATE import_runs SET status = 'failed', failure = 'stopped', rows = '', finished_at = now()`)

	i.work(t)

	require.Empty(t, i.stored(t, i.company))
	require.Equal(t, 1, i.count(t, `SELECT count(*) FROM river_job WHERE state = 'cancelled' AND attempt = 1`))
	require.Zero(t, i.count(t, `SELECT count(*) FROM audit_logs WHERE action = 'location_import.failed'`))
}

// The errors that River stores and the log never hold a value of a cell (S03, S28).
func TestTheLastAttemptEndsTheRunAsStopped(t *testing.T) {
	i := newImporter(t, companyMode)
	found := i.preview(t, csvOf(companyHeader, lokasi("A")))
	i.started(t, found.ID, "skip")
	i.exec(t, `CREATE FUNCTION refuse_insert() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
			RAISE EXCEPTION 'nilai %', NEW.name; END $$;
		CREATE TRIGGER refuse_insert BEFORE INSERT ON locations FOR EACH ROW EXECUTE FUNCTION refuse_insert()`)
	svc, runID := i.writer(t), i.runOf(t, i.company)

	err := svc.RunImport(t.Context(), i.company, runID, 4)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "Lokasi A")
	require.Equal(t, 1, i.count(t, `SELECT count(*) FROM import_runs WHERE status = 'running'`))

	require.Error(t, svc.RunImport(t.Context(), i.company, runID, 0))
	require.Equal(t, 1, i.count(t, `SELECT count(*) FROM import_runs WHERE status = 'failed' AND failure = 'stopped'`))
	require.Empty(t, i.stored(t, i.company))
}

// holdCount takes the lock of the Location count of the Company, as an add does.
func (i importer) holdCount(t *testing.T) (release func()) {
	t.Helper()
	tx, err := i.kit.Owner.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(context.WithoutCancel(t.Context())) })
	_, err = tx.Exec(t.Context(),
		`SELECT pg_advisory_xact_lock(hashtextextended('location.count:' || $1::uuid::text, 0))`, i.company)
	require.NoError(t, err)
	return func() {
		t.Helper()
		require.NoError(t, tx.Commit(t.Context()))
	}
}
