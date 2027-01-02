package location

import (
	"context"
	"errors"
	"time"
	"uuid"

	"github.com/riverqueue/river"

	"hris/api/internal/platform/imports"
)

// ImportArgs starts the worker of one run of the CSV import. It holds two ids only (J04).
type ImportArgs struct {
	CompanyID uuid.UUID `json:"company_id"`
	RunID     uuid.UUID `json:"run_id"`
}

// Kind is stored with each job. A rename needs KindAliases until the old jobs are done (J07).
func (ImportArgs) Kind() string { return "location.import" }

// importAttempts bounds the tries of a run. The waits between them are far below the 15 minutes after which a run
// without progress ends.
const importAttempts = 5

// InsertOpts puts an import into the queue of the slow jobs (J08).
func (ImportArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: "heavy", MaxAttempts: importAttempts}
}

// importTimeout is the limit of one attempt. It is far above the time of 500 rows, and below the 15 minutes after
// which a run without progress ends (J12).
const importTimeout = 5 * time.Minute

type importWorker struct {
	river.WorkerDefaults[ImportArgs]

	svc *Service
}

// Timeout gives the attempt its own limit.
func (w *importWorker) Timeout(*river.Job[ImportArgs]) time.Duration { return importTimeout }

// Work is thin (J06). A run that ended, also by this attempt, is no reason to try again (J05).
func (w *importWorker) Work(ctx context.Context, job *river.Job[ImportArgs]) error {
	err := w.svc.RunImport(ctx, job.Args.CompanyID, job.Args.RunID, job.MaxAttempts-job.Attempt)
	if errors.Is(err, imports.ErrEnded) || errors.Is(err, errRightLost) || errors.Is(err, errRowsChanged) {
		return river.JobCancel(err)
	}
	return err
}

// AddWorkers registers the jobs of this module. Only the worker process calls it (J01).
func AddWorkers(workers *river.Workers, svc *Service) {
	river.AddWorker(workers, &importWorker{svc: svc})
}
