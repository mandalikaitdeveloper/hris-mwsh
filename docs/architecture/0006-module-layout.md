# 0006 Backend module layout

Status: Accepted 2026-12-30. Built 2026-12-31.

## Context

A flat list of handlers does not show who owns a table or which app a route serves.

## Decision

```
apps/api/
├─ cmd/{api,worker,migrate,openapi,seed}/
├─ internal/app/                    # wiring only
├─ internal/platform/<part>/        # primitives; imports no module
├─ internal/modules/<feature>/
│  ├─ module.go                     # package doc, constructor, public API of the module
│  ├─ routes.go                     # registers the operations
│  ├─ handlers_hr.go                # /hr/* handlers
│  ├─ handlers_me.go                # /me/* handlers, only when the module serves the employee app
│  ├─ service.go                    # business rules, transactions, audit
│  ├─ repository.go                 # the only file that uses internal/store and SQL
│  ├─ dto.go   errors.go   jobs.go
│  ├─ queries.sql                   # sqlc source
│  ├─ internal/store/               # sqlc output; the compiler blocks other modules
│  └─ *_test.go
├─ internal/archtest/               # tests of the import rules
└─ migrations/                      # goose
```

- Direction: handler → service → repository → store. Only `internal/app` knows all modules.
- A module uses another module only through its exported service (A02). It never reads its tables.
- The Go compiler refuses an import cycle (A03). `internal/archtest` checks the layer direction and that
  `platform` imports no module.

## Consequences

- Both route groups of a feature share one service, so a rule exists once.
- A module without an employee screen has no `handlers_me.go`.

## Revisit when

- A module needs its own deploy.
