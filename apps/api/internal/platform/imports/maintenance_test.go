package imports_test

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/imports"
	"hris/api/internal/platform/jobs"
)

func (f fixture) store() *imports.Store { return imports.New(f.kit.App) }

// J11: a run without a change for 15 minutes ends; younger ones and the other states stay.
func TestTheScheduleEndsADeadRun(t *testing.T) {
	f := newFixture(t)
	ptC := f.kit.NewCompany(t)
	pending := f.newRun(t, f.ptA)
	require.NoError(t, f.start(t, pending, imports.Skip))
	running := f.running(t, f.ptB)
	young := f.running(t, ptC)
	preview := f.newRun(t, f.ptA)
	f.age(t, pending.ID, "16 minutes")
	f.age(t, running.ID, "16 minutes")
	f.age(t, young.ID, "14 minutes")
	f.age(t, preview.ID, "1 hour")

	ended, err := f.store().EndStale(t.Context())

	require.NoError(t, err)
	assert.Equal(t, int64(2), ended)
	for _, ref := range []imports.Ref{pending, running} {
		assert.Equal(t, stored{Status: "failed", Existing: "skip", Failure: "stopped", Ignored: []string{}}, f.stored(t, ref.ID))
		entries := f.entries(t, ref.ID)
		assert.Equal(t, entry{Action: "contoh_import.failed", Company: &ref.CompanyID, Details: map[string]any{"code": "stopped"}},
			entries[len(entries)-1])
	}
	assert.Equal(t, "running", f.stored(t, young.ID).Status)
	assert.Equal(t, "previewed", f.stored(t, preview.ID).Status)

	// A late worker writes nothing, and the next import starts.
	require.ErrorIs(t, f.take(t, running), imports.ErrEnded)
	require.ErrorIs(t, f.finish(t, running), imports.ErrEnded)
	require.NoError(t, f.start(t, preview, imports.Skip))

	ended, err = f.store().EndStale(t.Context())
	require.NoError(t, err)
	assert.Zero(t, ended, "a repeat does nothing (J03)")
}

// The schedule meets a worker that holds the run: it waits, and the run ends once.
func TestTheScheduleWaitsForTheWorkerThatHoldsTheRun(t *testing.T) {
	f := newFixture(t)
	ref := f.running(t, f.ptA)
	f.age(t, ref.ID, "16 minutes")
	locked := make(chan struct{})
	release, free := gate()
	defer free()
	worker, schedule := make(chan error, 1), make(chan error, 1)

	go func() {
		worker <- f.inCompany(t, f.ptA, func(ctx context.Context, tx pgx.Tx) error {
			if _, _, err := imports.Lock(ctx, tx, f.ptA, ref.ID); err != nil {
				return err
			}
			close(locked)
			<-release
			return imports.Finish(ctx, tx, f.ptA, ref.ID, map[string]int{"added": 2})
		})
	}()
	<-locked
	var ended int64
	go func() {
		var err error
		ended, err = f.store().EndStale(t.Context())
		schedule <- err
	}()
	f.kit.WaitForLockWaiters(t, 1)
	free()

	require.NoError(t, <-worker)
	require.NoError(t, <-schedule)
	assert.Zero(t, ended)
	assert.Equal(t, "done", f.stored(t, ref.ID).Status)
}

