# Rules H: HTTP and API Contract

The contract flows one way: Go DTO → Huma → `apps/api/openapi.json` → `packages/api-client` → `packages/web-core` →
the web apps. What is missing in the document does not exist for a client. The facts about Huma below were checked in
the source of v2.41.0 and with a running module on 2026-12-30.

## H01: Register an operation

```go
huma.Register(r.HR, huma.Operation{
	OperationID: "create-division", Method: http.MethodPost, Path: "/divisions", Tags: tags,
	Summary:       "Create a division",
	DefaultStatus: http.StatusCreated,
	Extensions:    map[string]any{"x-permission": permission.DivisionWrite},
	Errors:        []int{400, 401, 403, 404, 409},
}, h.create)
```

- `Path` is relative to the group: `r.HR` adds `/hr`, `r.Group` adds `/hr/group`, `r.Me` adds `/me`.
- `OperationID` is kebab-case and unique in the whole API: `<verb>-<entity>`. A `/me/*` operation says `my`: `get-my-profile`.
  The typed client and the operation map use it.
- List every status that the operation can answer in `Errors`. With a list, Huma adds 500, and 422 when the operation has
  parameters or a body. Without a list, the document shows only a `default` error.
- A group modifier runs after Huma made the error responses and after it read `Middlewares`. So put `Errors` and
  `Middlewares` into the operation itself, not into a modifier.
- Do not use the short forms `huma.Get` and `huma.Post`: they invent the id from the path.
- `DefaultStatus` is 200 with a body and 204 without one. Set 201 for a create and 202 for a job.

## H02: Strict input

| Need | Tag or method |
|---|---|
| Text | `minLength` and `maxLength` on every field. Huma counts characters, not bytes, as `char_length` does |
| Pattern | `pattern` with `patternDescription` (Indonesian, shown to the user) |
| Number | `minimum` and `maximum` |
| List | `minItems` and `maxItems` |
| Fixed values | `enum:"active,suspended"` |
| Optional | `omitempty` or `required:"false"`. A field is required without them |
| Two fields together, or trimmed text | `Resolve(ctx huma.Context, path *huma.PathBuffer) []error` on the body type |

- **Unknown fields are refused by default.** The registry of Huma sets `additionalProperties: false`. The answer is 422
  `validation_failed` with the code `unknown_field`. This holds for a client that sends `status` or `company_id` (S10). Huma also
  refuses a repeated key in one JSON object.
- Unknown query parameters pass by default. `internal/app` sets `RejectUnknownQueryParameters`.
- The order is: tags on the raw input, decode, then `Resolve`. So a trimmed text needs a second check in `Resolve`. `Resolve`
  also runs when a tag failed; write it so that a zero value does not break it.
- An embedded struct joins its fields, and its `Resolve` runs too. `DivisionUpdateInput` uses this.
- A rule that needs the database belongs to the service, never to `Resolve`.
- The JSON type must match: `"5"` is refused for a number.

## H03: Path, query, header

```go
type listInput struct {
	Limit  int    `query:"limit" minimum:"1" maximum:"100" default:"20"`
	Status string `query:"status" enum:"active,suspended"`
}
```

A bad UUID in the path is 422 with the path `path.id`. A header value uses `header:"Idempotency-Key" required:"true"`. A
query or header field is optional unless it says `required:"true"`; an empty value counts as missing.

## H04: DTOs

- A row of `internal/store` holds columns that a client must not see. `toDTO` names each field, so a new column does not leak.
- `/hr/*` and `/me/*` use different DTOs. A new HR field never appears in the employee app by accident.
- Huma names a schema after the Go type without its package. Two types named `DTO` stop the program at the start. Put the
  entity into the name: `DivisionDTO`, `EmployeeInput`.
- JSON fields are `snake_case`. An instant is RFC 3339 in UTC (`2027-01-31T15:30:00Z`); a day is `2027-01-31`
  (`localtime.Date`). A client never makes a day from an instant by itself: the answer holds the business day (D18). Money and
  balances are
  integers in the smallest unit, inside the range that JavaScript keeps exact (S12). A list is `NumberedPage[T]`:
  `{ "items": [], "total": 0, "page": 1, "limit": 20 }`, or `CursorPage[T]`: `{ "items": [], "next_cursor": null }` (D10).
- `nullable:"false"` on a slice keeps `null` out of the generated type. The code then returns an empty slice (G07).

## H05: Status codes and error codes

The body is always `ErrorBody { code, message, details, request_id }`, also for a panic, an unknown path, and a timeout. A
client switches on `code` and never on `message`.

