# Cross-Module Work: Calls, Shared Transactions, Reactions

Rules: A02 (only through the service), A03 (direction, no cycle), D03 (transactions), J02 (jobs). `employee` and `division` are
examples.

## Call another module

The module that needs something gets the other service in its constructor. `internal/app` passes it.

```go
// internal/app/app.go: the order follows the dependencies
divisions := division.New(deps.Pool)
employees := employee.New(deps.Pool, queue, divisions, deps.Notifier)
```

Write the dependency into the package comment of `module.go`.

## Share a transaction

The owner offers a method that takes the transaction of the caller. The caller never touches the owner's repository.

```go
// division/service.go
// RequireActive locks an active division until the transaction of the caller ends, so nobody can delete it in
// between. Errors: ErrNotFound.
func (s *Service) RequireActive(ctx context.Context, tx pgx.Tx, companyID, id uuid.UUID) error {
	return lock(ctx, tx, companyID, id)
}
```

```go
// employee/service.go
err := db.InCompany(ctx, s.pool, a.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
	if err := s.divisions.RequireActive(ctx, tx, a.CompanyID, in.DivisionID); err != nil {
		return err
	}
	// insert, audit
})
```

- A method that opens its own transaction must not run inside another one: two connections, and no common rollback.
- Lock order: the referenced record of the other module first, then the own rows. Write another order into the module docs (D14).

## Errors of the other module

Return them unchanged. `toAPIError` of the calling module maps the ones that its form can cause, with its own text. An error that
nobody maps is a 500, and a test finds it.

## React to a change of another module

| Need | Mechanism |
|---|---|
| Must be true at the same moment | direct call in the same transaction |
| Must happen, but may happen later (mail, a summary, a sync) | a job through `InsertTx` (J02) |
| May be lost (a hint for an open screen) | `live.Notify` in the transaction (`live-updates`) |

The job row is the domain event of this system: it commits with the change, it has one receiver, and River repeats it. Several
receivers get
one job each. A broker or an event bus adds nothing for one process and one database. Add one when a second system must read the
events.

An upstream module never calls a downstream one only to start its side effect: that turns the direction around. It inserts a job of
its own, or `internal/app` passes a function that the upstream module declared.

## Two modules that need each other

First ask whether they are one module. Two tables that always change together have one owner. If not, move the shared rule into a third
module below both, or turn one direction into a job.
