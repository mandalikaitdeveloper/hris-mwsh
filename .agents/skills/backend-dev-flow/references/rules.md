# Backend SOP: Rule Index

This is the binding rule catalog for `apps/api` (planned). Every rule has an ID. Skills, plans, and reviews cite the ID
(for example "violates D04").

- **MUST** / **MUST NOT**: hard rule. A violation is a Critical review finding.
- **SHOULD** / **SHOULD NOT**: default. Deviate only with a code comment that gives the reason.
- **Enforced by**: `compiler`, `lint` (`golangci-lint`, config in `bootstrap.md`), `test`, `rules` (the script
  `check-backend-rules.ts`), `verify` (a step of `backend-verify`), or `review`. Prefer a rule that a tool enforces.

Read the detail file for the reason, the example, and the correct pattern.

## G: Go code (detail: `rules/go-code.md`)

| ID | Rule | Enforced by |
|---|---|---|
| G01 | MUST NOT use `panic`, `log.Fatal`, `os.Exit`, a type assertion without `ok`, or an index that can miss, outside `main` and tests. A request with bad data gets an error, never a panic | lint + rules + review (index, nil map or pointer) |
| G02 | MUST NOT import `unsafe` or use cgo | lint (`depguard`) |
| G03 | MUST NOT print with `fmt.Print*`, `print`, or `log`; use `log/slog` with key and value | lint + rules |
| G04 | MUST NOT convert an integer to a smaller or differently signed type without a range check. MUST NOT use `float64` for money, a balance, or a rate | lint (`gosec` G115) + review (floats) |
| G05 | MUST NOT silence a lint without its name and a reason: `//nolint:gosec // why`. Never loosen `.golangci.yml` to get green | lint (`nolintlint`) + review |
| G06 | MUST NOT ignore an `error`. `_ =` needs a comment that says why. Wrap with `%w` once per layer, and compare with `errors.Is` or `errors.AsType`, never with `==` or the text | lint (`errcheck`, `errorlint`) + review |
| G07 | SHOULD pass small structs by value. Use a pointer only to change the value, to share one instance, or for "absent". Never copy a struct that holds a lock | lint (`govet` copylocks) + review |
| G08 | SHOULD accept what the function needs and return a concrete type. Clone a slice or map that crosses a boundary and is kept (`slices.Clone`) | review |
| G09 | MUST NOT use a boolean parameter to switch behavior; use a named type, a function value, or two functions | lint (`revive` flag-parameter) |
| G10 | MUST NOT use a dot import. A blank import needs a comment. No `init()` in our code | lint (`revive`) + rules (`init`) |
| G11 | SHOULD keep a function at 50 lines or less (lint fails above 60) and at 5 parameters or less, `ctx` and `tx` not counted (lint fails above 7 in total) | lint + review |
| G12 | MUST make illegal states hard to express: a status is `TEXT` with a named `CHECK` (D07), and a named string type in Go where code branches on it, a pointer only for real absence, an unexported field for a value that only the package may set | review |
| G13 | MUST format with `golangci-lint fmt` (`gofmt` and `gci`) | verify |
| G14 | MUST write comments in English that explain **why**. Each exported service method has a doc comment that names its errors | review |
| G15 | MUST justify a new module in the PR. The standard library comes first: `uuid`, `slices`, `maps`, `net/http`, `log/slog`. No `replace` to a fork, no untagged version without a reason | review + verify (`govulncheck`) |
| G16 | MUST keep a source file at 500 lines or less, tests and generated files not counted. Split it inside its module folder, by responsibility | rules |
| G17 | MUST NOT pass ids that can be swapped as neighbors. The fixed order is `ctx, tx, companyID, id`. Any other second id goes into a struct with named fields, as the `sqlc` parameter structs do | review |

## C: Context and concurrency (detail: `rules/go-code.md`)

