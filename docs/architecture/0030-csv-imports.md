# 0030 CSV imports: one run per Company, written by the worker

Status: Accepted by the start bundle of `docs/plans/2027-01-02-location-import.md`. The Location is the first import.

## Context

HR wants to fill master data from a CSV file, for one Company and for several Companies in the Group mode (user, 2027-01-02). A request must not write
many rows: it can time out, and the person must keep the page open. River is in the repository already (ADR 0003): it is the job queue on PostgreSQL.
One transaction belongs to one Company (ADR 0008, 0009).

## Decision

- **Preview, then a job.** The upload checks every row and writes no business row. The person starts the run, and the worker writes the rows.
- **All or nothing (user, 2027-01-02).** One wrong row locks the whole file. The button is disabled, the start is refused, and the worker checks again before it writes. The person downloads all rows
  with the reasons, corrects them, and uploads again. In the Group mode the lock holds for the file, but each Company still has its own transaction. So after the start, one Company can fail while another is done.
- **One run per Company.** The table `import_runs` has one row per Company, with a `company_id` and a policy. An upload in the Company mode makes one
  run. An upload in the Group mode makes one `import_batches` row and one run per Company of the file. So one Company can fail while another is done.
- **The upload itself is not kept.** A run keeps only the checked rows of its Company. They go away when the run ends; a run that failed because a row became wrong keeps them for 7 days.
- **One transaction per run** while a run has at most 500 rows. So a run is complete or has written nothing, and a second try of River is safe. An
  import with more rows adds chunks and a counter (`backend-jobs/references/long-running.md`).
- **A batch names its Companies.** Its status reads one Company after the other, each in an own transaction. So `db.InCompanies` gets no new caller.
- **Platform and module.** `internal/platform/csvfile` reads and checks a file by a column list. `internal/platform/imports` owns both tables, the states,
  and the clean-up. A module owns its columns, its checks, and its writes.

## Consequences

- The employee import reuses both platform packages.
- The worker must run where imports are used. Without it, a run stays `pending`, and after 15 minutes it ends as `failed`.
- The status of a batch with many Companies costs one short transaction for each. A file can name at most 100 Companies.

## Revisit when

- An import has more than 500 rows per Company.
- A second feature needs the original file after the upload.
