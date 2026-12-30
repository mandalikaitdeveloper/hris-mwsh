# A Job Inside a Module: `jobs.go`

Example: after a suspension, one notice goes out. `employee` is an example, not a designed rule.

## 1. The service method does the work

From `../../backend-module/templates/04-service.md` → `employee`:

```go
func (s *Service) SendSuspendNotice(ctx context.Context, companyID, employeeID uuid.UUID) error {
	row, err := s.read(ctx, companyID, employeeID)
	if err != nil {
		return err
	}
	if row.SuspendNoticeAt != nil {
		return nil // done by an earlier run
	}
	if err := s.notifier.EmployeeSuspended(ctx, employeeID, employeeID); err != nil {
		return fmt.Errorf("send suspend notice: %w", err)
	}
	return db.InCompany(ctx, s.pool, companyID, func(ctx context.Context, tx pgx.Tx) error {
		return markSuspendNotice(ctx, tx, companyID, employeeID)
	})
}
```

A crash between the call and the mark repeats the call. The stable key lets the provider drop it.

## 2. Arguments and worker

```go
package employee

import (
	"context"
	"errors"
	"uuid"

	"github.com/riverqueue/river"
)

// SuspendNoticeArgs is the payload: ids only (J04).
type SuspendNoticeArgs struct {
	CompanyID  uuid.UUID `json:"company_id"`
	EmployeeID uuid.UUID `json:"employee_id"`
}

// Kind is stored with each job. A rename needs KindAliases until the old jobs are done (J07).
func (SuspendNoticeArgs) Kind() string { return "employee.suspend_notice" }

type suspendNoticeWorker struct {
	river.WorkerDefaults[SuspendNoticeArgs]

	svc *Service
}

// Work is thin (J06): one service call, then the choice between a retry and a final stop.
func (w *suspendNoticeWorker) Work(ctx context.Context, job *river.Job[SuspendNoticeArgs]) error {
	err := w.svc.SendSuspendNotice(ctx, job.Args.CompanyID, job.Args.EmployeeID)
	if errors.Is(err, ErrNotFound) {
		return river.JobCancel(err) // no retry can help (J05)
	}
	return err
}

// AddWorkers registers the jobs of this module. Only the worker process calls it (J01).
func AddWorkers(workers *river.Workers, svc *Service) {
	river.AddWorker(workers, &suspendNoticeWorker{svc: svc})
}
```

- A longer limit: `func (w *suspendNoticeWorker) Timeout(*river.Job[SuspendNoticeArgs]) time.Duration`.
- Another queue or number of attempts: `func (SuspendNoticeArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue:
  "heavy"} }`.
- "At most one waiting job of this kind for these arguments": `UniqueOpts: river.UniqueOpts{ByArgs: true}`. It saves work. It does not
  replace J03.
- A job that writes an audit entry uses `actor.System(companyID)`.

## 3. Registration

```go
package app

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"hris/api/internal/modules/division"
	"hris/api/internal/modules/employee"
)

// Workers registers the jobs of every module for the worker process (J01).
func (a *App) Workers(companyIDs func(context.Context) ([]uuid.UUID, error)) *river.Workers {
	workers := river.NewWorkers()
	division.AddWorkers(workers, a.divisions, companyIDs)
	employee.AddWorkers(workers, a.employees)
	return workers
}

// Schedules lists the timetable. River elects one leader among the workers, and only the leader inserts (J09).
func Schedules() []*river.PeriodicJob {
	return []*river.PeriodicJob{
		river.NewPeriodicJob(dailyAt{Hour: 19, Minute: 30}, // UTC; 02:30 in Jakarta
			func() (river.JobArgs, *river.InsertOpts) { return division.RetentionArgs{}, nil },
			&river.PeriodicJobOpts{ID: "division_retention"}),
	}
}

// dailyAt runs once a day at a fixed UTC time, also after a restart. River's PeriodicInterval starts to count at
// the start of the process, so a daily deploy would move it again and again.
type dailyAt struct{ Hour, Minute int }

func (d dailyAt) Next(now time.Time) time.Time {
	now = now.UTC()
	next := time.Date(now.Year(), now.Month(), now.Day(), d.Hour, d.Minute, 0, 0, time.UTC)
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

// CompanyIDs reads the ids that a job across Companies loops over. The Company module replaces it.
func CompanyIDs(pool *pgxpool.Pool) func(context.Context) ([]uuid.UUID, error) {
	return func(ctx context.Context) ([]uuid.UUID, error) {
		rows, err := pool.Query(ctx, `SELECT id FROM companies ORDER BY id`)
		if err != nil {
			return nil, fmt.Errorf("list companies: %w", err)
		}
		return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	}
}
```

## 4. Insert

`s.queue.InsertTx(ctx, tx, args, nil)` in the service. Another module that needs this job calls a method of this service; it never
builds the
arguments (A02).

## 5. Tests

| What | How |
|---|---|
| The work, its repeat, its failure | normal service tests with a fake for the outside system |
| The job exists after the change, and not after a refusal | `rivertest.RequireInserted`, and a count of `river_job` |
| Cancel or retry | start a client with only this worker, insert one job, wait for its event |

The third form, from the `employee` tests:

```go
events, cancel := client.Subscribe(river.EventKindJobCancelled, river.EventKindJobFailed)
defer cancel()
require.NoError(t, client.Start(t.Context()))
t.Cleanup(func() { <-client.Stopped() }) // the end of the test context stops the client
_, err = client.Insert(t.Context(), employee.SuspendNoticeArgs{CompanyID: company, EmployeeID: uuid.NewV7()}, nil)
require.NoError(t, err)
require.Equal(t, rivertype.JobStateCancelled, (<-events).Job.State)
```

The worker runs on `kit.App`, so it has the role of the server and the policies are active.