| ID | Rule | Enforced by |
|---|---|---|
| C01 | MUST limit heavy work in a request: at most N parallel password hashes, image decodes, or exports, behind a semaphore that respects `ctx`. Longer work is a job | review |
| C02 | MUST NOT hold a `sync.Mutex` during a query, a network call, or a channel operation. Shared state in memory is rare; prefer PostgreSQL | review + test (`-race`) |
| C03 | MUST NOT start a goroutine for work that must succeed; use `InsertTx` (J02). Every other goroutine has an owner that waits for it and a way to end | rules (candidates) + review |
| C04 | MUST set a timeout on every outbound call: an `http.Client` with `Timeout`, or a `ctx` with a deadline. Never use `http.DefaultClient` | lint (`noctx`) + review |
| C05 | MUST bound every channel, queue, and fan-out. Never start one goroutine per row of an unknown number of rows | review |
| C06 | MUST bound a stream (SSE): a maximum life, a session check while it is open, a limit per session, and an end at shutdown (`live-updates`) | test + review |
| C07 | MUST pass the `ctx` of the caller to every call that waits, as the first parameter, and never store it in a struct. The client can leave at any line: a needed effect goes into the transaction, never after the commit. A 504 means "unknown result", not "failed" | lint (`revive`, `noctx`) + review |

| C08 | MUST retry at one layer only, at most 3 times, with a random pause, and only what is safe to repeat. `platform/db` repeats a deadlock, River a job, the web server a read. No `time.Sleep`, no loop around a call | rules (`time.Sleep`) + test (deadlock) + review |
| C09 | MUST keep the time limits in order: connection wait 3 s < list 5 s < statement 10 s < request 30 s < web server. A full pool answers 503 `unavailable` | test + review |

## A: Architecture (detail: `rules/architecture.md`)

| ID | Rule | Enforced by |
|---|---|---|
| A01 | MUST follow the module layout of ADR 0006. No `utils.go`, `helpers.go`, `common.go`, or `misc.go` | rules + review |
| A02 | MUST NOT use the tables, the repository, or the store of another module; call its exported service | compiler (`internal/store`, unexported names) + rules (a table with two writers) + review (a read of a foreign table) |
| A03 | MUST keep the direction: `platform` imports no module, a module never imports `internal/app`, and modules have no cycle | compiler (cycles) + test (`archtest`) + rules |
| A04 | MUST keep the layers: handler → service → repository. SQL only in `queries.sql` and `repository.go`. No `net/http` and no Huma in a service | test (`archtest`) + rules + review (handler logic) |
| A05 | MUST write a repository as unexported functions that take `ctx, tx pgx.Tx`, run one operation, and return rows or a business error | review |
| A06 | MUST wire dependencies only in `internal/app`, through constructors. No mutable package variable, no service locator, no container | rules + review |
| A07 | MUST NOT declare an interface with one implementation. The consumer declares an interface only for an external system that has a real and a fake variant | review |

## E: Errors (detail: `rules/architecture.md`, `errors.md`)

| ID | Rule | Enforced by |
|---|---|---|
| E01 | MUST declare the business errors of a module as `Err…` values or types in `errors.go`, and map them once with `toAPIError` | review |
| E02 | MUST NOT turn an unknown error into a business error. `toAPIError` ends with `apierror.From(err)`; what is left becomes a logged 500 | review |
| E03 | MUST let the constraint decide and map it by its name (`db.IsConstraint`). Never check with a `SELECT` and then insert | test + review |
| E04 | MUST NOT send an internal error text to the client. Log the cause once, at the boundary | test + review |
| E05 | MUST NOT log an error and also return it. `log.Fatal` belongs to `cmd/` only | lint + review |

## D: Data and SQL (detail: `rules/data.md`)

