package jobs_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/stretchr/testify/require"

	"hris/api/internal/platform/db"
	"hris/api/internal/platform/jobs"
	"hris/api/internal/platform/testkit"
)

type greetArgs struct{}

func (greetArgs) Kind() string { return "test.greet" }

type greetWorker struct {
	river.WorkerDefaults[greetArgs]
}

func (greetWorker) Work(context.Context, *river.Job[greetArgs]) error { return nil }

func insertGreet(t *testing.T, kit *testkit.DB) {
	t.Helper()
	client, err := jobs.NewInserter(kit.App)
	require.NoError(t, err)
	require.NoError(t, db.InTx(t.Context(), kit.App, func(ctx context.Context, tx pgx.Tx) error {
		_, err := client.InsertTx(ctx, tx, greetArgs{}, nil)
		return err
	}))
}

// work runs the worker in the background and returns the function that stops it and waits for its end.
func work(t *testing.T, kit *testkit.DB, registrations []jobs.Registration) (stop func() error) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	ended := make(chan error, 1)
	go func() { ended <- jobs.Work(ctx, kit.App, registrations, nil, slog.New(slog.DiscardHandler)) }()
	t.Cleanup(cancel)
	return func() error {
		cancel()
		select {
		case err := <-ended:
			return err
		case <-time.After(20 * time.Second):
			t.Fatal("the worker did not stop")
			return nil
		}
	}
}

// J01: the API process has this client, and it cannot work a job.
func TestTheInserterNeverWorks(t *testing.T) {
	client, err := jobs.NewInserter(testkit.NewDB(t).App)
	require.NoError(t, err)

	require.ErrorContains(t, client.Start(t.Context()), "Queues and Workers")
}

func TestTheWorkerRunsARegisteredJobAsTheApplicationRole(t *testing.T) {
	kit := testkit.NewDB(t)
	insertGreet(t, kit)

	stop := work(t, kit, []jobs.Registration{func(w *river.Workers) { river.AddWorker(w, &greetWorker{}) }})

	require.Eventually(t, func() bool {
		var state string
		err := kit.Owner.QueryRow(t.Context(), `SELECT state FROM river_job WHERE kind = 'test.greet'`).Scan(&state)
		return err == nil && state == "completed"
	}, 15*time.Second, 50*time.Millisecond)
	require.NoError(t, stop())
}

// River refuses to start without a worker. Until a module has a job, the worker waits for its stop signal.
func TestAWorkerWithoutAnyJobWaitsForTheStopSignal(t *testing.T) {
	kit := testkit.NewDB(t)
	insertGreet(t, kit)
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	start := time.Now()

	require.NoError(t, jobs.Work(ctx, kit.App, nil, nil, slog.New(slog.DiscardHandler)))

	require.GreaterOrEqual(t, time.Since(start), 300*time.Millisecond)
	require.Equal(t, 1, kit.Count(t, `SELECT count(*) FROM river_job WHERE state = 'available'`))
}
