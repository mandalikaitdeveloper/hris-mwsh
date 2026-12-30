# Rules S: Security

The code of the actor and the route groups is in `../platform-request.md`. Sessions are in `backend-auth`, keys in `rbac`, and
the review procedure in `backend-security-review`. `balance` and `employee` are examples.

## S01: Every operation declares and checks its access

```go
// routes.go
Extensions: map[string]any{"x-permission": permission.EmployeeSuspend},

// handlers_hr.go
act := actor.From(ctx)
if err := act.Require(permission.EmployeeSuspend); err != nil { // first check of the handler
	return nil, err
}
```

Two guards, on purpose:

1. **The route group** checks the session, the audience, the Company, and the declared key, before Huma reads the body. So a
   caller without the key gets 403 and learns nothing about the fields. An operation that declares nothing is closed.
2. **The handler** calls `Require` with the same constant. A reader and the check script see it, and a wrong group cannot open it.
   `actor.From` returns the zero actor when no guard ran, and the zero actor passes no check.

- Sub-routes have their own access: `/export`, `/imports`, `/{id}/<verb>` are the usual misses.
- `/me/*` has no key. The person and the Company come from the session (S05).
- A public operation (sign-in) is registered on `r.Public` with `"x-permission": "public"` and a comment that says why.
- An extra check that depends on the input, for example a sensitive column, is a second `Require` in the service.

## S02: Audit every mutation

`audit.Record(ctx, tx, …)` in the transaction of the change: both commit, or neither does. Reads are not audited, except where
the owner decides so for specific personal data. Pattern: `../audit-log.md`.

## S03: Logs hold no secrets and no personal values

Log ids, counts, codes, and the route pattern. Never a token, a password, a name, an identity number, a salary, a body, a path
with values, or a query string. A driver error can quote a value: log it only at the boundary, never in an answer. A secret has
its own type that hides itself in `%v`, `slog`, and JSON (`backend-auth` → `Secret`).

The request log carries the Account id and the Company id (`httpserver.SetCaller`), so "who opened this, and when" has an answer
after a leak
(`docs/conventions/privacy.md` §7). PostgreSQL logs too: its `DETAIL` line prints a whole failing row, with name and salary. The server
settings in `docs/conventions/operations.md` switch that off.

## S04: Secrets come from the environment

`internal/app/config.go` reads them. `.env.example` lists the names without values. A parse error of a URL quotes the URL with its
password, so the code returns its own text.

## S05: The person comes from the session

```go
func (s *Service) Profile(ctx context.Context, a actor.Actor) (ProfileDTO, error) {
	id, err := a.Self() // never an id from the request
	// …
}
```

- A `/me/*` operation has no employee id in its input. When it takes the id of another record (a request, a document), the
  query has `AND employee_id = @self`, and a colleague's record is 404.
- **The Company of a `/me/*` call comes from the Employee of the session.** The API ignores `X-Company-Id` there.
- In `/hr/*`, a key says "may edit employees". When only some rows are meant, the service checks the scope and answers 404, so the
  answer does not confirm the id.

## S06: Body limits

Huma limits a JSON body to 1 MiB and its read time to 5 seconds. **It gives a multipart operation no limit**, so set `MaxBodyBytes`
there; the contract test fails without it. `httpserver` adds a ceiling of 25 MiB for everything.

## S07: No CORS

The web servers call the API server to server, and native apps have no CORS. So the API sends no CORS header.

## S08: Supply chain

`govulncheck` reports only vulnerable code that we call. Update the module, or stop using the function. Do not wait for the release.

## Fraud and integrity (S09–S19)

HRIS holds the status, balances, and personal data of employees of several Companies. An HR person, an employee, or somebody of
another Company can try to read or change them. Each rule below closes one way. Every module README lists its own abuse cases,
and T11 turns each one into a test.

## S09: Company isolation

**Why.** An HR person of Company B changes the id in a request to an employee of Company A. Or a service forgets one check and
links a record of one Company to another.

Four layers, each one enough to stop the mistake of another:

1. The route group: `X-Company-Id` is a claim. The Authenticator checks that the Account may work there, else 404.
2. The query: `WHERE company_id = @company_id`, with the Company of the actor.
3. The schema: `FOREIGN KEY (company_id, division_id) REFERENCES divisions (company_id, id)`. The parent has `UNIQUE (company_id, id)`.
4. The policy (D16).

A Group operation (`/hr/group/*`) has no Company in the actor. Its body names the Companies. The service checks each one against the
rights of the actor and runs one `db.InCompany` per Company. It never compares their employees (ADR 0008).

