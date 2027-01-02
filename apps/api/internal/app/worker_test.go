package app_test

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"hris/api/internal/app"
	"hris/api/internal/modules/auth"
	"hris/api/internal/platform/filestore"
	"hris/api/internal/platform/imports"
	"hris/api/internal/platform/jobs"
	"hris/api/internal/platform/testkit"
)

// The path of cmd/worker: the registrations of the app run auth.cleanup, and the log line holds counts only (S03).
func TestTheWorkerRunsTheCleanupOfTheSignIn(t *testing.T) {
	kit := testkit.NewDB(t)
	_, err := kit.Owner.Exec(t.Context(), `WITH a AS (
			INSERT INTO accounts (id, username, display_name) VALUES (gen_random_uuid(), 'sri', 'Sari') RETURNING id)
		INSERT INTO trusted_devices (id, account_id, token_hash, label, expires_at, created_at)
		SELECT gen_random_uuid(), a.id, sha256('token'), 'Laptop Sari', now() - interval '31 days',
			now() - interval '61 days' FROM a`)
	require.NoError(t, err)

	wired, err := app.New(app.Deps{Pool: kit.App})
	require.NoError(t, err)
	registrations, schedules := wired.Jobs()
	require.Len(t, schedules, 4)

	var log bytes.Buffer // the handler of slog serializes its writes, and the test reads after the worker ended
	before := slog.Default()
	logger := slog.New(slog.NewJSONHandler(&log, nil))
	slog.SetDefault(logger)
	t.Cleanup(func() { slog.SetDefault(before) })

	inserter, err := jobs.NewInserter(kit.App)
	require.NoError(t, err)
	_, err = inserter.Insert(t.Context(), auth.CleanupArgs{}, nil)
	require.NoError(t, err)

	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	ended := make(chan error, 1)
	go func() { ended <- jobs.Work(ctx, kit.App, registrations, schedules, logger) }()
	require.Eventually(t, func() bool {
		var state string
		err := kit.Owner.QueryRow(t.Context(), `SELECT state FROM river_job WHERE kind = 'auth.cleanup'`).Scan(&state)
		return err == nil && state == "completed"
	}, 20*time.Second, 50*time.Millisecond)
	stop()
	require.NoError(t, <-ended)

	var left int
	require.NoError(t, kit.Owner.QueryRow(t.Context(), `SELECT count(*) FROM trusted_devices`).Scan(&left))
	require.Zero(t, left)
	require.Contains(t, log.String(), `"msg":"auth cleanup","handoff_keys":0,"sessions":0,"access_links":0,`+
		`"trusted_devices":1,"sign_in_challenges":0`)
	require.NotContains(t, log.String(), "sri")
	require.NotContains(t, log.String(), "Laptop")
}

// The app registers the jobs of the file storage, and its operations get the storage of the deployment.
func TestTheWorkerRunsTheJobsOfTheFileStorage(t *testing.T) {
	kit := testkit.NewDB(t)
	storage := filestore.NewFake()
	company := uuid.New()
	replaced := company.String() + "/replaced"
	require.NoError(t, storage.Put(t.Context(), replaced, "image/png", []byte("1")))
	wired, err := app.New(app.Deps{Pool: kit.App, FileStorage: storage})
	require.NoError(t, err)
	registrations, schedules := wired.Jobs()

	inserter, err := jobs.NewInserter(kit.App)
	require.NoError(t, err)
	_, err = inserter.Insert(t.Context(), filestore.DeleteObjectsArgs{CompanyID: company, Keys: []string{replaced}}, nil)
	require.NoError(t, err)
	_, err = inserter.Insert(t.Context(), filestore.CleanupArgs{}, nil)
	require.NoError(t, err)

	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	ended := make(chan error, 1)
	go func() { ended <- jobs.Work(ctx, kit.App, registrations, schedules, slog.New(slog.DiscardHandler)) }()
	require.Eventually(t, func() bool {
		var completed int
		err := kit.Owner.QueryRow(t.Context(),
			`SELECT count(*) FROM river_job WHERE state = 'completed' AND kind LIKE 'filestore.%'`).Scan(&completed)
		return err == nil && completed == 2
	}, 20*time.Second, 50*time.Millisecond)
	stop()
	require.NoError(t, <-ended)
	require.Empty(t, storage.Keys())
}

// The app registers the jobs of the imports: a run without progress ends, and a preview of a day goes away (J11, BR28).
func TestTheWorkerRunsTheSchedulesOfTheImports(t *testing.T) {
	kit := testkit.NewDB(t)
	company, account := kit.NewCompany(t), kit.NewAccount(t)
	stale, old := uuid.New(), uuid.New()
	_, err := kit.Owner.Exec(t.Context(), `
		INSERT INTO import_runs (id, company_id, module, status, created_by, started_by, updated_at)
		VALUES ($1, $2, 'location', 'running', $3, $3, now() - interval '16 minutes')`, stale, company, account)
	require.NoError(t, err)
	_, err = kit.Owner.Exec(t.Context(), `
		INSERT INTO import_runs (id, company_id, module, created_by, created_at)
		VALUES ($1, $2, 'location', $3, now() - interval '25 hours')`, old, company, account)
	require.NoError(t, err)
	wired, err := app.New(app.Deps{Pool: kit.App})
	require.NoError(t, err)
	registrations, schedules := wired.Jobs()

	inserter, err := jobs.NewInserter(kit.App)
	require.NoError(t, err)
	_, err = inserter.Insert(t.Context(), imports.EndStaleArgs{}, nil)
	require.NoError(t, err)
	_, err = inserter.Insert(t.Context(), imports.CleanupArgs{}, nil)
	require.NoError(t, err)

	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	ended := make(chan error, 1)
	go func() { ended <- jobs.Work(ctx, kit.App, registrations, schedules, slog.New(slog.DiscardHandler)) }()
	require.Eventually(t, func() bool {
		var completed int
		err := kit.Owner.QueryRow(t.Context(),
			`SELECT count(*) FROM river_job WHERE state = 'completed' AND kind LIKE 'imports.%'`).Scan(&completed)
		return err == nil && completed == 2
	}, 20*time.Second, 50*time.Millisecond)
	stop()
	require.NoError(t, <-ended)

	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM import_runs WHERE id = $1 AND status = 'failed' AND failure = 'stopped'`, stale))
	require.Zero(t, kit.Count(t, `SELECT count(*) FROM import_runs WHERE id = $1`, old))
}
