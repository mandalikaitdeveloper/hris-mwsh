package filestore

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"uuid"

	"github.com/riverqueue/river"
)

// DeleteObjectsArgs names objects that a change left behind: keys and the Company, no personal value (J04, S28).
type DeleteObjectsArgs struct {
	CompanyID uuid.UUID `json:"company_id"`
	Keys      []string  `json:"keys"`
}

// Kind is stored with each job. A rename needs KindAliases until the old jobs are done (J07).
func (DeleteObjectsArgs) Kind() string { return "filestore.delete_objects" }

// CleanupArgs starts one run of the clean-up. It needs no argument: the age of each row decides.
type CleanupArgs struct{}

// Kind is stored with each job.
func (CleanupArgs) Kind() string { return "filestore.cleanup" }

type deleteObjectsWorker struct {
	river.WorkerDefaults[DeleteObjectsArgs]

	files *Files
}

// Work is safe to repeat: a missing object is a success (J03). River repeats a failed run (J05). A key outside the
// Company of the arguments cancels the job before any delete (J04, S09).
func (w *deleteObjectsWorker) Work(ctx context.Context, job *river.Job[DeleteObjectsArgs]) error {
	prefix := job.Args.CompanyID.String() + "/"
	for _, key := range job.Args.Keys {
		if !strings.HasPrefix(key, prefix) {
			return river.JobCancel(errors.New("filestore: a key is outside the company of the job"))
		}
	}
	for _, key := range job.Args.Keys {
		if err := w.files.Delete(ctx, key); err != nil {
			return err
		}
	}
	return nil
}

type cleanupWorker struct {
	river.WorkerDefaults[CleanupArgs]

	files *Files
}

// Work is thin (J06). The log line holds counts only, also after an error (S03).
func (w *cleanupWorker) Work(ctx context.Context, _ *river.Job[CleanupArgs]) error {
	result, err := w.files.Cleanup(ctx)
	slog.InfoContext(ctx, "filestore cleanup", "uploads", result.Uploads)
	return err
}

// AddWorkers registers the jobs of this package. Only the worker process calls it (J01).
func AddWorkers(workers *river.Workers, files *Files) {
	river.AddWorker(workers, &deleteObjectsWorker{files: files})
	river.AddWorker(workers, &cleanupWorker{files: files})
}
