# Rules G and C: Go Code, Context, Dependencies

`.golangci.yml` (`../bootstrap.md`) enforces most of these. When the linter rejects code, fix the code.

## G01: No panic for bad data

```go
// ❌ each line stops the request with a 500 and no useful answer
id := input["id"].(string)
first := rows[0]
name := *employee.Nickname

// ✅
id, ok := input["id"].(string)
if !ok {
	return ErrInvalidID
}
```

The server recovers a panic, answers 500, and logs the place. That is a safety net, not a way to report an error. A nil map
write, an index, and a nil pointer are panics that no linter finds: check the length or the pointer first. Huma panics when
the registration is wrong. That happens at the start, and the contract test finds it.

## G02: No `unsafe`, no cgo

Nothing in an HTTP API needs them. Build with `CGO_ENABLED=0`. The race detector is the exception, for tests only.

## G03: Structured logs

```go
slog.InfoContext(ctx, "import finished", "request_id", apierror.RequestID(ctx), "import_id", id, "rows", count)
```

The message is constant. Values are attributes, so a search works and a value cannot forge a line (S26).

## G04: Integer conversions

`int32(n)` cuts silently. Choose a type that needs no conversion: `int64` for amounts, `int` for a page size, `int32` for a
version that PostgreSQL stores as `INTEGER`. Otherwise check the range first and return an error. An amount is never a
`float64`: `0.1 + 0.2` is not `0.3`.

## G05: Silencing a lint

`//nolint:gosec // the name comes from our own constant`. The linter fails without the name or the reason, and it reports a
`nolint` that is no longer needed.

## G06: Errors

```go
if err != nil {
	return store.Division{}, fmt.Errorf("get division: %w", err)
}
```

- Add what this layer knows: the operation, not "failed to" or "error". Do not add a personal value (S03).
- `errors.Is(err, ErrNotFound)` for a value. `errors.AsType[*pgconn.PgError](err)` for a type.
- `errors.Join` when a loop must finish and report all failures.
- `defer func() { _ = conn.Close(ctx) }() // the process ends` is fine with its reason.
- Shadowing: `err :=` inside a closure or block hides the outer `err`. Return it, or assign with `=`.

## G07 and G08: Values, pointers, slices

- A DTO, a row, and an actor are values. A service is a pointer, because one instance is shared.
- A pointer field in a DTO means "can be absent": JSON `null`. Do not use it to save a copy.
- A slice shares its array. `append(shared, x)` can write into the slice of the caller. Clone it, or cap it:
  `append(list[:len(list):len(list)], x)`.
- A nil slice becomes `null` in JSON. Return `make([]T, 0)` for a list.

## G09: No boolean switches

`list(ctx, true)` tells the reader nothing. Pass a named constant type, or a function: the route groups pass `noCompany`
or `claimedCompany` (`../platform-request.md`).

## G10: Imports

Three blocks: standard library, other modules, `hris/api`. `gci` sorts them. `init()` runs in an order that nobody sees; use
a constructor.

## G11: Small functions

A long service method mixes validation, rules, and writes. Move one step into an unexported function with a name that says
what it decides. More than five inputs: use a struct.

## G12: States

A status is `TEXT` with a named `CHECK` (D07). Where Go code branches on it, declare `type Status string` with its constants in the
module and convert the row value once. Put the allowed moves into one function or into
the `WHERE` of the `UPDATE` (D12), never into the handler. `exhaustive` reports a `switch` that forgets a value.

## G14: Comments

Say why: a rule of the business, a limit of a library, an order of locks. The doc comment of an exported service method
ends with `Errors: ErrNotFound, ErrStaleVersion.` The package comment in `module.go` says what the module owns and depends on.

## G15: Dependencies

`../dependencies.md` holds the steps. Ask first: does the standard library do it? Go 1.27 has `uuid` with `NewV7`, and `pgx` and
Huma read its type directly.

## G16: File size

A file above 500 lines has more than one responsibility. Split it by topic inside the module folder (A01).

