---
name: backend-dev-flow
description: 'Entry point for ALL Go backend work in apps/api (net/http, Huma, pgx, sqlc). Picks the path, runs the preflight, routes each layer to its backend skill, and holds the backend rule catalog. Use first for any API feature, operation, query, permission, test, refactor, or bug.'
---

# Go Backend: Entry Point

**Team mode position:** `BE`. The contract files belong to `ARC` (`docs/team.md`).

`apps/api` (planned) is a **modular monolith organized by feature** (ADR 0006). Each feature lives in
`internal/modules/<feature>/` with
its own HTTP layer, rules, and SQL. It serves three kinds of clients: `hr-web` through `/hr/*`, `employee-web` through `/me/*`, and
later native apps, also through `/me/*` (ADR 0005). **Until the first module exists, copy from the templates.** They were compiled and
tested on 2026-12-31. After that, copy from the nearest module and fix the template when the code is better.

## 1. Choose the path

**Fast path**: a small, reversible change inside one module, for example a message or a query filter. It has none of these
triggers:
- migration, new operation, new permission, or auth change;
- contract change: any `openapi.json` diff, also an added field;
- transaction or data-integrity change, call to another module, or destructive operation;
- unclear business rule, or a bug with an unknown root cause.

→ Read only the affected files, make the change, add or adjust its test, run `backend-verify`.

**Standard/Full path**: any tier above Fast (`docs/ai-development-flow.md` §2). Continue with steps 2 to 4.

## 2. Preflight (Standard/Full path)

1. No `apps/api` yet: the job is the bootstrap. Read `references/bootstrap.md` and follow its order.
2. Read `module.go`, `routes.go`, and `service.go` of the module that you change, or of the nearest one. Copy its patterns, not
   patterns from memory.
3. Read the migrations of the tables involved.
4. Read `references/rules.md` once per session. Run `bun docs/lessons/lessons.mjs find backend <words>` and read each hit.
5. Run `feature-context-load`, or read `docs/modules/<feature>/` and the plan in `docs/plans/`.
6. State the plan in a few lines, each with a verify step: `1. Add migration → verify: goose up, down, up`.

## 3. Layer → skill map

Work in this order. The compiler and `sqlc` check each layer against the one before it.

| Step | Layer | Skill |
|---|---|---|
| A | Migration, query, transaction | `backend-database` |
| B | New module (migration to routes) | `backend-module` |
| B' | New or changed operation in an existing module | `backend-endpoint` |
| C | Permission key, choice from another module | `rbac` |
| C | Session, audience, actor, Company and owner scope | `backend-auth` |
| C' | Work outside the request: mail, import, export, schedule, retention | `backend-jobs` |
| C'' | A screen must follow a job or another user | `live-updates` |
| D | Tests, written with or before each layer | `backend-testing` |
| gate | Security review; fix the findings before the code review | `backend-security-review` |
| gate | Code review against `references/rules.md` | `backend-code-review` |
| done | Quality gate, required before you say "done" | `backend-verify` |

Run `go build ./... && go vet ./...` after each layer. Typical sequences:

- New feature: A → B → C → D → security gate → review gate → verify.
- New operation: (A) → B' → C → D → security gate → review gate → verify.
- Bug: run `bug-fix` (root cause, failing test, smallest fix). The job type comes first: `start-feature` step 0.

## Execution mode and gates

On the Standard/Full path, the start bundle asks the mode once: `Execution mode? 1 = Full execution, 2 = Step-by-step.`
Before each task, write `Invoking <skill> for <layer>.` Mode 2 then stops before each task; one task is one layer. Both gates close
without a user stop. They stop only for a blocker of `docs/ai-development-flow.md` §5. The Fast path runs its plan mini in mode 1.

## 4. Core rules (summary)

The full catalog is `references/rules.md`. The rules that most changes touch:

- **Layers.** handler → service → repository. SQL only in `queries.sql` and `repository.go`. A service knows no HTTP. [A04]
- **Boundaries.** Another module is reachable only through its exported service. `platform` imports no module. [A02, A03]
- **Access.** Each operation declares its access; the route group and the handler check it. An `employee` session is 401 on `/hr/*`,
  and an `hr` session is 401 on `/me/*`. [S01, S20, H08]
- **Company.** The Company comes from the actor. The query filters by it, and `db.InCompany` sets it for the policy. Another Company
  is 404. A `/me/*` call takes person and Company from the session. [S05, S09, D16]
- **Transactions.** The change, its audit entry, and its job share one transaction. [D03, S02, J02]
- **Races.** A status or a balance changes in one conditional statement, backed by a constraint. An edit sends its `version`.
  [D08, D12–D14]
- **Time.** A business day comes from the instant and a zone from data. A fact that changes on a date has periods. [D18, D19]
- **Policy and indexes.** Status is `TEXT` with a `CHECK`. An ENUM, array, range, or `ILIKE` filter uses no index under the
  policy. [D07, D20]
- **Server decides.** The input holds choices, amounts, and text. A posting takes an `Idempotency-Key`. [S10, S11]
- **Errors.** Business errors in `errors.go`, mapped once by `toAPIError`. The rest is a logged 500. [E01, E02]
- **Contract.** `/me/*` is client-neutral. After the first native release it changes only by addition. [H06]
- **Tests** run on real PostgreSQL as `hris_app`. Races, repeats, isolation, and statement counts have tests. [T04, T07–T10]

## References

Read a reference only when the task needs it:

| File | Read when |
|---|---|
| `references/rules.md` | Once per session and before a review. Index of all rules |
| `references/rules/go-code.md` | Details for G (Go code) and C (context, concurrency) |
| `references/rules/architecture.md` | Details for A (layers, direction) and E (errors) |
| `references/rules/data.md` | Details for D (SQL, races, policies, soft delete) |
| `references/rules/api.md` | Details for H (Huma, status codes, contract) |
| `references/rules/security.md` | Details for S |
| `references/rules/testing.md` | Details for T |
| `references/rules/jobs.md` | Details for J |
| `references/rules/owasp.md` | Any review: the coverage list and its report block |
| `references/bootstrap.md` | The first `apps/api` job; a change of `go.mod`, `sqlc.yaml`, `.golangci.yml`, `package.json`, `cmd/` |
| `references/platform-request.md` | `actor`, `apierror`, `httpserver`, `ratelimit`: code and decisions |
| `references/platform-data.md` | `db`, `audit`, `pagination`, `idempotency`: code and decisions |
| `references/app-and-state.md` | `internal/app`: wiring, config, contract test, schema test |
| `references/errors.md` | A module error, a validation text, a new error code |
| `references/cross-module.md` | One module calls another, shares a transaction, or reacts to a change |
| `references/audit-log.md` | A mutating service method |
| `references/anti-patterns.md` | You want to add an abstraction; a review |
| `references/dependencies.md` | A new Go module or tool |
