package db_test

import (
	"context"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/apierror"
	"hris/api/internal/platform/db"
	"hris/api/internal/platform/testkit"
)

func TestDeadlockRepeatsTheWholeTransactionOnce(t *testing.T) {
	kit := testkit.NewDB(t)
	_, err := kit.Owner.Exec(t.Context(), `
		CREATE TABLE counters (id INTEGER PRIMARY KEY, n INTEGER NOT NULL DEFAULT 0);
		INSERT INTO counters (id) VALUES (1), (2);
		GRANT SELECT, UPDATE ON counters TO hris_app`)
	require.NoError(t, err)

	var calls, held sync.WaitGroup
	held.Add(2)
	errs, runs := make([]error, 2), make([]int, 2)
	order := [2][2]int{{1, 2}, {2, 1}} // the opposite order (against D14)
	for i := range 2 {
		calls.Go(func() {
			errs[i] = db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
				runs[i]++
				for step, id := range order[i] {
					if _, err := tx.Exec(ctx, `UPDATE counters SET n = n + 1 WHERE id = $1`, id); err != nil {
						return err
					}
					if step == 0 && runs[i] == 1 {
						held.Done()
						held.Wait() // both hold their first row now
					}
				}
				return nil
			})
		})
	}
	calls.Wait()

	require.Equal(t, []error{nil, nil}, errs)
	require.Equal(t, 3, runs[0]+runs[1])
	require.Equal(t, 4, kit.Count(t, `SELECT sum(n)::int FROM counters`), "the rolled back attempt left nothing")
}

func TestASerializationFailureStopsAfterThreeAttempts(t *testing.T) {
	kit := testkit.NewDB(t)
	runs := 0

	err := db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
		runs++
		_, err := tx.Exec(ctx, `DO $$ BEGIN RAISE EXCEPTION USING ERRCODE = '40001'; END $$`)
		return err
	})

	require.ErrorContains(t, err, "40001")
	require.Equal(t, 3, runs)
}

func TestAnotherErrorIsNotRepeated(t *testing.T) {
	kit := testkit.NewDB(t)
	runs := 0

	err := db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
		runs++
		_, err := tx.Exec(ctx, `SELECT 1/0`)
		return err
	})

	require.Error(t, err)
	require.Equal(t, 1, runs)
}

func TestFullPoolAnswersUnavailableInsteadOfWaiting(t *testing.T) {
	kit := testkit.NewDB(t)
	pool := singleConnection(t, kit)
	busy, err := pool.Acquire(t.Context())
	require.NoError(t, err)
	defer busy.Release()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	start := time.Now()

	err = db.InTx(ctx, pool, func(context.Context, pgx.Tx) error { return nil })

	require.Equal(t, apierror.Overloaded(), err)
	require.Equal(t, http.StatusServiceUnavailable, apierror.Overloaded().GetStatus())
	require.InDelta(t, 3, time.Since(start).Seconds(), 1, "the wait is shorter than the list and statement limits")
}
