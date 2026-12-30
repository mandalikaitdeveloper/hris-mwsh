# Transactional Jobs (J02)

## The problem

A service suspends an employee, and a notice must go out. With a queue outside the database there are two ways, and both fail:

| Order | Failure |
|---|---|
| insert the job, then commit | the job runs before the commit, or the commit fails and the job runs for nothing |
| commit, then insert the job | the process stops in between: the change is there, and the job never exists |

## The solution

River's queue is a table in the same database. `InsertTx` writes the job row in the transaction of the change. PostgreSQL then
guarantees that both exist or neither does. The worker cannot see the row before the commit.

```go
err := db.InCompany(ctx, s.pool, a.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
	// 1. the change, 2. audit.Record, 3. the job
	_, err := s.queue.InsertTx(ctx, tx, SuspendNoticeArgs{CompanyID: a.CompanyID, EmployeeID: id}, nil)
	return err
})
```

So there is no table of messages to send, no program that copies them to a queue, and no gap between two stores. This is the reason why
ADR 0003 keeps jobs in PostgreSQL.

## What it does not solve

- **The job can still run twice.** A worker can die after the mail left and before River stored the end. J03 stays necessary.
- **The order is not fixed.** Two jobs of two changes can run in any order. The worker reads the current state instead of trusting the
  order.
- **The world can change before the job runs.** The employee can be active again. Check the state first.
- **An outside system has no transaction.** Give it a stable key, so that it can drop a double: `EmployeeSuspended(ctx, key, …)` in the
  `employee` example.

## Several jobs

`InsertManyTx` inserts a list in one statement. For one job per row of a large set, insert one job that reads the set in chunks: 10 000
rows in `river_job` help nobody.

## Tests

```go
rivertest.RequireInserted(t.Context(), t, riverpgxv5.New(f.App), employee.SuspendNoticeArgs{}, nil)
```

`RequireInserted` fails when no job or more than one job of the kind exists. After a refused change, assert that `river_job` is
empty. The
race test of the example shows one job after ten parallel calls (`../../backend-module/templates/06-tests.md`).