// AC28, BR28: a preview goes after 1 day, and the rows of rows_changed after 7 days.
func TestTheCleanUpFollowsTheAges(t *testing.T) {
	f := newFixture(t)
	young, old := f.newRun(t, f.ptA), f.newRun(t, f.ptA)
	f.age(t, young.ID, "23 hours")
	f.age(t, old.ID, "25 hours")
	changed := func(by string) imports.Ref {
		ref := f.newRun(t, f.ptB, func(n *imports.NewRun) { n.IgnoredColumns = []string{"PIC"} })
		require.NoError(t, f.start(t, ref, imports.Skip))
		require.NoError(t, f.take(t, ref))
		require.NoError(t, f.inCompany(t, f.ptB, func(ctx context.Context, tx pgx.Tx) error {
			return imports.FailRowsChanged(ctx, tx, f.ptB, ref.ID, []byte("alasan"), 1, 0)
		}))
		f.age(t, ref.ID, by)
		return ref
	}
	recent, week := changed("6 days 23 hours"), changed("7 days 1 hour")
	done := f.running(t, f.ptA)
	require.NoError(t, f.finish(t, done))
	f.age(t, done.ID, "8 days")

	result, err := f.store().Cleanup(t.Context())

	require.NoError(t, err)
	assert.Equal(t, imports.CleanupResult{Previews: 1, Rows: 1}, result)
	assert.Equal(t, 0, f.kit.Count(t, `SELECT count(*) FROM import_runs WHERE id = $1`, old.ID))
	assert.Equal(t, "isi", f.stored(t, young.ID).Rows)
	assert.Equal(t, "alasan", f.stored(t, recent.ID).Rows)
	assert.Equal(t, []string{"PIC"}, f.stored(t, recent.ID).Ignored)
	assert.Equal(t, stored{Status: "failed", Existing: "skip", Failure: "rows_changed", Ignored: []string{}}, f.stored(t, week.ID))
	assert.Equal(t, "done", f.stored(t, done.ID).Status)

	result, err = f.store().Cleanup(t.Context())
	require.NoError(t, err)
	assert.Zero(t, result, "a repeat does nothing (J03)")
}

// BR28: a batch goes with its last run; one with a finished run stays without rows.
func TestTheCleanUpOfTheBatches(t *testing.T) {
	f := newFixture(t)
	abandoned, _ := f.newBatch(t, 0, 0, f.ptA, f.ptB)
	empty := f.unreadyBatch(t)
	unready := f.unreadyBatch(t, f.ptA)
	f.newRun(t, f.ptA, func(n *imports.NewRun) { n.BatchID = &unready })
	young, _ := f.newBatch(t, 0, 0, f.ptA)
	half, halfRuns := f.newBatch(t, 0, 0, f.ptA, f.ptB)
	require.NoError(t, f.start(t, halfRuns[0], imports.Skip))
	require.NoError(t, f.take(t, halfRuns[0]))
	require.NoError(t, f.finish(t, halfRuns[0]))
	changed, changedRuns := f.newBatch(t, 0, 0, f.ptB)
	require.NoError(t, f.start(t, changedRuns[0], imports.Skip))
	require.NoError(t, f.take(t, changedRuns[0]))
	require.NoError(t, f.inCompany(t, f.ptB, func(ctx context.Context, tx pgx.Tx) error {
		return imports.FailRowsChanged(ctx, tx, f.ptB, changedRuns[0].ID, []byte("alasan"), 1, 0)
	}))
	for _, id := range []uuid.UUID{abandoned, empty, unready, half, changed} {
		f.ageBatch(t, id, "25 hours")
		_, err := f.kit.Owner.Exec(t.Context(), `UPDATE import_runs SET created_at = now() - interval '25 hours'
			WHERE batch_id = $1 AND status = 'previewed'`, id)
		require.NoError(t, err)
	}
	f.ageBatch(t, young, "23 hours")

	result, err := f.store().Cleanup(t.Context())

	require.NoError(t, err)
	assert.Equal(t, imports.CleanupResult{Previews: 4, Batches: 3}, result)
	var kept []uuid.UUID
	var ignored []string
	require.NoError(t, f.kit.Owner.QueryRow(t.Context(), `SELECT array_agg(id ORDER BY id) FROM import_batches`).Scan(&kept))
	assert.Equal(t, []uuid.UUID{young, half, changed}, kept)
	require.NoError(t, f.kit.Owner.QueryRow(t.Context(), `SELECT ignored_columns FROM import_batches WHERE id = $1`, half).Scan(&ignored))
	assert.Empty(t, ignored, "no run of it keeps rows")
	require.NoError(t, f.kit.Owner.QueryRow(t.Context(), `SELECT ignored_columns FROM import_batches WHERE id = $1`, changed).Scan(&ignored))
	assert.Equal(t, []string{"Catatan"}, ignored, "a run of it keeps its rows")
}