| ID | Rule | Enforced by |
|---|---|---|
| D01 | MUST write a reversible `goose` migration with one logical change. MUST NOT edit a merged migration. Only `cmd/migrate` runs migrations on a server, as its own deploy step | review (the up, down, up round trip in `backend-database`) |
| D02 | MUST index every foreign key and every column in `WHERE`, `JOIN`, or `ORDER BY` of a frequent query | test (schema test, foreign keys) + review |
| D03 | MUST wrap writes that belong together, with the audit entry and the job, in one transaction of `platform/db`. No external call while a transaction is open | review |
| D04 | MUST pass every value as an argument. Text that is added to a query is a constant of the repository | rules (candidates) + review |
| D05 | MUST take a dynamic sort column from the whitelist of the repository (`pagination.Column`), never from input | test + review |
| D06 | MUST commit the `sqlc` output that matches `queries.sql` and the migrations | verify (`sqlc diff`) |
| D07 | MUST use the types of the table in `data.md`: money and balances `BIGINT` and `int64`, time `TIMESTAMPTZ`, a calendar date `DATE` and `localtime.Date`, a status `TEXT` with a named `CHECK`, ids UUID v7 | rules + review |
| D08 | MUST change a counter or a balance in one SQL statement with its limit in the `WHERE`, never read, compute, and write | test (T07) + review |
| D09 | MUST NOT run a query inside a loop over rows (N+1); use `= ANY(@ids)` or `unnest` | test (T09) + review |
| D10 | MUST page a list inside `db.ListRead`, 20 rows by default and 100 at most. A `paged` list of `hr-web` is numbered, with `page` at most 1 000 (ADR 0028). Every other list is keyset (ADR 0004) | test + review |
| D11 | MUST choose a delete strategy per table: never, hard, or soft. Soft delete needs partial indexes, an archive table, and a retention job | review + test |
| D12 | MUST write a state change as one conditional `UPDATE` (Company, id, expected status), or as a locked check in one transaction (D14). No row → 409 `invalid_state`. Each edit sends the `version` that it read; an old one → 409 `stale_version` | test (T07) + review |
| D13 | MUST back every invariant with a named constraint as well as the service check: `CHECK`, `UNIQUE`, or a partial `UNIQUE` for "one open X per Y". A unique rule of Company data starts with `company_id` | test (T07, schema test) + review |
| D14 | MUST do check and act in one transaction, with the checked rows locked (`FOR UPDATE`) in a fixed order, or in one statement | test (T07) + review |
| D15 | MUST write a migration that works with the running release and the next one: add, fill, switch, and remove in a later release. Fill old rows with a job, in chunks. Starts with the first release | review |
| D16 | MUST protect each table with a `company_id` by row level security, enabled and forced, and reach it only through `db.InCompany` or `db.ListRead` (ADR 0009). The filter of S09 stays | test (schema test, policy test) |
| D17 | MUST start a migration of an existing table with `SET LOCAL lock_timeout = '5s'`. A `CONCURRENTLY` statement stands alone, without a transaction and without that limit | rules |
| D18 | MUST compute a business day from the instant and a zone that comes from data, only through `platform/localtime`. No zone name in the code outside `platform/geozone` (the closed list of ADR 0014), no `CURRENT_DATE`, no day from `now()` | rules + test (T14) |
| D19 | MUST store a fact that changes on a date (assignment, status, salary) as rows with `valid_from` and `valid_to`, with `WITHOUT OVERLAPS` in the unique constraint. MUST NOT overwrite a period that a posted result used | test + review |
| D20 | MUST filter and sort a large Company table with operators that work under a policy: `=`, `<`, `>`, `^@` on text, numbers, times, and UUIDs. An ENUM, an array, a range, `numeric`, `LIKE`, and `ILIKE` never become an index condition | test (schema test) + rules (candidates) + review |
| D21 | MUST name for an append-only table that grows with time: rows per year, retention, indexes, and the future partition key. Partition only at the trigger of `large-tables.md` | review + test (partition grants) |

## H: HTTP and API contract (detail: `rules/api.md`)

| ID | Rule | Enforced by |
|---|---|---|
| H01 | MUST register each operation with `huma.Register` in `routes.go`, with `OperationID`, `Tags`, `Summary`, and every error status in `Errors` | rules + review |
| H02 | MUST limit every input field with tags: length, range, pattern, `maxItems`. Unknown fields stay refused; never set `additionalProperties:"true"` or `SkipValidateBody` | test + review |
| H03 | MUST take path, query, and header values through the typed input struct. Never read the raw request in a handler | review |
| H04 | MUST return a DTO of `dto.go`, never a row of `internal/store`. DTO names are unique in the whole API | compiler (row types) + test (start of the app: duplicate names) |
| H05 | MUST use the status codes and `ErrorBody` codes of `api.md`. Each code is a constant of `apierror/codes.go`, also a code of a module, and the contract lists all of them as an `enum` | test (contract test) + rules |
| H06 | MUST NOT break the contract without telling the user and updating both web apps in the same change. After the first native release, a change of `/me/*` is additive only | verify (`web`) + review |
| H07 | MUST commit the regenerated `openapi.json` with the change that caused it | verify (`openapi`) |
| H08 | MUST document the access of each operation as `x-permission`: the key, `"session"` for `/me/*`, or `"public"`. An options endpoint has `x-reference`. The value equals the check in the handler | rules + test (contract test) |

