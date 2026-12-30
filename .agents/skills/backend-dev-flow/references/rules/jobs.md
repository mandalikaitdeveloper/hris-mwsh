# Rules J: Background Jobs

River 0.51 on PostgreSQL (ADR 0003). How-to: `../../../backend-jobs/SKILL.md`.

## J01: Jobs run in the worker

The API makes a client without queues and workers, so it can only insert. A slow import or a crash in a job then never
slows a request. Both programs use the same `internal/app`.

## J02: The job commits with the change

Insert before the commit through another connection: the job can run for a change that never happens. Insert after the
commit: the process can die in between, and the job is lost. `InsertTx` writes the job row in the same transaction, so both
exist or neither does. The worker cannot see the row before the commit. No relay and no second store are needed.

`Insert` without a transaction is right only when no data change belongs to the job, for example "send this again".

## J03: Idempotent workers

A worker can die after the work and before River stores the result. The job then runs again. Choose one:

- read the state first ("already sent?") and stop;
- write with a condition (`WHERE sent_at IS NULL`) or a unique constraint, and treat "no row" as done;
- give the external system a stable key, so that it drops the double.

`UniqueOpts` limits double inserts. It does not make a worker idempotent.

## J04: Small arguments

Arguments are readable JSON in `river_job`, and they stay there for a day after the job. So: ids and small parameters. No
name, no secret, no file, no copy of a record that is old when the job runs. Company data needs `company_id`, because the worker
has no session: it calls `db.InCompany` with it.

## J05: Retries

River tries again with growing pauses, up to `MaxAttempts` (10 in our config, 25 in River). Return the error for a problem
that can pass. Return `river.JobCancel(err)` when no repeat can help: the record is gone, or a rule refuses it. Do not write a
loop with a sleep. A panic counts as a failed attempt.

## J06: Thin workers

The logic is a service method, so it has a normal service test (T01). `Work` calls it and sorts the error.

## J07: Names

`<module>.<job>`, lower case with `_`: `employee.suspend_notice`. The kind is stored in each row. When you rename it, return
the old name in `KindAliases()` until no old job is left. A changed argument type must still read the old JSON.

## J08: Connections

Each running job can hold a connection, and River holds a few itself. `MaxWorkers` of all queues together stays below the
pool of the worker. Pools of all processes together stay below 80% of `max_connections` (`docs/conventions/operations.md`). Work
that takes minutes goes to the queue `heavy`, so it cannot block a quick notice.

## J09: Schedules

Every worker registers the same `PeriodicJobs`. River elects a leader, and only the leader inserts. A new leader can miss or
repeat a tick near the change, so a scheduled worker catches up by itself and is idempotent.

## J10: What a user sees

`river_job` is operational: River cleans it, and its states are not ours. Progress and results live in a table of the module.

## J11: A dead run ends

**Why.** A killed worker leaves `status = 'running'`. The index that allows one running import per Company then blocks every
later import, and nobody can fix it on the screen.

A schedule sets `failed` on each `pending` or `running` run without progress within its limit. Each chunk updates `updated_at`
and has `WHERE status = 'running'`. No row means that the run was ended: the job returns `river.JobCancel`.

## J12: Timeouts

`JobTimeout` is 2 minutes in our config. A longer job sets `Timeout(*river.Job[T]) time.Duration` on its worker, well above the
normal time. The timeout only cancels `ctx`. Code that ignores `ctx` keeps its place.
