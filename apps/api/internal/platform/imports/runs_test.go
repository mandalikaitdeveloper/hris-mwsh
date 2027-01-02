package imports_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/imports"
)

type entry struct {
	Action           string
	Company, Account *uuid.UUID
	Details          map[string]any
}

func (f fixture) entries(t *testing.T, entity uuid.UUID) []entry {
	t.Helper()
	rows, err := f.kit.Owner.Query(t.Context(), `
		SELECT action, company_id, account_id, details FROM audit_logs WHERE entity_id = $1 ORDER BY created_at, id`, entity)
	require.NoError(t, err)
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[entry])
	require.NoError(t, err)
	return found
}

func TestACreatedRunIsAPreviewWithOneAuditEntry(t *testing.T) {
	f := newFixture(t)
	ref := f.newRun(t, f.ptA, func(n *imports.NewRun) {
		n.Wrong, n.WrongOnUpdate, n.Counts = 2, 1, map[string]int{"new": 8, "existing": 3}
		n.IgnoredColumns = []string{"Catatan", strings.Repeat("é", 61)}
		for range 25 {
			n.IgnoredColumns = append(n.IgnoredColumns, "PIC")
		}
	})

	run, err := f.find(t, ref)

	require.NoError(t, err)
	assert.Equal(t, imports.Previewed, run.Status)
	assert.Equal(t, imports.Skip, run.Existing)
	assert.Equal(t, [2]int{2, 1}, [2]int{run.Wrong, run.WrongOnUpdate})
	assert.Equal(t, map[string]int{"new": 8, "existing": 3}, run.Counts)
	assert.Equal(t, f.who.AccountID, run.CreatedBy)
	assert.Nil(t, run.BatchID)
	assert.Nil(t, run.FinishedAt)
	require.Len(t, run.IgnoredColumns, 20, "the first 20 are kept")
	assert.Equal(t, "Catatan", run.IgnoredColumns[0])
	assert.Equal(t, strings.Repeat("é", 60), run.IgnoredColumns[1], "cut at 60 characters, not bytes")
	assert.Equal(t, []entry{{
		Action: "contoh_import.uploaded", Company: &f.ptA, Account: &f.who.AccountID,
		Details: map[string]any{"new": 8.0, "existing": 3.0, "wrong": 2.0, "wrong_on_update": 1.0},
	}}, f.entries(t, ref.ID))
}

func TestARunIsReachedOnlyThroughItsCompanyModuleAndMode(t *testing.T) {
	f := newFixture(t)
	single := f.newRun(t, f.ptA)
	batch, refs := f.newBatch(t, 0, 0, f.ptA)
	of := func(change func(*imports.Ref), base imports.Ref) imports.Ref {
		change(&base)
		return base
	}

	for name, ref := range map[string]imports.Ref{
		"another Company":             of(func(r *imports.Ref) { r.CompanyID = f.ptB }, single),
		"another module":              of(func(r *imports.Ref) { r.Module = "lain" }, single),
		"a batch run in company mode": of(func(r *imports.Ref) { r.BatchID = uuid.Nil() }, refs[0]),
		"a company run in group mode": of(func(r *imports.Ref) { r.BatchID = batch }, single),
		"an unknown id":               of(func(r *imports.Ref) { r.ID = uuid.NewV7() }, single),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := f.find(t, ref)
			require.ErrorIs(t, err, imports.ErrNotFound)
			require.ErrorIs(t, f.start(t, ref, imports.Skip), imports.ErrNotFound)
			err = f.inCompany(t, ref.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
				_, err := imports.Rows(ctx, tx, ref)
				return err
			})
			require.ErrorIs(t, err, imports.ErrNotFound)
		})
	}
	assert.Equal(t, "previewed", f.stored(t, single.ID).Status)
	assert.Equal(t, "previewed", f.stored(t, refs[0].ID).Status)
	require.ErrorIs(t, f.take(t, of(func(r *imports.Ref) { r.CompanyID = f.ptB }, single)), imports.ErrEnded)
}

func TestTheRowsOfARunAreReadWhileItKeepsThem(t *testing.T) {
	f := newFixture(t)
	ref := f.newRun(t, f.ptA)
	rows := func() (found []byte, err error) {
		err = f.inCompany(t, f.ptA, func(ctx context.Context, tx pgx.Tx) error {
			found, err = imports.Rows(ctx, tx, ref)
			return err
		})
		return found, err
	}

	found, err := rows()
	require.NoError(t, err)
	require.Equal(t, "isi", string(found))

	require.NoError(t, f.start(t, ref, imports.Skip))
	require.NoError(t, f.take(t, ref))
	require.NoError(t, f.finish(t, ref))
	_, err = rows()
	require.ErrorIs(t, err, imports.ErrRowsGone)
}