| Situation | Status | Code |
|---|---|---|
| Read, edit, action that returns the record | 200 | – |
| Create | 201 | – |
| Accepted for the worker | 202 with the run id | – |
| Delete, or action without a body | 204 | – |
| Malformed JSON, empty body, wrong content type (415), body read too slow (408) | 400, 408, 415 | `bad_request` |
| No session, ended session, or a session of the other audience | 401 | `unauthenticated` |
| The key is missing | 403 | `permission_denied` |
| Missing record, record of another Company, Company that the Account may not use | 404 | `not_found` |
| Wrong method on a known path | 405 | `method_not_allowed` |
| A value that another record uses, with the field in `details` | 409 | `conflict` |
| The conditional `UPDATE` found no row in the expected status | 409 | `invalid_state` |
| Old `version` | 409 | `stale_version` |
| The same key still runs (S11) | 409 | `idempotency_in_progress` |
| Body above the limit | 413 | `payload_too_large` |
| A field is wrong, unknown, or missing | 422 | `validation_failed` |
| The key was used with another body (S11) | 422 | `idempotency_key_reused` |
| Limit of attempts, with `Retry-After` when it is known | 429 | `rate_limited` |
| Unexpected failure | 500 | `internal` |
| No free connection within 3 seconds (C09), or a readiness check failed | 503 | `unavailable` |
| Request or statement ran too long | 504 | `timeout` |

`details` is a list of `{ path, code, message }`. `path` is the JSON path of a body field (`name`, `items[2].amount`), or starts with
`path.`, `query.`, or `header.`. `code` is `required`, `unknown_field`, `invalid`, or `taken`. It never holds the submitted value.
A module
that needs its own code adds the constant to `platform/apierror/codes.go`, and to the table of its `api.md`. The new value enters
the `enum` of the
contract. The check of the web apps then fails until the code has its Indonesian text (FU12). So the code and its text arrive in
one change. A native app shows
a neutral text for a code that it does not know. `invalid_credentials` (401) belongs to the sign-in only.

## H06: Breaking changes

Breaking: remove or rename a field or an operation, add a required input, narrow a type or a limit, change a status or the
meaning of a value, add a value to an `enum` that a client must handle.

- Tell the user first. Fix both web apps in the same change. `bun turbo run check --filter=...@hris/api` finds the places.
- Safe: a new operation, a new optional input, a new field in an answer.
- **`/me/*` is client-neutral.** It serves `employee-web` now and native apps later (ADR 0005). It needs no cookie, no web
  header, and no order of calls that only one client knows. No rule may live in a BFF.
- **After the first native release**, an old app stays on phones for months. A change of `/me/*` is then additive only. A
  breaking need becomes a new operation, and the old one stays until the owner ends it. A new `enum` value goes only into a new
  field or a new operation, unless every released client has a default for unknown values.
- An operation that shall end gets `Deprecated: true` and a line in the module `api.md` with its replacement. Remove it when the
  request
  log shows no call for the period that the owner sets.

## H07: Commit the contract

Run `bun turbo run openapi --filter=@hris/api` and commit `apps/api/openapi.json` with the code. The diff shows only the
intended change.

## H08: The document names the access

| Group | `x-permission` |
|---|---|
| `/hr/*`, `/hr/group/*` | the constant of the key, for example `permission.DivisionWrite`. An options endpoint has `x-reference` instead |
| `/me/*` | `"session"`. The group adds it |
| public | `"public"`, with a comment that says why |

The route group reads the same value and checks it before the body is read. `Require` in the handler checks it again. The
client build makes the operation map from it (FS12).

## H09: Bulk actions

**Why.** HR approves 60 requests at once, and 2 of them were withdrawn in the meantime. One 409 for all blocks 58 good rows; 60
single calls
show 60 messages and break the rate limit.

- `POST /<collection>/bulk-<verb>` with `ids` (1 to 100, unique), the same key and the same rules as the single action.
- The answer is 200 with `results: [{ id, outcome: "done" | "failed", code }]`. `code` has the values of the table above. A
  foreign id is
  `not_found`.
- One transaction: lock the rows in id order, decide per row, write all changes with one statement each, audit each row
  (`audit.RecordMany`).
- Decide with the owner when the action is "all or nothing" instead. Then the first refused row is a normal 409.
- More than 100 rows, or slow work per row, is a run with a job (`backend-jobs`).

Code: `../../../backend-endpoint/references/bulk-action.md`.

## URLs

- `/hr/<plural-kebab-case>`, `/hr/group/<feature>`, `/me/<feature>`. `/me/*` has no id of a person and no Company.
- Collection `GET` and `POST`; item `GET`, `PUT`, `DELETE` on `/{id}`. An edit is a `PUT` with all editable fields and the `version`.
- A step of the work is `POST /{id}/<verb>`, for example `/suspend`. Do not send `{"status": …}` in an edit: the service owns the
  moves.
- A name, an identity number, or a search text of a person never enters a path. The web app sends a search in a POST server
  function, and the API log keeps no query (FS11, S03).
