package filestore_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/filestore"
	"hris/api/internal/platform/jobs"
)

func (f fixture) queued(t *testing.T) int {
	t.Helper()
	return f.kit.Count(t, `SELECT count(*) FROM river_job WHERE kind = 'filestore.delete_objects'`)
}

func TestDeleteLaterInsertsTheJobInTheTransactionOfTheChange(t *testing.T) {
	f := newFixture(t)
	rolledBack := errors.New("rolled back")

	err := f.inCompany(t, f.company, func(ctx context.Context, tx pgx.Tx) error {
		require.NoError(t, f.files.DeleteLater(ctx, tx, f.company, "a/1"))
		return rolledBack
	})
	require.ErrorIs(t, err, rolledBack)
	require.Zero(t, f.queued(t), "J02")

	require.NoError(t, f.inCompany(t, f.company, func(ctx context.Context, tx pgx.Tx) error {
		return f.files.DeleteLater(ctx, tx, f.company, "", "a/1", "a/2")
	}))
	require.Equal(t, 1, f.queued(t))
	require.Equal(t, 1, f.kit.Count(t, `SELECT count(*) FROM river_job WHERE args = jsonb_build_object(
		'company_id', $1::text, 'keys', jsonb_build_array('a/1', 'a/2'))`, f.company.String()), "no empty key")

	require.NoError(t, f.inCompany(t, f.company, func(ctx context.Context, tx pgx.Tx) error {
		return f.files.DeleteLater(ctx, tx, f.company, "")
	}))
	require.Equal(t, 1, f.queued(t), "no key, no job")
}

// The path of cmd/worker: the registered workers run both jobs, and the log holds counts only (S03).
func TestTheWorkerDeletesTheObjectsAndCleansUp(t *testing.T) {
	f := newFixture(t)
	require.NoError(t, f.fake.Put(t.Context(), "a/replaced", "image/png", []byte("1")))
	ended := f.start(t)
	require.NoError(t, f.fake.Put(t.Context(), ended.TemporaryKey, "image/png", []byte("1")))
	f.age(t, ended.ID, false)
	require.NoError(t, f.inCompany(t, f.company, func(ctx context.Context, tx pgx.Tx) error {
		return f.files.DeleteLater(ctx, tx, f.company, "a/replaced")
	}))
	inserter, err := jobs.NewInserter(f.kit.App)
	require.NoError(t, err)
	_, err = inserter.Insert(t.Context(), filestore.CleanupArgs{}, nil)
	require.NoError(t, err)

	var log bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&log, nil))
	before := slog.Default()
	slog.SetDefault(logger)
	t.Cleanup(func() { slog.SetDefault(before) })
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	done := make(chan error, 1)
	registrations := []jobs.Registration{func(workers *river.Workers) { filestore.AddWorkers(workers, f.files) }}
	go func() { done <- jobs.Work(ctx, f.kit.App, registrations, nil, logger) }()
	require.Eventually(t, func() bool {
		var completed int
		err := f.kit.Owner.QueryRow(t.Context(),
			`SELECT count(*) FROM river_job WHERE state = 'completed' AND kind LIKE 'filestore.%'`).Scan(&completed)
		return err == nil && completed == 2
	}, 20*time.Second, 50*time.Millisecond)
	stop()
	require.NoError(t, <-done)

	require.Empty(t, f.fake.Keys())
	require.Contains(t, log.String(), `"msg":"filestore cleanup","uploads":1`)
	require.NotContains(t, log.String(), f.company.String()+"/")
}

// age moves a row one day and one hour into the past.
func (f fixture) age(t *testing.T, id uuid.UUID, completed bool) {
	t.Helper()
	_, err := f.kit.Owner.Exec(t.Context(), `UPDATE file_uploads SET created_at = now() - interval '26 hours',
		expires_at = now() - interval '25 hours', completed_at = CASE WHEN $2 THEN now() - interval '25 hours' END
		WHERE id = $1`, id, completed)
	require.NoError(t, err)
}

func (f fixture) putBoth(t *testing.T, upload filestore.Upload) {
	t.Helper()
	require.NoError(t, f.fake.Put(t.Context(), upload.TemporaryKey, "image/png", []byte("1")))
	require.NoError(t, f.fake.Put(t.Context(), upload.FinalKey, "image/jpeg", []byte("1")))
}

// The completion sets completed_at in the transaction that shows the final object. So only that row keeps it.
func TestCleanupKeepsTheFinalObjectOfACompletedUploadAndEveryFreshRow(t *testing.T) {
	f := newFixture(t)
	completed, abandoned, fresh := f.start(t), f.start(t), f.start(t)
	other := f
	other.company = f.kit.NewCompany(t)
	_, err := f.kit.Owner.Exec(t.Context(), `UPDATE companies SET status = 'inactive' WHERE id = $1`, other.company)
	require.NoError(t, err)
	inactive := other.start(t)
	for _, upload := range []filestore.Upload{completed, abandoned, fresh, inactive} {
		f.putBoth(t, upload)
	}
	f.age(t, completed.ID, true)
	f.age(t, abandoned.ID, false)
	f.age(t, inactive.ID, false)

	result, err := f.files.Cleanup(t.Context())
	require.NoError(t, err)

	require.Equal(t, filestore.CleanupResult{Uploads: 3}, result)
	require.ElementsMatch(t, []string{completed.FinalKey, fresh.TemporaryKey, fresh.FinalKey}, f.fake.Keys())
	require.Equal(t, 1, f.kit.Count(t, `SELECT count(*) FROM file_uploads`))

	result, err = f.files.Cleanup(t.Context())
	require.NoError(t, err)
	require.Zero(t, result, "a repeat does nothing (J03)")
}

func TestCleanupTakesMoreThanOneBatch(t *testing.T) {
	f := newFixture(t)
	_, err := f.kit.Owner.Exec(t.Context(), `INSERT INTO file_uploads
		(id, company_id, account_id, purpose, temporary_key, final_key, content_type, size_bytes, expires_at, created_at)
		SELECT gen_random_uuid(), $1, $2, 'company_logo', 't' || n, 'f' || n, 'image/png', 1,
			now() - interval '25 hours', now() - interval '26 hours' FROM generate_series(1, 250) n`, f.company, f.account)
	require.NoError(t, err)

	result, err := f.files.Cleanup(t.Context())

	require.NoError(t, err)
	require.Equal(t, filestore.CleanupResult{Uploads: 250}, result)
}

func TestCleanupKeepsTheRowWhenTheStorageFails(t *testing.T) {
	f := newFixture(t)
	upload := f.start(t)
	f.age(t, upload.ID, false)
	off := filestore.New(filestore.Deps{Pool: f.kit.App})

	_, err := off.Cleanup(t.Context())

	require.ErrorIs(t, err, filestore.ErrUnavailable)
	require.Equal(t, 1, f.kit.Count(t, `SELECT count(*) FROM file_uploads`), "the next run tries again")
}