**Test.** T10, with two Companies and similar data.

## S10: The server computes

**Why.** A client sends `"status": "approved"`, `"balance": 99`, or `"created_by"` of another person.

The input type has no such field, so Huma answers 422. The service reads the rest from the database. The same holds for claims of
a phone: its time, place, and photo are data to check, never the decision (ADR 0005).

**Test.** A body with the extra field → 422, and nothing changes.

## S11: Idempotency keys

**Why.** The network drops the answer. The browser or the phone sends the request again, and the balance changes twice.

```go
out, err = idempotency.Run(ctx, tx, a, key, "balance.post", in, func() (EntryDTO, error) {
	return record(ctx, tx, a, "balance.post", params) // effect, entry, audit
})
```

- The handler takes `Key uuid.UUID` from the header `Idempotency-Key` with `required:"true"`.
- The scope is the Account and the key. The hash covers the operation, the Company, and the body. So a key never replays
  another operation, Company, or person.
- A second request waits up to 1 second for the first one, then gets `idempotency_in_progress`.
- A failed effect rolls the key back, so the same key can try again.
- The answer DTO must survive a JSON round trip. Rows live 24 hours; a schedule deletes them.
- An outside effect is a job in the same transaction (J02).

### S11 exceptions

An operation may skip the header only with a row that the user approved in the module README. The row names the operation, the date,
the guard, and its tests.

| Guard | For example | Why no header | Tests |
|---|---|---|---|
| State guard | suspend, approve, reverse | the change cannot repeat: the conditional `UPDATE` or a unique row refuses it | a repeat gets the 409 and changes nothing; 10 parallel calls give one change and one job |
| Dedupe row on the server | a public request for a password reset | a public caller has no Account for the key | a repeat in the window sends no second message |

An operation that adds to a balance or posts a document never gets an exception.

**Test.** T08.

## S12: Limits of amounts

`minimum` and `maximum` in the DTO keep every sum far below the end of `int64`. An amount in an answer also stays within ±(2^53 − 1),
because JavaScript rounds a larger JSON number without an error. The table has the `CHECK`. When a formula can still
grow, check before you multiply and return an error: Go wraps silently. PostgreSQL raises an error for a `BIGINT` overflow.

**Test.** 0, negative, the maximum, and one above the maximum.

## S13: Posted records never change

**Why.** Somebody edits an old entry to hide a mistake or to gain a balance, and no trace is left.

- `hris_app` has no `UPDATE` and no `DELETE` on the table. No operation offers them.
- A correction is a new entry with the opposite amount and `reverses_id`. `UNIQUE (company_id, reverses_id)` allows one.
- `posted_at` has a default of the database and is not in the input.
- A closed period: the insert locks the period row (`FOR SHARE`) and refuses a closed one.

**Test.** The grants refuse `UPDATE` and `DELETE`; 10 parallel reversals restore the balance once.

## S14: Separation of duties

- A sensitive action has its own key, not the `write` key, and a required reason.
- The service refuses an approval by the person who asked. A `CHECK (approved_by <> requested_by)` backs it.
- HR persons are employees too. An action on the own record (own salary, own balance, own attendance) is refused in `/hr/*` when the
  design does not allow it. Ask this question in each design.
- An actor grants only rights that it holds, and never changes its own.
- The audit entry holds the status before and after and the reason code (S28).

## S15: Rate limits

Count per Account and per client address in Redis with `ratelimit.Limiter`. An IPv6 client owns a whole /64, so `ClientBucket` counts
that. Sign-in fails closed when Redis is down; a read can go on. An unknown Account and a wrong password give the same answer after the
same work.

The API sees the address of the web server. It trusts the client address header only together with the secret of that web server
(ADR 0010). A later native client connects directly, so its address comes from our own proxy.

## S16: External callbacks

No provider calls HRIS today. When one does:

- Take the raw body (`RawBody []byte`): the signature covers the exact bytes. Compare with `hmac.Equal`.
- Refuse a time outside 5 minutes. Store the event id with a unique constraint; a repeat is 200 without an effect.
- Plan a job. The job reads the state from the provider and changes our record with a conditional `UPDATE`.

## S17: Append-only audit log

Grants, not code, protect it: `GRANT SELECT, INSERT ON audit_logs TO hris_app`. A purge after the retention period runs as a
function of
the owner role; design it when the owner sets the period.

## S18 and S19: Exports and uploads

