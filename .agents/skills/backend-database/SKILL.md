---
name: backend-database
description: 'Backend database work: goose migrations, tables, indexes, constraints, row level security, delete strategy, sqlc queries, lists, transactions, locks, slow queries. Use for any change to schema, migrations/, queries.sql, or repository.go: "bikin tabel", "add a column", "query lambat".'
---

# Database: Migrations, Queries, Transactions

PostgreSQL 18 with `pgx` 5, `sqlc`, and `goose` (ADR 0001). Migrations live in `apps/api/migrations/` (planned) and are embedded in the
`migrate` command. Rules: D01–D21 (`../backend-dev-flow/references/rules/data.md`).

| Reference | Read when |
|---|---|
| `references/schema-design.md` | A new table or a big schema change: normal forms, column rules, grants |
| `references/queries.md` | You write a query: `sqlc` names, lists, batch reads, bulk writes, locks |
| `references/time-and-history.md` | A calendar date, a business day, a time zone, or a fact that is valid from a date (D18, D19) |
| `references/large-tables.md` | A table that grows every day: attendance events, audit (D21) |
| `references/soft-delete.md` | A table uses soft delete, or you change the retention job |
| `references/performance.md` | An index for a list, a filter, or a search under the policy (D20); a slow query; pool sizes |
| `references/troubleshooting.md` | An error of `sqlc`, `goose`, a grant, or a policy |

## Local setup

`AGENTS.md` → Local setup owns the values. Use only databases whose name starts with `hris_core_`. Migrations run as the owner, the
program and the tests as `hris_app` (ADR 0009).

## Migration workflow (D01)

```bash
cd apps/api
export GOOSE_DRIVER=postgres GOOSE_MIGRATION_DIR=migrations
export GOOSE_DBSTRING="$MIGRATE_DATABASE_URL"        # check that it names your hris_core_ database
go tool goose create create_divisions sql            # <time>_create_divisions.sql
go tool goose up
go tool goose status                                 # the last one must be yours
go tool goose down                                   # prove the down part
go tool goose up
go tool sqlc generate                                # sqlc reads the migrations
```

An `export` ends with the shell of one tool call. Put the line in the same call. A server runs `cmd/migrate`, which needs no tool.

Every new table:

1. Header comment with the delete strategy (D11), and with the reason when it has no `company_id`.
2. `id UUID PRIMARY KEY`, filled with `uuid.NewV7()`.
3. `company_id UUID NOT NULL`, `UNIQUE (company_id, id)` when another table will name it, and composite foreign keys to other Company
   tables (S09).
4. `created_at` and `updated_at TIMESTAMPTZ NOT NULL DEFAULT now()`; `version INTEGER NOT NULL DEFAULT 1` when a person can edit it.
5. Amounts `BIGINT`, status `TEXT` with a named `CHECK (status IN (…))`, texts with a length `CHECK` (D07, D13).
6. A name for each constraint and index: `<table>_<columns>_{fk,uq,ck,idx}`.
7. Indexes for each foreign key, filter, and sort column, starting with `company_id` (D02).
8. The policy block of D16, then the grants for `hris_app`: `UPDATE` only on the columns that the service changes.
9. The normal-form check in the module `data.md` (`references/schema-design.md` §1), and the `Personal data` table of the README.

Never edit a merged migration.

### Change a table that has data

- First statement: `SET LOCAL lock_timeout = '5s';` (D17). Lock levels and `NOT VALID`: `data.md` → D17.
- A `NOT NULL` column: with a constant default in one step. Without one: nullable → a job fills it in chunks (D15) → `NOT NULL …
  NOT VALID` →
  `VALIDATE`.
- Rename or drop: over two releases (D15). Before the first release, change it directly.
- Index on a large table: `CREATE INDEX CONCURRENTLY` alone in its file, with `-- +goose NO TRANSACTION` and no `lock_timeout`.
- Soft-delete table: change its archive table in the same file (D11).

## Transactions (D03, D16)

| Function | Use |
|---|---|
| `db.InCompany(ctx, pool, companyID, fn)` | every read and write of Company data |
| `db.ListRead(ctx, pool, companyID, fn)` | one page of a list: read-only snapshot, 5 seconds |
| `db.InTx(ctx, pool, fn)` | data without a Company |

- Lock the rows that you decide on, in id order (D14). Lock without a join, and read the joined names in a second statement (L010). Change a balance in one statement (D08).
- Take a shared lock (parent row or advisory lock) before the row locks, in the order that the module docs name.
- Scope a cleanup `DELETE` by every column of the read that decided it, never by the id alone.
- No call to another system inside the function.

## Done checklist

- [ ] Up, down, and up again ran (D01).
- [ ] Delete strategy in the header; soft delete has its indexes, archive, job, and tests (D11).
- [ ] Policy, grants, and names are there; the schema test passes (D13, D16).
- [ ] Every foreign key and list column has an index (D02), and each filter of a large table can use one (D20).
- [ ] No SQL from input, no query in a loop (D04, D09).
- [ ] `go tool sqlc diff` prints nothing, and `internal/store/` is committed (D06).
