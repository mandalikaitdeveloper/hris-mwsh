---
name: backend-jobs
description: 'Background jobs with River on PostgreSQL: worker program, jobs.go, InsertTx, retries, idempotency, schedules, retention, long imports and exports. Use when work runs outside the request: "queue", "worker", "cron", "jalankan tiap malam", "import besar", "kirim email".'
---

# Background Jobs (River)

River stores jobs in PostgreSQL, and `cmd/worker` runs them (ADR 0003, planned). Rules: J01–J12
(`../backend-dev-flow/references/rules/jobs.md`). The code of the references was compiled and tested on 2026-12-30 with River 0.51.3.

| Reference | Read when |
|---|---|
| `references/setup.md` | First job of the project: tables, `platform/jobs`, `cmd/worker` |
| `references/transactional-jobs.md` | A data change must cause a job (most cases) |
| `references/module-jobs.md` | You add a job to a module: arguments, worker, registration, tests |
| `references/schedules.md` | Work on a timetable: retention, clean-up, dead runs |
| `references/long-running.md` | Imports, large exports, anything with progress or chunks |

## Decide

```
Must the work finish before the answer?            → do it in the request (service call)
Does a data change of this request cause it?       → InsertTx in the same transaction (J02)
No data change belongs to it?                      → Insert
Does it run on a timetable?                        → PeriodicJob (J09)
Must a person see the progress?                    → a run table and a job (J10)
```

## Add a job: steps

1. **Service method first.** The work is an exported method of the owner module, safe to repeat (J03). Test it like any other (T01).
2. **`jobs.go`** of the module: argument type with ids and `Kind()`, worker with one service call, `AddWorkers` (J04–J07).
3. **Register** `AddWorkers` in `internal/app/jobs.go`.
4. **Insert** from a service method, never from a handler, with `InsertTx`.
5. **Check again in the worker.** The arguments can be old: read the record, its status, and the rights of the person who started it.
6. **Verify:** the tests, then run the worker against the development database and watch one job. Start it in the background and
   stop it
   after the check: it is a program that does not end.

## Checklist

- [ ] Kind `<module>.<job>`; one argument type per kind (J07).
- [ ] Arguments hold ids and the Company id. No name, no secret, no file (J04, S28).
- [ ] The worker calls one service method. Running it twice is safe (J03, J06).
- [ ] A permanent failure returns `river.JobCancel(err)`; a temporary one returns the error (J05).
- [ ] The change and `InsertTx` share a transaction (J02). A test shows no job after a rollback.
- [ ] Company data goes through `db.InCompany` with the Company of the arguments (D16).
- [ ] The job ends within the timeout, or sets its own; the code respects `ctx` (J12).
- [ ] What a user sees is in a table of the module (J10), and a schedule ends a dead run (J11).
- [ ] Slow jobs use the queue `heavy` (J08).
