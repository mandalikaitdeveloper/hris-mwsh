package imports_test

import (
	"context"
	"sync"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/actor"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/imports"
	"hris/api/internal/platform/testkit"
)

const module = "contoh"

type fixture struct {
	kit      *testkit.DB
	ptA, ptB uuid.UUID
	who      actor.Actor
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	kit := testkit.NewDB(t)
	return fixture{
		kit: kit, ptA: kit.NewCompany(t), ptB: kit.NewCompany(t),
		who: actor.Actor{AccountID: kit.NewAccount(t), SessionID: uuid.NewV7()},
	}
}

func (f fixture) inCompany(t *testing.T, company uuid.UUID, fn func(ctx context.Context, tx pgx.Tx) error) error {
	t.Helper()
	return db.InCompany(t.Context(), f.kit.App, company, fn)
}

func (f fixture) inTx(t *testing.T, fn func(ctx context.Context, tx pgx.Tx) error) error {
	t.Helper()
	return db.InTx(t.Context(), f.kit.App, fn)
}

// newRun is a clean preview of the Company; change can alter it.
func (f fixture) newRun(t *testing.T, company uuid.UUID, changes ...func(*imports.NewRun)) imports.Ref {
	t.Helper()
	n := imports.NewRun{CompanyID: company, Module: module, Counts: map[string]int{"new": 2}, Rows: []byte("isi")}
	for _, change := range changes {
		change(&n)
	}
	ref := imports.Ref{Module: n.Module, CompanyID: company}
	if n.BatchID != nil {
		ref.BatchID = *n.BatchID
	}
	require.NoError(t, f.inCompany(t, company, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		ref.ID, err = imports.CreateRun(ctx, tx, f.who, n)
		return err
	}))
	return ref
}

// newBatch makes a ready batch with one clean run per Company.
func (f fixture) newBatch(t *testing.T, wrong, wrongOnUpdate int, companies ...uuid.UUID) (uuid.UUID, []imports.Ref) {
	t.Helper()
	id := f.unreadyBatch(t, companies...)
	var refs []imports.Ref
	for _, company := range companies {
		refs = append(refs, f.newRun(t, company, func(n *imports.NewRun) { n.BatchID = &id }))
	}
	require.NoError(t, f.inTx(t, func(ctx context.Context, tx pgx.Tx) error {
		_, err := imports.ReadyBatch(ctx, tx, f.who, module, id, wrong, wrongOnUpdate)
		return err
	}))
	return id, refs
}

func (f fixture) unreadyBatch(t *testing.T, companies ...uuid.UUID) (id uuid.UUID) {
	t.Helper()
	require.NoError(t, f.inTx(t, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		id, err = imports.CreateBatch(ctx, tx, f.who, imports.NewBatch{
			Module: module, CompanyIDs: companies, IgnoredColumns: []string{"Catatan"},
		})
		return err
	}))
	return id
}

func (f fixture) start(t *testing.T, ref imports.Ref, existing imports.Existing) error {
	t.Helper()
	return f.inCompany(t, ref.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := imports.Start(ctx, tx, f.who, ref, existing)
		return err
	})
}

func (f fixture) find(t *testing.T, ref imports.Ref) (run imports.Run, err error) {
	t.Helper()
	err = f.inCompany(t, ref.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		run, err = imports.FindRun(ctx, tx, ref)
		return err
	})
	return run, err
}

func (f fixture) take(t *testing.T, ref imports.Ref) error {
	t.Helper()
	return f.inCompany(t, ref.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := imports.Take(ctx, tx, ref.CompanyID, ref.ID)
		return err
	})
}

// finish locks the run and ends it, as the transaction of a worker does.
func (f fixture) finish(t *testing.T, ref imports.Ref) error {
	t.Helper()
	return f.inCompany(t, ref.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
		if _, _, err := imports.Lock(ctx, tx, ref.CompanyID, ref.ID); err != nil {
			return err
		}
		return imports.Finish(ctx, tx, ref.CompanyID, ref.ID, map[string]int{"added": 2})
	})
}

func (f fixture) running(t *testing.T, company uuid.UUID) imports.Ref {
	t.Helper()
	ref := f.newRun(t, company)
	require.NoError(t, f.start(t, ref, imports.Skip))
	require.NoError(t, f.take(t, ref))
	return ref
}

type stored struct {
	Status, Existing, Failure, Rows string
	Ignored                         []string
}

func (f fixture) stored(t *testing.T, id uuid.UUID) (s stored) {
	t.Helper()
	require.NoError(t, f.kit.Owner.QueryRow(t.Context(), `
		SELECT status, existing, coalesce(failure, ''), convert_from(rows, 'UTF8'), ignored_columns
		FROM import_runs WHERE id = $1`, id).Scan(&s.Status, &s.Existing, &s.Failure, &s.Rows, &s.Ignored))
	return s
}

// age moves the times of a run into the past. finished_at moves only when the run ended.
func (f fixture) age(t *testing.T, id uuid.UUID, by string) {
	t.Helper()
	_, err := f.kit.Owner.Exec(t.Context(), `UPDATE import_runs SET created_at = now() - $2::interval,
		updated_at = now() - $2::interval, finished_at = finished_at - $2::interval WHERE id = $1`, id, by)
	require.NoError(t, err)
}

func (f fixture) ageBatch(t *testing.T, id uuid.UUID, by string) {
	t.Helper()
	_, err := f.kit.Owner.Exec(t.Context(), `UPDATE import_batches SET created_at = now() - $2::interval WHERE id = $1`, id, by)
	require.NoError(t, err)
}

// gate holds a transaction of a test open until free runs. A deferred free also ends it after a failed assertion,
// else the pool of the test never closes.
func gate() (release <-chan struct{}, free func()) {
	c := make(chan struct{})
	return c, sync.OnceFunc(func() { close(c) })
}