| H09 | MUST answer a bulk action with one result per sent id, in the sent order, with status 200 and at most 100 ids. A refused row does not stop the others; a technical error rolls back all | test + review |

## S: Security (detail: `rules/security.md`)

| ID | Rule | Enforced by |
|---|---|---|
| S01 | MUST declare one access per operation, and call `act.Require(key)` as the first check of every `/hr/*` handler. An operation without a declared access is closed. A `/me/*` operation needs a session only and reaches only the own rows (S05). A public operation says why in a comment | rules + test (401, 403) |
| S02 | MUST write an audit entry for every mutation, in the same transaction | test + review |
| S03 | MUST NOT log a secret, a token, a personal value, a path with values, a query string, or a body | review |
| S04 | MUST read secrets from the environment only; never commit one. A config error names the variable, never its value | review |
| S05 | MUST take the person of a `/me/*` operation from the session (`act.Self()`), and check the owner of a row when the key alone is not enough. Out of scope → 404 | test + review |
| S06 | MUST keep the body limits: 1 MiB for JSON, an explicit `MaxBodyBytes` for every multipart operation | test (contract test) + review |
| S07 | MUST NOT enable CORS. Browsers never call the API; a new caller needs an explicit origin list and a decision | review |
| S08 | MUST pass `govulncheck` when dependencies change | verify |
| S09 | MUST scope every Company table and query to the checked Company: `company_id NOT NULL`, composite foreign keys `(company_id, <ref>_id)`, and `WHERE company_id = @company_id`. The Company comes from the actor, never from the body or path. Another Company → 404 | test (T10) + review |
| S10 | MUST compute on the server: status, money, balances, totals, owner, `company_id`, `created_by`, and times. A request holds choices, amounts, and user text only | test + review |
| S11 | MUST require an `Idempotency-Key` header on every POST that moves money or a balance, posts a document, or sends something outside. The key, the effect, and the answer share one transaction. Same key and body → the first answer; other body → 422 `idempotency_key_reused`; still running → 409 `idempotency_in_progress`. An exception needs an approved row (security.md → S11 exceptions) | test (T08) + review |
| S12 | MUST enforce the limits of amounts: a range in the DTO within ±9 007 199 254 740 991, a `CHECK` in the table, no silent overflow, no float | test + review |
| S13 | MUST NOT update or delete a posted record. A correction is a new entry that names the original. The server sets `posted_at`; a closed period accepts no entry | test (grants) + review |
| S14 | MUST guard a sensitive action with its own key and a reason. An actor cannot approve the own request, change the own rights, or grant a right that it does not hold | test + review |
| S15 | MUST rate limit sign-in, password reset, export, options endpoints, and every operation that sends a message, per Account and per client address (IPv6 by /64). An answer never tells whether an Account exists | test + review |
| S16 | MUST verify an external callback: HMAC with a constant-time compare, a time window of at most 5 minutes, a unique event id, and the state read again from the provider | test + review |
| S17 | MUST keep the audit log append-only: `hris_app` has `SELECT` and `INSERT` only | test (grants) |
| S18 | MUST protect an export: its own key, a row cap or a job, an audit entry, and escaped formula cells (`export-csv`) | test + review |
| S19 | MUST check an upload by its bytes, its size, and its pixel count, store it privately under a random key, and serve it as an attachment through a short-lived URL (`file-upload`) | test + review |
| S20 | MUST keep one audience per route group: `/hr/*` accepts only a session of audience `hr`, `/me/*` only `employee`. The other one is 401, in both directions, also for the same Account. Never read the audience from the request | test (401 both ways) + review |
| S21 | MUST NOT fetch a URL from a user, a setting, or a job payload without a host allowlist, a check of the resolved address, and no redirects | test + review |
| S22 | MUST bound the cost of each request: `statement_timeout`, pool size, the 30 s request timeout, page size, array and text limits, a bounded search | test + review |
| S23 | MUST treat the answer of another system as untrusted: typed decode, size limit, timeout, and a check against our own data before it changes a status or an amount | review |
| S24 | MUST NOT serve a debug, docs, or schema route. Every route is in `openapi.json`, except the two health probes | test + review |
| S25 | MUST store passwords with Argon2id and tokens as SHA-256 hashes. A session can be revoked at once; a password change ends the other sessions | test + review |
| S26 | MUST pass user values to `slog` as attributes, never in the message. No CR or LF in a header value, and no redirect to a user value | lint (`sloglint`) + review |
| S27 | MUST let one key finish one task. A choice from another module comes from an options endpoint with `id`, `label`, and `hint`; the save checks the id again (`rbac`) | test + review |
| S28 | MUST NOT store a personal value in an audit row or a job payload: only ids, field names, status names, and the outcome | test + review |