func TestABatchIsFoundWhenItIsReady(t *testing.T) {
	f := newFixture(t)
	var id uuid.UUID
	require.NoError(t, f.inTx(t, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		id, err = imports.CreateBatch(ctx, tx, f.who, imports.NewBatch{
			Module: module, CompanyIDs: []uuid.UUID{f.ptA, f.ptB}, Rejected: json.RawMessage(`[{"line":3}]`),
			IgnoredColumns: []string{"Catatan"},
		})
		return err
	}))
	find := func(name string) (batch imports.Batch, err error) {
		err = f.inTx(t, func(ctx context.Context, tx pgx.Tx) error {
			batch, err = imports.FindBatch(ctx, tx, name, id)
			return err
		})
		return batch, err
	}
	ready := func() error {
		return f.inTx(t, func(ctx context.Context, tx pgx.Tx) error {
			_, err := imports.ReadyBatch(ctx, tx, f.who, module, id, 1, 2)
			return err
		})
	}
	run := f.newRun(t, f.ptA, func(n *imports.NewRun) { n.BatchID, n.IgnoredColumns = &id, []string{"Catatan"} })

	_, err := find(module)
	require.ErrorIs(t, err, imports.ErrNotFound, "not ready")
	require.ErrorIs(t, f.start(t, run, imports.Skip), imports.ErrNotFound, "a run of a batch that is not ready")
	assert.Empty(t, f.stored(t, run.ID).Ignored, "a run of a batch keeps none")

	require.NoError(t, ready())
	require.ErrorIs(t, ready(), imports.ErrNotFound, "a second ready changes nothing")

	batch, err := find(module)
	require.NoError(t, err)
	assert.Equal(t, []uuid.UUID{f.ptA, f.ptB}, batch.CompanyIDs)
	assert.JSONEq(t, `[{"line":3}]`, string(batch.Rejected))
	assert.Equal(t, [2]int{1, 2}, [2]int{batch.Wrong, batch.WrongOnUpdate})
	assert.Equal(t, []string{"Catatan"}, batch.IgnoredColumns)
	_, err = find("lain")
	require.ErrorIs(t, err, imports.ErrNotFound)
	assert.Equal(t, []entry{{
		Action: "contoh_import.uploaded", Account: &f.who.AccountID,
		Details: map[string]any{"companies": 2.0, "wrong": 1.0, "wrong_on_update": 2.0},
	}}, f.entries(t, id), "one entry of the Group scope")

	var found imports.Run
	require.NoError(t, f.inCompany(t, f.ptA, func(ctx context.Context, tx pgx.Tx) error {
		found, err = imports.FindBatchRun(ctx, tx, module, f.ptA, id)
		return err
	}))
	assert.Equal(t, run.ID, found.ID)
	err = f.inCompany(t, f.ptB, func(ctx context.Context, tx pgx.Tx) error {
		_, err := imports.FindBatchRun(ctx, tx, module, f.ptB, id)
		return err
	})
	require.ErrorIs(t, err, imports.ErrNotFound)
}

// BR25: a wrong row of the file refuses the start of every run.
func TestAStartIsRefusedForAWrongRow(t *testing.T) {
	f := newFixture(t)
	wrong := f.newRun(t, f.ptA, func(n *imports.NewRun) { n.Wrong = 1 })
	updateOnly := f.newRun(t, f.ptA, func(n *imports.NewRun) { n.WrongOnUpdate = 1 })
	_, otherWrong := f.newBatch(t, 1, 0, f.ptB)
	_, otherUpdate := f.newBatch(t, 0, 1, f.ptB)

	require.ErrorIs(t, f.start(t, wrong, imports.Skip), imports.ErrHasErrors)
	require.ErrorIs(t, f.start(t, wrong, imports.Update), imports.ErrHasErrors)
	require.ErrorIs(t, f.start(t, updateOnly, imports.Update), imports.ErrHasErrors)
	require.ErrorIs(t, f.start(t, otherWrong[0], imports.Skip), imports.ErrHasErrors, "the run itself is clean")
	require.ErrorIs(t, f.start(t, otherUpdate[0], imports.Update), imports.ErrHasErrors)
	assert.Equal(t, 0, f.kit.Count(t, `SELECT count(*) FROM import_runs WHERE status <> 'previewed'`))
	assert.Equal(t, 0, f.kit.Count(t, `SELECT count(*) FROM audit_logs WHERE action = 'contoh_import.started'`))

	require.NoError(t, f.start(t, updateOnly, imports.Skip))
	require.NoError(t, f.start(t, otherUpdate[0], imports.Skip))
}

