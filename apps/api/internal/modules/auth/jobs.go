package auth

import (
	"context"
	"log/slog"

	"github.com/riverqueue/river"
)

// CleanupArgs starts one run of the clean-up. It needs no argument: the age of each row decides (J04).
type CleanupArgs struct{}

// Kind is stored with each job. A rename needs KindAliases until the old jobs are done (J07).
func (CleanupArgs) Kind() string { return "auth.cleanup" }

type cleanupWorker struct {
	river.WorkerDefaults[CleanupArgs]

	svc *Service
}

// Work is thin (J06). The log line holds counts only, also after an error: the finished batches stay (S03).
func (w *cleanupWorker) Work(ctx context.Context, _ *river.Job[CleanupArgs]) error {
	result, err := w.svc.Cleanup(ctx)
	slog.InfoContext(ctx, "auth cleanup",
		"handoff_keys", result.HandoffKeys, "sessions", result.Sessions, "access_links", result.AccessLinks,
		"trusted_devices", result.TrustedDevices, "sign_in_challenges", result.Challenges)
	return err
}

// AddWorkers registers the jobs of this module. Only the worker process calls it (J01).
func AddWorkers(workers *river.Workers, svc *Service) {
	river.AddWorker(workers, &cleanupWorker{svc: svc})
}
