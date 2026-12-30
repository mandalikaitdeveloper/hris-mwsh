# Anti-Patterns (and What to Do Instead)

Many habits from object-oriented frameworks look tidy but hide errors in Go. Use this list when you write or review code.

| Anti-pattern | Why it hurts | Do this | Rule |
|---|---|---|---|
| `type DivisionRepository interface` with one implementation | One more jump for the reader, no second variant | Unexported functions with `tx` | A07, A05 |
| Mock of the database | The test passes while the SQL is wrong | `testkit.NewDB(t)` | T04 |
| Pool, client, or cache in a package variable | Hidden dependency, shared between tests | Constructor in `internal/app` | A06 |
| `emit_interface` in `sqlc` | A `Querier` that only a mock would use | Off | A07 |
| Repository that takes the pool | Reads Company data without the Company; the table looks empty | `tx` from `db.InCompany` | D16 |
| `if err != nil { return ErrNotFound }` | A lost connection looks like a missing record | Map only `pgx.ErrNoRows` | E02 |
| `err == ErrNotFound` | Fails as soon as somebody wraps the error | `errors.Is` | G06 |
| `SELECT` to check, then `INSERT` | Another request writes in between | Insert, map the constraint | E03 |
| Read the status, decide in Go, write later | Two persons both pass the check | One conditional `UPDATE`, or `FOR UPDATE` | D12, D14 |
| Read the balance, compute, write | A parallel change is lost | `amount = amount + @delta` with a condition | D08 |
| Rule checked only in the service | Parallel requests both pass | `UNIQUE` or `CHECK`, mapped to an error | D13 |
| `company_id` from the body or the path | Any person reaches another Company | `a.CompanyID` | S09 |
| Employee id in a `/me/*` input | A colleague's data | `a.Self()` | S05 |
| `X-Company-Id` read in a handler | The value is a claim | The route group checked it | S09 |
| One route for both audiences with an `if` | A forgotten branch opens HR data to a phone session | Two operations, two DTOs, one service | S20 |
| Business rule in a web server | A native app does not have it | The API decides | H06 |
| Answer with a row of `internal/store` | New columns leak | DTO | H04 |
| DTO shared by `/hr` and `/me` | A new HR field appears on every phone | One DTO per area | H04 |
| Types named `DTO` or `Input` | Huma stops at the start: duplicate schema name | `DivisionDTO` | H04 |
| Mail or HTTP call inside a transaction | Locks stay held while the other side sleeps | Job through `InsertTx` | D03, J02 |
| `go func()` for required work | Lost at a deploy, its error is invisible | Job | C03 |
| Job insert after the commit | Lost when the process dies in between | `InsertTx` | J02, C07 |
| Query in a `for` loop, also behind a helper | 101 statements for 100 rows | `= ANY(@ids)` | D09 |
| `fmt.Sprintf` for SQL | Injection | Named arguments | D04 |
| `float64` for an amount | `0.1 + 0.2` | `int64` | G04, D07 |
| Idempotency only in the browser | A retry or a second device posts twice | Key stored with the effect | S11 |
| Client time or place as a fact | A phone can send anything | Server time decides; the rest is a claim | S10 |
| `UPDATE` of a posted entry | History changes without a trace | Reversal entry | S13 |
| `deleted_at` without partial indexes and a job | Dead rows slow every query | Full soft-delete set, or hard delete | D11 |
| Name or salary in the audit entry | It survives the deletion | Field names only | S28 |
| `context.Background()` in a service | The query runs on after the client left | The `ctx` of the caller | C07 |
| `ctx` stored in a struct | It belongs to another request | First parameter | C07 |
| `utils.go` | Grows without an owner | A named function in the file that uses it | A01 |
| Bool parameter | `list(ctx, true)` | Named type or two functions | G09 |
| `nolint` without a reason | The problem stays | Fix it, or explain | G05 |
| `ENUM` for a status | No index condition under the policy, and a value can never go away | `TEXT` with a named `CHECK` | D07, D20 |
| `CURRENT_DATE`, `time.Local`, `Truncate(24h)` | The day of the server, not of the workplace | `localtime.DateIn` with a zone from data | D18 |
| `UPDATE employees SET division_id` for a transfer from next month | The change is too early, and the past is lost | A row per period | D19 |
| A retry loop around a call | Multiplies the load when the system is already slow | One layer repeats | C08 |