## G17: Ids side by side

`transfer(ctx, employee, division)` compiles with the two ids swapped. The fixed pair `companyID, id` is known to every
reader. For anything else use a struct with names: `store.InsertEmployeeParams{CompanyID: …, DivisionID: …}`.

## C01: Heavy work

Go runs CPU work beside other requests, but memory and cores are finite. One Argon2id hash takes 64 MiB. A buffered channel
is the semaphore, and the wait ends with the request:

```go
select {
case p.slots <- struct{}{}:
	defer func() { <-p.slots }()
case <-ctx.Done():
	return ctx.Err()
}
```

## C02: Locks in memory

Copy the data under the lock, unlock, then do the slow part. The race detector runs in the full gate (`go test -race`).

## C03: Goroutines

```go
// ❌ nobody waits, nobody sees the error, a deploy kills it
go s.notifier.EmployeeSuspended(ctx, id, id)

// ✅ required work is a job in the transaction (J02)
s.queue.InsertTx(ctx, tx, SuspendNoticeArgs{CompanyID: a.CompanyID, EmployeeID: id}, nil)
```

For parallel reads inside one request use `sync.WaitGroup.Go` or `errgroup`, wait before you return, and set a limit. A
transaction is not safe for parallel use: one `pgx.Tx`, one goroutine.

## C04: Timeouts

An `http.Client` without `Timeout` waits for ever. `ctx` of a request ends after 30 seconds, but a job has its own, longer
limit. So each client sets its own timeout, shorter than both.

## C05: Bounded work

`make(chan T, n)` gives back pressure. A fan-out over ids reads them in chunks or, better, sends one SQL statement (D09).

## C06: Streams

`http.Server.Shutdown` waits for every open answer, so one stream without an end blocks a deploy. The pattern is in
`live-updates` → `references/sse-backend.md`. The request timeout skips paths that end in `/events`.

## C07: Cancellation

**Why.** The user closes the tab, or the 30 seconds end. `ctx` is cancelled, and the next query fails.

```go
// ❌ the client leaves after the commit: the status changed, and the notice is never planned
err := db.InCompany(ctx, s.pool, a.CompanyID, suspend)
s.queue.Insert(ctx, args, nil)

// ✅ both are rows of one transaction
err := db.InCompany(ctx, s.pool, a.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
	// UPDATE, audit.Record, s.queue.InsertTx(ctx, tx, args, nil)
})
```

- The commit itself can be interrupted: the change can be stored while the client reads a 504. The screen shows an unknown
  result, and a repeat sends the same `Idempotency-Key` or `version`.
- `context.WithoutCancel(ctx)` is for a cleanup that must run after the end of the request. Give it a timeout.
- A context value carries request data only: the actor and the request id. Never a dependency or an option.

## C08: Retries

**Why.** The browser, the web server, the API, and the job each try three times: one slow query becomes 81.

| Failure | Who repeats |
|---|---|
| Deadlock or serialization failure (`40P01`, `40001`) | `db.run`, the whole transaction, 3 attempts. PostgreSQL rolled it back, so the function runs again from the start |
| A job that failed for now | River (J05) |
| A read that got 503 or no answer | the web server, once |
| A write that got no answer | the person, with the same `Idempotency-Key` or `version` |
| 4xx, 504 of a write | nobody |

The function of `db.InCompany` can run twice, so it holds no counter, no append to an outer slice, and no call outside. A deadlock
in the log
is a wrong lock order (D14): fix the order, do not raise the attempts.

## C09: Time limits in order

The inner limit ends first. Then the outer layer can still answer with a clear error, and no work goes on for a caller that left.

A request that finds no free connection within 3 seconds gets 503 `unavailable`: nothing happened, and a repeat is safe. Without
this limit
all requests of a busy morning wait for 30 seconds, and then all of them fail. The server also closes an answer that a client reads
too slowly. Values: S22. Pool sizes: `../../../backend-database/references/performance.md` → Pool.
