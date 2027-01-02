package imports_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/imports"
)

func TestAWorkerTakesAPendingRunAndEndsItWithCounts(t *testing.T) {
	f := newFixture(t)
	ref := f.newRun(t, f.ptA, func(n *imports.NewRun) { n.IgnoredColumns = []string{"PIC"} })
	require.ErrorIs(t, f.take(t, ref), imports.ErrEnded, "a preview is not taken")
	require.NoError(t, f.start(t, ref, imports.Update))
	_, err := f.kit.Owner.Exec(t.Context(), `UPDATE import_runs SET updated_at = now() - interval '10 minutes' WHERE id = $1`, ref.ID)
	require.NoError(t, err)

	require.NoError(t, f.take(t, ref))
	require.NoError(t, f.take(t, ref), "the next attempt of the job takes it again")
	assert.Equal(t, 1, f.kit.Count(t, `SELECT count(*) FROM import_runs WHERE status = 'running'
		AND updated_at > now() - interval '1 minute'`), "the take is progress")

	var locked imports.Run
	var rows []byte
	require.NoError(t, f.inCompany(t, f.ptA, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		locked, rows, err = imports.Lock(ctx, tx, f.ptA, ref.ID)
		if err != nil {
			return err
		}
		return imports.Finish(ctx, tx, f.ptA, ref.ID, map[string]int{"added": 2, "skipped": 1})
	}))

	assert.Equal(t, imports.Update, locked.Existing)
	assert.Equal(t, "isi", string(rows))
	assert.Equal(t, stored{Status: "done", Existing: "update", Ignored: []string{}}, f.stored(t, ref.ID))
	run, err := f.find(t, ref)
	require.NoError(t, err)
	assert.Equal(t, map[string]int{"new": 2, "added": 2, "skipped": 1}, run.Counts)
	assert.NotNil(t, run.FinishedAt)
	entries := f.entries(t, ref.ID)
	require.Len(t, entries, 3)
	assert.Equal(t, entry{
		Action: "contoh_import.finished", Company: &f.ptA,
		Details: map[string]any{"new": 2.0, "added": 2.0, "skipped": 1.0},
	}, entries[2], "the system ends it")
	require.ErrorIs(t, f.finish(t, ref), imports.ErrEnded)
	require.ErrorIs(t, f.take(t, ref), imports.ErrEnded)
}

// AB9: River runs the job twice at once; the second transaction waits for the first and writes nothing.
func TestTheJobTwiceAtOnceWritesOnce(t *testing.T) {
	f := newFixture(t)
	ref := f.running(t, f.ptA)
	first, second := make(chan error, 1), make(chan error, 1)
	locked := make(chan struct{})
	release, free := gate()
	defer free()

	go func() {
		first <- f.inCompany(t, f.ptA, func(ctx context.Context, tx pgx.Tx) error {
			if _, _, err := imports.Lock(ctx, tx, f.ptA, ref.ID); err != nil {
				return err
			}
			close(locked)
			<-release
			return imports.Finish(ctx, tx, f.ptA, ref.ID, map[string]int{"added": 2})
		})
	}()
	<-locked
	go func() { second <- f.finish(t, ref) }()
	f.kit.WaitForLockWaiters(t, 1)
	free()

	require.NoError(t, <-first)
	require.ErrorIs(t, <-second, imports.ErrEnded)
	assert.Len(t, f.entries(t, ref.ID), 3)
}

func TestAFailedRunKeepsItsRowsOnlyWhenTheyChanged(t *testing.T) {
	f := newFixture(t)
	lost := f.running(t, f.ptA)
	fail := func(ref imports.Ref, code string) error {
		return f.inCompany(t, ref.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
			return imports.Fail(ctx, tx, ref.CompanyID, ref.ID, code)
		})
	}

	require.NoError(t, fail(lost, "no_right"))
	require.ErrorIs(t, fail(lost, "no_right"), imports.ErrEnded)
	assert.Equal(t, stored{Status: "failed", Existing: "skip", Failure: "no_right", Ignored: []string{}}, f.stored(t, lost.ID))
	assert.Equal(t, entry{Action: "contoh_import.failed", Company: &f.ptA, Details: map[string]any{"code": "no_right"}},
		f.entries(t, lost.ID)[2])

	changed := f.newRun(t, f.ptA, func(n *imports.NewRun) { n.IgnoredColumns = []string{"PIC"} })
	require.NoError(t, f.start(t, changed, imports.Skip))
	require.NoError(t, f.take(t, changed))
	require.Error(t, fail(changed, imports.FailureRowsChanged), "rows_changed needs the new rows")
	require.NoError(t, f.inCompany(t, f.ptA, func(ctx context.Context, tx pgx.Tx) error {
		return imports.FailRowsChanged(ctx, tx, f.ptA, changed.ID, []byte("alasan"), 1, 2)
	}))

	assert.Equal(t, stored{Status: "failed", Existing: "skip", Failure: "rows_changed", Rows: "alasan", Ignored: []string{"PIC"}},
		f.stored(t, changed.ID))
	run, err := f.find(t, changed)
	require.NoError(t, err)
	assert.Equal(t, [2]int{1, 2}, [2]int{run.Wrong, run.WrongOnUpdate})
	assert.Equal(t, map[string]any{"code": "rows_changed"}, f.entries(t, changed.ID)[2].Details)
}
