# Long-Running Jobs: Imports, Large Exports

The state that a person sees lives in a table (J10). This page owns the table, the worker rules, and the clean-up. The routes,
limits, and CSV
rules of an import are in `import-pipeline`; an export is in `export-csv`. 

**Built:** `apps/api/internal/platform/imports/` with the tables `import_runs` and `import_batches` (ADR 0030). A new import uses this package and adds no table. It
writes each Company in one transaction, without chunks. The table and the chunk rules below are the pattern for a run that needs chunks or is no import.

## Run table

All imports share one table with the column `module`. Another kind of run gets its own table.

```sql
-- Delete strategy: never for the row (history of the run). The clean-up removes the file.
CREATE TABLE imports (
    id             UUID PRIMARY KEY,
    company_id     UUID NOT NULL CONSTRAINT imports_company_fk REFERENCES companies (id),
    module         TEXT NOT NULL,
    status         TEXT NOT NULL DEFAULT 'previewed'
        CONSTRAINT imports_status_ck CHECK (status IN ('previewed', 'pending', 'running', 'done', 'failed')),
    total_rows     INTEGER NOT NULL CONSTRAINT imports_total_ck CHECK (total_rows >= 0),
    processed_rows INTEGER NOT NULL DEFAULT 0,
    added_rows     INTEGER NOT NULL DEFAULT 0,
    updated_rows   INTEGER NOT NULL DEFAULT 0,
    skipped_rows   INTEGER NOT NULL DEFAULT 0,
    rejected_rows  INTEGER NOT NULL DEFAULT 0,
    failure        TEXT,                       -- a code, never an error text
    created_by     UUID NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    finished_at    TIMESTAMPTZ,
    CONSTRAINT imports_company_id_uq UNIQUE (company_id, id),
    CONSTRAINT imports_processed_ck CHECK (processed_rows BETWEEN 0 AND total_rows)
);
CREATE UNIQUE INDEX imports_one_running_uq ON imports (company_id, module) WHERE status IN ('pending', 'running');
-- the policy block of D16 and the grants
```

- The unique index replaces a lock. A second start violates it → 409 `invalid_state`.
- **A Group import** covers several Companies. A batch without `company_id` is the parent, and each Company has its own run with its counts (ADR 0008).

## Start

In one transaction: `UPDATE … SET status = 'pending' WHERE company_id = @company_id AND id = @id AND status = 'previewed'`, the
audit entry, and `InsertTx` with the
import id and the Company id on the queue `heavy`.

## Worker rules

1. Take the run: `UPDATE … SET status = 'running', updated_at = now() WHERE … AND status IN ('pending', 'running')`. No row → the
   run was ended:
   `river.JobCancel`.
2. Check again that the person who started it may still do so.
3. Read and check the file. Go through it in order, and start after `processed_rows` (J03).
4. One chunk is one `db.InCompany`, in this order:
   1. `SELECT … FROM imports WHERE … AND status = 'running' AND processed_rows = @start FOR UPDATE`. No row → stop.
   2. The bulk write (`../../backend-database/references/queries.md`).
   3. The counters with `processed_rows = @start + @count`, `updated_at = now()`, and `live.Notify` when a screen follows it.
5. The last chunk sets `done` and `finished_at`, with an audit entry that holds counts.

River can run the job twice at the same time after a rescue. The lock makes the second one wait. It then finds another
`processed_rows` and stops, so no chunk counts twice. A run that was ended writes nothing more.

- Never hold one transaction over the whole file: it blocks the clean-up of old rows, and an error loses all progress.
- Keep the file and one chunk in memory, not the parsed rows of the whole file.
- `ctx` ends at the timeout or at a deploy. Check `ctx.Err()` between chunks and return it. The retry goes on at `processed_rows`.
- Set `Timeout` of the worker well above the normal time and below `RescueStuckJobsAfter`.
- A wrong row is data. Only a broken connection or a bug fails the job. When `job.Attempt >= job.MaxAttempts`, set `failed` with a code
  before you return the error.

## Schedules

| Schedule | Every | Work |
|---|---|---|
| stale runs (J11) | 5 minutes | `pending` or `running` with `updated_at` older than 15 minutes → `failed`, code `stopped` |
| clean-up | each full hour | delete the unstarted previews and the rows whose period ended |

`pending` can wait long behind other runs. So measure the limit from the last change, and keep the queue free. A stopped run keeps the
rows that it stored. The person uploads the file again, and the mode `skip` passes over them.

## Large exports

The same pattern: a run row, a job, the file in private storage, a status operation, and a download that checks the owner first. It
waits for the storage decision. A small export is built in the request (`export-csv`).

## Tests

- [ ] The job runs twice, and also stops after chunk 1 and runs again: no double row, right counters.
- [ ] Two parallel starts: one run. Another Company starts at the same time.
- [ ] A dead run becomes `failed`; a late chunk writes nothing; the next run starts.
- [ ] A person who lost the key between start and work: the run ends as `failed`, and nothing is written.
