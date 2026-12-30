---
name: backend-endpoint
description: 'Add or change an operation in an EXISTING backend module: route, filter, sort, DTO field, domain action, status code, any API contract change. Use for "add an endpoint", "tambah field di response", "endpoint approve/cancel". If the module does not exist, use backend-module.'
---

# Add or Change an Operation

An operation is a contract with `hr-web`, `employee-web`, and later native apps. A change of a DTO is a change of a public API. Rules:
H01–H09 (`../backend-dev-flow/references/rules/api.md`), S01, S20. Code of every layer: `../backend-module/templates/`.

| Reference | Read when |
|---|---|
| `references/domain-action-example.md` | You add a step with a status change (`POST /{id}/<verb>`) |
| `references/bulk-action.md` | One action on many chosen rows ("setujui 50 sekaligus") |

## Steps

### 1. Write the contract first

- Area: `/hr/*` (one Company, a key), `/hr/group/*` (setup, a Group key), or `/me/*` (own rows, session). Both areas need it → two
  operations with their own DTOs, and one service method or two.
- Method, path, `OperationID`, input with limits, answer, and status.
- Each error status with the business error that causes it.
- The key or the reference (`rbac` §2 and §3). A sensitive step has its own key (S14).
- Does a repeat change something twice? Then `Idempotency-Key`, or an approved exception row (S11).

URL and status tables: `../backend-dev-flow/references/rules/api.md`. Prefer `POST /{id}/approve` over `{ "status": … }` in an edit.

### 2. Is it a breaking change?

Remove, rename, require, narrow, or change a meaning → breaking (H06). Tell the user before you implement, and search `apps/` and
`packages/` for uses. **For `/me/*` after the first native release: never.** Add a new field or a new operation.

### 3. Change from the inside out

The compiler then shows the next step.

1. **Migration** when a column or table is needed → `backend-database`. A new column needs its `UPDATE` grant.
2. **`queries.sql`** → `go tool sqlc generate`. A list in `repository.go` names its columns: add the new one there too.
3. **`errors.go`** → a value for each new failure, and its line in `toAPIError`.
4. **`dto.go`** → input with limits, answer, `toDTO`. A new HR field does not go into a `/me` DTO without a decision.
5. **`service.go`** → the rule; a mutation with transaction and audit entry.
6. **Key** → only when no existing one fits → `rbac`.
7. **Handler** → `Require` first, one service call.
8. **`routes.go`** → `huma.Register` with access and `Errors`.

### 4. Mistakes to avoid

- The access of a sub-route is forgotten. The operation is then closed (403), and the contract test names it.
- `Errors` misses a status. The generated client then has no type for it.
- The path repeats the prefix of the group: `/hr/hr/divisions`.
- A DTO name that another module uses: the program stops at the start (H04).
- `Middlewares` or `Errors` set in a group modifier: they have no effect (H01).
- A `default` on a body field together with `required`: decide one.
- An upload without `MaxBodyBytes` (S06).
- A static path next to `/{id}`: `ServeMux` prefers the exact one, so `/divisions/options` works beside `/divisions/{id}`.

### 5. Filter and sort of a list

A filter adds a field with `enum` or limits to `ListInput`, constant text and one argument in `repository.go`, and an index when it is
frequent (D20: not every operator and type can use one). A sort adds a `pagination.Column`, a case in `position`, and an index
`(company_id, column, id)`. The paging test gets the new
sort key. Patterns: `../backend-database/references/queries.md`.

### 6. Tests and gates

- Service test: success and each new error (T01).
- HTTP test: 401, 401 with the other audience, 403 or own row, success, main 4xx (T02). Add the operation to the access table.
- Standard/Full path → `backend-security-review`, then `backend-code-review`. Fast path: no gates.
- Always → `backend-verify`, with `openapi.json` and `bun turbo run check --filter=...@hris/api`, so a break in a web app shows now.