`export-csv` and `file-upload` own the patterns. An export takes personal data out of the system, and an upload brings foreign bytes
in. Both have their own checks in the review list.

## S20: One audience per route group

**Why.** One person has two sessions: as HR staff in `hr-web`, as employee in `employee-web`. The phone session is long and lies
on a lost
phone. It must not open the data of all employees.

- The session row stores its audience: `hr` or `employee`. The Authenticator reads the session **with** the wanted audience, and the
  route group compares again.
- `/hr/*` with an `employee` token → 401. `/me/*` with an `hr` token → 401. Also for the same Account, also with every key.
- A later native app uses the audience `employee`. It calls `/me/*` directly with the Bearer token.

**Test.** Both directions, for every operation (T02).

## S21: No request to a user's URL

A webhook URL or an image URL can point to `169.254.169.254` or to an internal host. Allow `https` and named hosts only. Resolve the
host, refuse private, loopback, and link-local addresses, connect to the checked address, and follow no redirect.

## S22: Bounded cost

| Limit | Value | Where |
|---|---|---|
| Wait for a connection | 3 s, then 503 | `platform/db` |
| Statement | 10 s, list 5 s | `platform/db` |
| Idle in a transaction | 15 s | `platform/db` |
| Request | 30 s; the answer must be read within 40 s | `platform/httpserver` |
| Page | 100 rows | `pagination` and the DTO tag |
| Lists, texts, and search texts | per field | DTO tags |
| Pool | `DB_MAX_CONNS`, default 10 per process | config |

A job that needs more time runs `SET LOCAL statement_timeout` in its own transaction.

## S23: Answers of other systems

Decode into a struct, limit the size with `io.LimitReader`, check the values, and compare them with our record before a status or an
amount changes.

## S24: Known surface

`internal/app` switches off the routes of Huma for the document, the docs page, and the schemas. `cmd/openapi` writes the file
instead. Only `/health` and `/health/ready` are outside the contract. River UI is not deployed without a decision.

## S25: Credentials

Argon2id with the parameters in `backend-auth`, at most a few at once. Tokens are 256 random bits, stored as SHA-256. A password change
or a suspension ends the sessions in the same transaction.

## S26: No injection into logs, headers, redirects

`slog.String("reason", value)` escapes line breaks in both handlers. A value in the message does not. `net/http` refuses CR and LF in a
header value; do not build headers from user text anyway.

## S27: One key, one task

The options endpoint calls `act.RequireReference(permission.RefDivision)` and answers `id`, `label`, and `hint` of active rows.
The save
loads the chosen id again in the transaction. Pattern and tests: `rbac`.

## S28: Audit rows without personal values

An audit row outlives the record. A name in it survives the deletion that we promise. Store `Changed: []string{"full_name"}`, a status
before and after, a reason code, and counts. Never a name, a number, an amount of salary, a location, or free text of a user.

## S29: Specific personal data

**Why.** A salary column in the employee list sends the pay of 10 000 people to every person with the read key, and into every
export of
that list.

- Its own operation, for example `GET /hr/employees/{id}/bank-account`, with its own key. The list and the detail do not mention
  the value, at
  most `has_bank_account`.
- A masked form (`•••• 1234`) is a field that the server makes. The client never masks a full value.
- An exact search ("does this NIK exist?") is an operation with a body, never a query parameter.
- Whether the column is encrypted is ADR 0016, and whether each read is recorded is ADR 0017. Both wait for the owner. Until then,
  do not store
  such a value.

## S30: Security events

A sign-in that fails, a lock, a 401 for a known session, a 403, and a 429 leave a line with the outcome and ids. The request log
covers 401, 403,
and 429. The sign-in adds its own line: audience, outcome code, Account id when it exists, and the client bucket. Never the typed
name: people
type their password into that field.

## S31: Background reads

**Why.** An open form asks every 60 seconds whether its record changed. Without a mark, each question counts as activity, and the
session on an empty
desk never ends.

The idle time and the end of the session still apply to the marked read: it gets 401 like every other one. A client that sets the
mark wrongly shortens only its own
session. Code: `../platform-request.md` and `backend-auth`.

**Test.** A marked `GET` and a stream leave `last_seen_at`; a normal read moves it; a marked `POST` counts as activity.

## Other checks for the review

- A worker checks the rights and the state again: the arguments can be old.
- A Redis key is built from checked ids, never from raw input.
- A new column with personal data has a row in the `Personal data` table of the module README (`docs/conventions/privacy.md`).