// A start and the clean-up meet on one preview: one of them wins.
func TestAStartAgainstTheCleanUp(t *testing.T) {
	for name, startFirst := range map[string]bool{"the start first": true, "the clean-up first": false} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			ref := f.newRun(t, f.ptA)
			f.age(t, ref.ID, "25 hours")
			holder, err := f.kit.Owner.Begin(t.Context())
			require.NoError(t, err)
			defer func() { _ = holder.Rollback(context.WithoutCancel(t.Context())) }() // no effect after the commit
			_, err = holder.Exec(t.Context(), `SELECT id FROM import_runs WHERE id = $1 FOR UPDATE`, ref.ID)
			require.NoError(t, err)
			started, cleaned := make(chan error, 1), make(chan error, 1)
			start := func() { started <- f.start(t, ref, imports.Skip) }
			cleanUp := func() {
				_, err := f.store().Cleanup(t.Context())
				cleaned <- err
			}
			calls := []func(){start, cleanUp}
			if !startFirst {
				calls = []func(){cleanUp, start}
			}
			for i, call := range calls {
				go call()
				f.kit.WaitForLockWaiters(t, i+1)
			}
			require.NoError(t, holder.Commit(t.Context()))

			startErr := <-started
			require.NoError(t, <-cleaned)
			left := f.kit.Count(t, `SELECT count(*) FROM import_runs WHERE id = $1 AND status = 'pending'`, ref.ID)
			if startErr == nil {
				assert.Equal(t, 1, left, "the started run stays")
			} else {
				require.ErrorIs(t, startErr, imports.ErrNotFound)
				assert.Zero(t, f.kit.Count(t, `SELECT count(*) FROM import_runs`))
			}
			assert.Equal(t, startFirst, startErr == nil, "the first in the queue of the row wins")
		})
	}
}

// The path of cmd/worker: both jobs run, and the log holds counts only (S03).
func TestTheWorkerRunsBothJobs(t *testing.T) {
	f := newFixture(t)
	dead := f.running(t, f.ptA)
	f.age(t, dead.ID, "16 minutes")
	old := f.newRun(t, f.ptB)
	f.age(t, old.ID, "25 hours")
	inserter, err := jobs.NewInserter(f.kit.App)
	require.NoError(t, err)
	_, err = inserter.Insert(t.Context(), imports.CleanupArgs{}, nil)
	require.NoError(t, err)
	_, err = inserter.Insert(t.Context(), imports.EndStaleArgs{}, nil)
	require.NoError(t, err)
	var log bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&log, nil))
	before := slog.Default()
	slog.SetDefault(logger)
	t.Cleanup(func() { slog.SetDefault(before) })
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	done := make(chan error, 1)
	registrations := []jobs.Registration{func(workers *river.Workers) { imports.AddWorkers(workers, f.store()) }}

	go func() { done <- jobs.Work(ctx, f.kit.App, registrations, nil, logger) }()
	require.Eventually(t, func() bool {
		var completed int
		err := f.kit.Owner.QueryRow(t.Context(),
			`SELECT count(*) FROM river_job WHERE state = 'completed' AND kind LIKE 'imports.%'`).Scan(&completed)
		return err == nil && completed == 2
	}, 20*time.Second, 50*time.Millisecond)
	stop()
	require.NoError(t, <-done)

	require.Contains(t, log.String(), `"msg":"imports cleanup","previews":1,"rows":0,"batches":0`)
	require.Contains(t, log.String(), `"msg":"imports end stale","runs":1`)
	require.NotContains(t, log.String(), f.ptA.String())
}
