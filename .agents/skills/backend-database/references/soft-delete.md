# Soft Delete: Indexes, Archive, Purge (D11)

Soft delete is not the default. Use it when a user must restore a record, or when history still names it. Posted records are never
deleted. Everything else is deleted for real, and the audit entry keeps the fact.

## Lifecycle

```mermaid
stateDiagram-v2
  [*] --> active
  active --> deleted: DELETE sets deleted_at
  deleted --> active: restore, audited
  deleted --> archived: job, after 30 days, when nothing names it
  archived --> [*]: job, after 365 days
```

The days are defaults of the example. For a table with personal data, the owner decides them (`docs/conventions/privacy.md`).

## Parts

1. **Schema.** `../../backend-module/templates/01-migration-queries.md` → `division`: partial indexes, a partial unique index, the archive
   table with the same columns in the same order, the policy on both tables, and the grants.
2. **Reads.** Every normal query has `deleted_at IS NULL`. A list of deleted records is an operation of its own.
3. **Restore** (when the design wants it): `UPDATE … SET deleted_at = NULL … WHERE deleted_at IS NOT NULL`. Another record can use the code
   now: map the unique violation. Audit with `<module>.restore`.
4. **Retention.** Two queries of the module, run by a job.

## Retention

The queries `ArchiveDivisions` and `PurgeDivisions` are in the same template. Points that matter:

- `make_interval(days => @days::int)` keeps the period out of the text.
- `FOR UPDATE SKIP LOCKED` passes over rows that a request changes now.
- The `NOT EXISTS` guard leaves rows that another table names. They stay deleted and visible for history.
- `SELECT moved.*, now()` needs the same column order in both tables. A migration of one table changes the other one too.

The service runs each batch in its own transaction, for one Company (`service.go` → `ApplyRetention`). The worker loops over the
Companies, because no role may read across them (ADR 0009):

```go
package division

import (
	"context"
	"errors"
	"uuid"

	"github.com/riverqueue/river"
)

// RetentionArgs starts one retention run for every Company.
type RetentionArgs struct{}

func (RetentionArgs) Kind() string { return "division.retention" }

type retentionWorker struct {
	river.WorkerDefaults[RetentionArgs]

	svc        *Service
	companyIDs func(context.Context) ([]uuid.UUID, error)
}

// Work handles each Company in its own transactions. A failure in one Company does not stop the others.
func (w *retentionWorker) Work(ctx context.Context, _ *river.Job[RetentionArgs]) error {
	ids, err := w.companyIDs(ctx)
	if err != nil {
		return err
	}
	var failed []error
	for _, id := range ids {
		failed = append(failed, w.svc.ApplyRetention(ctx, id))
	}
	return errors.Join(failed...)
}

// AddWorkers registers the jobs of this module. Only the worker process calls it (J01).
func AddWorkers(workers *river.Workers, svc *Service, companyIDs func(context.Context) ([]uuid.UUID, error)) {
	river.AddWorker(workers, &retentionWorker{svc: svc, companyIDs: companyIDs})
}
```

The schedule is in `../../backend-jobs/references/schedules.md`.

## Tests

- A deleted record is not in `Get` and `List`; a second delete is 404; its code is free again.
- `TestRetentionArchivesThenPurgesAndKeepsUsedDivisions` in `../../backend-module/templates/06-tests.md`: set `deleted_at` and `archived_at` back in time
  as the owner, run the job, and count both tables.

## When it is not enough

A table with very many rows by time needs partitions: dropping an old one is instant. Name the key early
(`schema-design.md` §4).
