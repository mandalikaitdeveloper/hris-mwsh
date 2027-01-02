---
name: backend-module
description: 'Scaffold a NEW backend feature module in apps/api/internal/modules/ with every layer, permission keys, audit, tests, and registration. Use when no module folder exists for the topic: "bikin modul divisi", "build division CRUD". If the module exists, use backend-endpoint.'
---

# New Feature Module

One module = one business concept with its own lifecycle and data (usually one main table). Does this data live on its own? Yes → new
module. No, it describes another entity → change the existing module with `backend-endpoint`.

First read `../backend-dev-flow/SKILL.md` (preflight, rule summary) and `../backend-dev-flow/references/rules.md`. No `apps/api`
yet? Then
the bootstrap comes first (`../backend-dev-flow/references/bootstrap.md`).

The templates hold two complete **examples**. Take the nearer one, rename, and cut what the feature does not need. The owner names the
real modules; an example is not a design.

| Example | Shows |
|---|---|
| `division` | a simple master: CRUD, soft delete with retention, keyset list, `version`. For a `paged` list of `hr-web` replace the list parts with the numbered shape (D10) |
| `employee` | Company data with a status: search and filter, call to another module, action with its own key, job, a `/me/*` operation |
| `balance` (in `../backend-testing/references/integrity.md`) | entries that never change, atomic total, `Idempotency-Key`, reversal |

## Steps

### 1. Name and boundary

- Package and folder: singular, lower case, no `_`: `division`, `leaverequest`. The frontend feature has the same name.
- Table: plural `snake_case`. URL: `/hr/<plural-kebab-case>`. Kind of a job: `<module>.<job>`.
- One sentence: what the module owns, and which modules it calls. Check the direction (A03).
- Areas: which operations belong to `/hr/*`, `/hr/group/*`, and `/me/*`. A Group operation needs a setup reason (ADR 0008).
- Keys: `rbac` §2. Delete strategy: never, hard, or soft (D11). Personal data: the table in the module README.

### 2. Build in this order

Each step compiles against the one before. Read only the template of your step.

| # | File | Template | Also use |
|---|---|---|---|
| 1 | `migrations/<time>_create_<table>.sql`, `queries.sql`, block in `sqlc.yaml` | `templates/01-migration-queries.md` | `backend-database` |
| 2 | `go tool sqlc generate` → `internal/store/` | – | – |
| 3 | `module.go`, `errors.go`, `dto.go` | `templates/02-errors-dto.md` | – |
| 4 | `repository.go` | `templates/03-repository.md` | `backend-database` |
| 5 | `service.go` with `service_test.go` | `templates/04-service.md`, `templates/06-tests.md` | `backend-testing` |
| 6 | Keys in the registry | – | `rbac` |
| 7 | `handlers_hr.go`, `handlers_me.go`, `routes.go` with `http_test.go` | `templates/05-handlers-routes.md`, `templates/06-tests.md` | `backend-testing` |
| 8 | `jobs.go` | – | `backend-jobs` |

Write the service test with step 5, not at the end.

### 3. Register the module

In `internal/app/app.go`: build it after the modules that it calls, then `<feature>.Register(routes, svc)`. With jobs, also
`<feature>.AddWorkers(workers, svc)` in `internal/app/jobs.go`. A forgotten registration shows as a 404 in the HTTP test.

### 4. Gates

1. `backend-security-review` (no user stop unless a flow §5 blocker).
2. `backend-code-review` by the plan's reviewer.
3. `backend-verify`: `sqlc diff` is empty, and `openapi.json` holds the new operations.

## Module checklist

- [ ] The package comment in `module.go` says "Owns … Depends on …" (A01).
- [ ] No table, store, or repository of another module (A02).
- [ ] Each table has `company_id`, a policy, grants, named constraints, and indexes that start with `company_id` (S09, D02, D13, D16).
- [ ] Each query filters by `company_id` and runs in `db.InCompany` or `db.ListRead`.
- [ ] Each `/hr/*` operation declares its key, and its handler calls `Require` with the same constant first (S01, H08).
- [ ] A `/me/*` operation has no employee id and no Company in its input (S05), and its own DTO (H04).
- [ ] Each mutation writes the audit entry in its transaction, without personal values (S02, S28).
- [ ] Status is `TEXT` with a `CHECK`; each filter of a large list can use an index under the policy (D07, D20).
- [ ] A day comes from `localtime` with a zone from data; a fact that changes on a date has periods (D18, D19).
- [ ] Each edit sends `version`; each status change is one conditional `UPDATE` (D12).
- [ ] Each field of an input has limits. No status, owner, amount total, or Company in an input (H02, S10).
- [ ] Each constraint that a user can hit has a business error (E03).
- [ ] `Errors` of the operation lists every status (H01).
- [ ] Tests: T01 and T02 for all; T07 for a status or a balance; T08 for a posting; T09 for lists; T10 for Company data.
- [ ] Soft delete: partial indexes, archive table, retention job, and their tests (D11).
