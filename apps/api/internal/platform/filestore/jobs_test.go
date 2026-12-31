package filestore_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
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
	require.NoError(t, f.fake.Put(t.Context(), f.company.String()+"/replaced", "image/png", []byte("1")))
	ended := f.start(t)
	require.NoError(t, f.fake.Put(t.Context(), ended.TemporaryKey, "image/png", []byte("1")))
	f.age(t, ended.ID, false)
	require.NoError(t, f.inCompany(t, f.company, func(ctx context.Context, tx pgx.Tx) error {
		return f.files.DeleteLater(ctx, tx, f.company, f.company.String()+"/replaced")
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

// hooked is a storage whose Delete the test controls.
type hooked struct {
	filestore.Storage

	remove func(ctx context.Context, key string) error
}

func (h hooked) Delete(ctx context.Context, key string) error { return h.remove(ctx, key) }

func (f fixture) cleaner(remove func(ctx context.Context, key string) error) *filestore.Files {
	return filestore.New(filestore.Deps{Pool: f.kit.App, Storage: hooked{Storage: f.fake, remove: remove}})
}

// companies returns three fixtures of one database, in the order of the clean-up.
func companies(t *testing.T, f fixture) []fixture {
	t.Helper()
	all := []fixture{f, f, f}
	all[1].company, all[2].company = f.kit.NewCompany(t), f.kit.NewCompany(t)
	slices.SortFunc(all, func(a, b fixture) int { return bytes.Compare(a.company[:], b.company[:]) })
	return all
}

func (f fixture) ended(t *testing.T, rows int) {
	t.Helper()
	for range rows {
		f.age(t, f.start(t).ID, false)
	}
}

func (f fixture) rows(t *testing.T) int {
	t.Helper()
	return f.kit.Count(t, `SELECT count(*) FROM file_uploads WHERE company_id = $1`, f.company)
}

// An object that always fails must not keep the rows of the later Companies (S22, J05).
func TestCleanupGoesOnWithTheNextCompanyAndJoinsTheErrors(t *testing.T) {
	all := companies(t, newFixture(t))
	for _, company := range all {
		company.ended(t, 1)
	}
	first, second := errors.New("first fails"), errors.New("second fails")
	files := all[0].cleaner(func(_ context.Context, key string) error {
		switch {
		case strings.HasPrefix(key, all[0].company.String()):
			return first
		case strings.HasPrefix(key, all[1].company.String()):
			return second
		}
		return nil
	})

	result, err := files.Cleanup(t.Context())

	require.ErrorIs(t, err, first)
	require.ErrorIs(t, err, second)
	require.Equal(t, filestore.CleanupResult{Uploads: 1}, result)
	require.Equal(t, []int{1, 1, 0}, []int{all[0].rows(t), all[1].rows(t), all[2].rows(t)})
}

// The rows go in steps of 10, so a slow or failing storage loses the work of one step only (J12).
func TestCleanupDeletesTheRowsInStepsOfTen(t *testing.T) {
	f := newFixture(t)
	f.ended(t, 25)
	failed := errors.New("the storage fails")
	calls := 0
	files := f.cleaner(func(context.Context, string) error {
		calls++
		if calls > 28 { // each row has two objects, so row 15 fails
			return failed
		}
		return nil
	})

	result, err := files.Cleanup(t.Context())

	require.ErrorIs(t, err, failed)
	require.Equal(t, filestore.CleanupResult{Uploads: 10}, result)
	require.Equal(t, 15, f.rows(t))
}

func TestCleanupStopsWhenItsContextEnds(t *testing.T) {
	all := companies(t, newFixture(t))
	for _, company := range all {
		company.ended(t, 1)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var keys []string
	files := all[0].cleaner(func(ctx context.Context, key string) error {
		keys = append(keys, key)
		cancel()
		return ctx.Err()
	})

	result, err := files.Cleanup(ctx)

	require.ErrorIs(t, err, context.Canceled)
	require.Zero(t, result)
	require.Len(t, keys, 1, "no call after the end")
	require.NotContains(t, err.Error(), all[1].company.String(), "no later Company is tried")
}