| S29 | MUST return specific personal data (salary, bank account, identity number, health) only from an operation of its own with its own key, never in a list, an options answer, or an error. Storage and the log of reads follow ADR 0016 and 0017 | test + review |
| S30 | MUST log each sign-in attempt and each refused access with the outcome, the Account id when it is known, and the request id. No typed name, no token | review |
| S31 | MUST NOT extend the idle time of a session for a read that no person asked for: `X-Background-Read: true` on a `GET`, and each stream. The sign-in and the session answers hold `expires_at` and `idle_ends_at` (ADR 0019) | test |

`rules/owasp.md` maps the OWASP lists to these rules. Every security review reports each item.

## J: Background jobs (detail: `rules/jobs.md`)

| ID | Rule | Enforced by |
|---|---|---|
| J01 | MUST run jobs in `cmd/worker` only. The API process inserts and never works | review |
| J02 | MUST insert a job caused by a data change with `InsertTx` in the transaction of that change | test + review |
| J03 | MUST make every worker idempotent: River can run a job more than once | test + review |
| J04 | MUST put ids and small parameters into the arguments, with the Company id. The worker reads the current data | review |
| J05 | MUST let River own the retry. A permanent failure returns `river.JobCancel(err)`; a temporary one returns the error | test + review |
| J06 | MUST keep `Work` thin: one service call, then the choice between cancel and retry | review |
| J07 | MUST name a kind `<module>.<job>` and keep one argument type per kind. A rename keeps the old name in `KindAliases` | review |
| J08 | MUST keep the sum of `MaxWorkers` below the pool size of the worker, and all pools below `max_connections`. Slow jobs get their own queue | review |
| J09 | MUST register schedules as `PeriodicJobs`. River's leader inserts each tick once; the worker is idempotent anyway | review |
| J10 | MUST store progress and results that a user sees in a table of the module, never read them from `river_job` | review |
| J11 | MUST end a stored run that shows no progress within its limit, through a schedule. Each chunk writes only while the status is `running` | test |
| J12 | MUST set a job timeout, and a longer one through `Timeout` of the worker. The code respects `ctx`, or a hung job holds its place | review |

## T: Tests (detail: `rules/testing.md`)

| ID | Rule | Enforced by |
|---|---|---|
| T01 | MUST test every exported service method: success, every error that it names, and the audit entry | review |
| T02 | MUST have an HTTP test per operation: success, 401 without a session, 401 with the other audience, 403 without the key, and the main 4xx. A `/me/*` operation tests own-row scope instead of 403 | review |
| T03 | MUST start a bug fix with a test that fails for the bug | review |
| T04 | MUST use real PostgreSQL through `testkit`. MUST NOT mock the database. Fakes stand only for systems outside | review |
| T05 | MUST NOT use `t.Skip`, delete an assertion, or loosen a lint to get green. A missing service fails the test | review |
| T06 | MUST name a test as a behavior sentence and keep it independent of order and of other tests | review |
| T07 | MUST test races for every operation that changes a status, a balance, or money: at least 10 parallel calls, one success, the invariant read from the database | review |
| T08 | MUST test idempotency for every S11 operation: a repeat, another body, 10 parallel calls with one key, and a failed first call | review |
| T09 | MUST compare the statement count of each list and detail for 1 and 20 rows (`testkit.CountStatements`) | review |
| T10 | MUST test Company isolation for every operation on Company data: read, change, delete, list. Test the policy apart from the filter | review |
| T11 | MUST turn each row of the Abuse cases table of the module README into a test | review |
| T12 | MUST keep k6 in two tiers and run it only after the user says yes (`docs/testing/k6.md`) | review |
| T13 | MUST fuzz a cursor, a parser, and a decoder (`func Fuzz…`). A calculation that a person can dispute has golden cases that the owner approved (`docs/conventions/testing-policy.md`) | review |
| T14 | MUST test a rule about a day at its edges: one minute before and after local midnight in two zones, a shift over midnight, the last day of a month, and the first and last day of a period | review |
