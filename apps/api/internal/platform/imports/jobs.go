package imports

import (
	"context"
	"log/slog"

	"github.com/riverqueue/river"
)

// CleanupArgs starts one run of the clean-up. It needs no argument: the age of each row decides.
type CleanupArgs struct{}

// Kind is stored with each job. A rename needs KindAliases until the old jobs are done (J07).
func (CleanupArgs) Kind() string { return "imports.cleanup" }

// EndStaleArgs starts one pass over the runs without progress.
type EndStaleArgs struct{}

// Kind is stored with each job.
func (EndStaleArgs) Kind() string { return "imports.end_stale" }

type cleanupWorker struct {
	river.WorkerDefaults[CleanupArgs]

	store *Store
}

// Work is thin (J06). The log line holds counts only, also after an error (S03).
func (w *cleanupWorker) Work(ctx context.Context, _ *river.Job[CleanupArgs]) error {
	result, err := w.store.Cleanup(ctx)
	slog.InfoContext(ctx, "imports cleanup", "previews", result.Previews, "rows", result.Rows, "batches", result.Batches)
	return err
}

type endStaleWorker struct {
	river.WorkerDefaults[EndStaleArgs]

	store *Store
}

// Work ends the dead runs (J11).
func (w *endStaleWorker) Work(ctx context.Context, _ *river.Job[EndStaleArgs]) error {
	ended, err := w.store.EndStale(ctx)
	slog.InfoContext(ctx, "imports end stale", "runs", ended)
	return err
}

// AddWorkers registers the jobs of this package. Only the worker process calls it (J01). internal/app also schedules
// EndStaleArgs every 5 minutes and CleanupArgs every night.
func AddWorkers(workers *river.Workers, store *Store) {
	river.AddWorker(workers, &cleanupWorker{store: store})
	river.AddWorker(workers, &endStaleWorker{store: store})
}