func TestAStartMakesTheRunPendingWithOneAuditEntry(t *testing.T) {
	f := newFixture(t)
	ref := f.newRun(t, f.ptA)
	var started imports.Run

	require.NoError(t, f.inCompany(t, f.ptA, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		started, err = imports.Start(ctx, tx, f.who, ref, imports.Update)
		return err
	}))

	assert.Equal(t, imports.Pending, started.Status)
	assert.Equal(t, imports.Update, started.Existing)
	assert.Equal(t, "pending", f.stored(t, ref.ID).Status)
	require.ErrorIs(t, f.start(t, ref, imports.Skip), imports.ErrNotPreview)
	assert.Equal(t, "update", f.stored(t, ref.ID).Existing)
	entries := f.entries(t, ref.ID)
	require.Len(t, entries, 2)
	assert.Equal(t, entry{
		Action: "contoh_import.started", Company: &f.ptA, Account: &f.who.AccountID,
		Details: map[string]any{"existing": "update"},
	}, entries[1])
}

// The starter is the person who started the run, who can be another one than the uploader. It stays after the end.
func TestAStartKeepsThePersonWhoStartedNotTheUploader(t *testing.T) {
	f := newFixture(t)
	ref := f.newRun(t, f.ptA)
	other := actor.Actor{AccountID: f.kit.NewAccount(t), SessionID: uuid.NewV7()}
	preview, err := f.find(t, ref)
	require.NoError(t, err)
	assert.Nil(t, preview.StartedBy, "a preview has no starter")

	var started imports.Run
	require.NoError(t, f.inCompany(t, f.ptA, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		started, err = imports.Start(ctx, tx, other, ref, imports.Skip)
		return err
	}))

	require.NotNil(t, started.StartedBy)
	assert.Equal(t, other.AccountID, *started.StartedBy)
	assert.Equal(t, f.who.AccountID, started.CreatedBy)
	require.NoError(t, f.take(t, ref))
	require.NoError(t, f.finish(t, ref))
	done, err := f.find(t, ref)
	require.NoError(t, err)
	require.NotNil(t, done.StartedBy)
	assert.Equal(t, other.AccountID, *done.StartedBy)
}

func TestOneImportOfACompanyRunsAndTheBusyPreviewKeepsAMark(t *testing.T) {
	f := newFixture(t)
	first, second, other := f.newRun(t, f.ptA), f.newRun(t, f.ptA), f.newRun(t, f.ptB)
	require.NoError(t, f.start(t, first, imports.Skip))
	mark := func(ref imports.Ref) error {
		return f.inCompany(t, ref.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
			return imports.MarkBusy(ctx, tx, ref)
		})
	}

	require.ErrorIs(t, f.start(t, second, imports.Skip), imports.ErrBusy)
	require.NoError(t, f.start(t, other, imports.Skip), "another Company is free")
	require.NoError(t, mark(second))
	require.NoError(t, mark(first), "a run that is no preview stays as it is")

	assert.Equal(t, "busy", f.stored(t, second.ID).Failure)
	assert.Empty(t, f.stored(t, first.ID).Failure)
	require.NoError(t, f.take(t, first))
	require.NoError(t, f.finish(t, first))
	require.NoError(t, f.start(t, second, imports.Skip))
	assert.Empty(t, f.stored(t, second.ID).Failure, "a start clears the mark")
}

// AB9, T07: parallel starts of one run, and of several runs of one Company.
func TestParallelStartsStartOneRun(t *testing.T) {
	f := newFixture(t)
	race := func(refs []imports.Ref) (won int, other []error) {
		var mutex sync.Mutex
		var group sync.WaitGroup
		release := make(chan struct{})
		for _, ref := range refs {
			group.Go(func() {
				<-release
				err := f.start(t, ref, imports.Skip)
				mutex.Lock()
				defer mutex.Unlock()
				if err == nil {
					won++
				} else {
					other = append(other, err)
				}
			})
		}
		close(release)
		group.Wait()
		return won, other
	}
	one := f.newRun(t, f.ptA)
	same := make([]imports.Ref, 10)
	for i := range same {
		same[i] = one
	}

	won, refused := race(same)

	require.Equal(t, 1, won)
	for _, err := range refused {
		require.True(t, errors.Is(err, imports.ErrNotPreview) || errors.Is(err, imports.ErrBusy), err)
	}
	assert.Len(t, f.entries(t, one.ID), 2, "uploaded and one started")

	many := make([]imports.Ref, 10)
	for i := range many {
		many[i] = f.newRun(t, f.ptB)
	}
	won, refused = race(many)
	require.Equal(t, 1, won)
	for _, err := range refused {
		require.ErrorIs(t, err, imports.ErrBusy)
	}
	assert.Equal(t, 1, f.kit.Count(t, `SELECT count(*) FROM import_runs WHERE company_id = $1 AND status = 'pending'`, f.ptB))
}
