# Rules D: Data and SQL

The how-to (commands, query patterns, troubleshooting) is in the `backend-database` skill. This file states the rules and
why they exist. `division`, `employee`, and `balance` are examples, not designed modules.

## D01: Migrations

- `goose`, one file per logical change, with `-- +goose Up` and `-- +goose Down`. The name starts with a timestamp.
- Run up, down, and up again before you commit. A down script that never ran does not work.
- Never edit a merged migration: other databases have already applied it. Write a new one.
- Until the first release, a migration may replace a table, because no data exists (`docs/product-context.md`).

## D02: Indexes

- PostgreSQL does not index a foreign key by itself. The schema test finds a missing index.
- Company data: each index of a normal query starts with `company_id`, then the equality columns, then the sort column, then `id`.
- **A trigram index does not help `hris_app`.** `ILIKE` is not `LEAKPROOF`, so PostgreSQL runs it only after the policy (D16). Measured on
  2026-12-30: a GIN index served the superuser and was never used for the runtime role. A search therefore reads the rows of one Company
  through the sort index. 60 000 rows took about 140 ms. Bound it with `minLength`, `maxLength`, and `db.ListRead`.
- A large table with data: `CREATE INDEX CONCURRENTLY` in its own file with `-- +goose NO TRANSACTION`.

## D03: Transactions

```go
err := db.InCompany(ctx, s.pool, a.CompanyID, func(ctx context.Context, tx pgx.Tx) error {
	row, err := insert(ctx, tx, params)
	if err != nil {
		return err // rolls back
	}
	return audit.Record(ctx, tx, audit.Entry{Actor: a, Action: "division.create", EntityID: row.ID})
})
```

- An error or a panic rolls back. `nil` commits. The commit error reaches the caller.
- Never call another system inside the function: the row locks and a connection stay held. Plan a job (J02).
- Never open a second transaction inside the first one. Two connections per request can starve the pool.
- A long batch commits per chunk, for example 500 rows.
- Set the result variable inside the function and return it only with the error, as the templates do.

## D04: No SQL from input

```go
// ❌
sql := fmt.Sprintf(`SELECT … WHERE name = '%s'`, name)

// ✅ the text is a constant, the value is an argument
sql += ` AND full_name ILIKE @q`
args["q"] = "%" + pagination.EscapeLike(in.Q) + "%"
```

`pgx.Identifier{name}.Sanitize()` quotes a table name in the few places where it cannot be constant (the test kit). Keep the
default extended protocol: never set `QueryExecModeSimpleProtocol`.

## D05: Sort whitelist

A column name cannot be an argument. The repository lists the allowed columns as constants, and `pagination.ParseSort` refuses
everything else with 422.

## D06: Generated queries

`queries.sql` is the source, `internal/store` the output. Run `go tool sqlc generate` after a change of a query or a migration, and
commit both. `sqlc` checks every query against the migrations, so a wrong column fails at once. It cannot check a query with a
changing `ORDER BY` or optional filters. Those stay in `repository.go`, and a test reads every variant.

## D07: Types

| Data | PostgreSQL | Go | Why |
|---|---|---|---|
| Money | `BIGINT`, whole rupiah | `int64` | A float rounds |
| Balance in parts (for example half days) | `BIGINT` in the smallest unit, or `NUMERIC(p,s)` | `int64`, or an exact decimal type that the job chooses (G15) | Exact |
| Time | `TIMESTAMPTZ` | `time.Time` | One meaning in every zone |
| Calendar date | `DATE` | a date type without a time; decide it in the first job that needs one | A date moved through a time zone changes |
| Id | `UUID` | `uuid.UUID` from the standard library, made with `uuid.NewV7()` | Sorted by time |
| Status, kind | `ENUM` | the type that `sqlc` makes | No other value can exist (G12) |
| Client address | `inet` | `netip.Addr` | Valid by type |
| Data without a fixed shape | `JSONB` | a struct with `json` tags | Never for a field that you filter by |

Each table has `created_at` and `updated_at TIMESTAMPTZ NOT NULL DEFAULT now()`, except an append-only table. Each `UPDATE` sets
`updated_at = now()`. `now()` is the start of the transaction. Use `clock_timestamp()` for a time after a lock wait that a rule compares
with other rows.

**Business time.** A working day belongs to the time zone of the Company, not to the server. Compute the day in the service from
the stored time and the zone, in one place. The server clock decides; a client time is a claim (ADR 0005).

## D08: Atomic counters

```sql
-- ✅ the row lock puts parallel calls in order; no row means "not enough"
UPDATE balances SET amount = amount + @delta, updated_at = now()
WHERE company_id = @company_id AND employee_id = @employee_id AND amount + @delta >= 0
RETURNING amount;
```

Reading the amount, computing in Go, and writing it back loses one of two parallel changes.

## D09: No N+1

```go
// ❌ one query per employee
for _, e := range employees {
	balances = append(balances, findBalance(ctx, tx, e.ID))
}
```

```sql
-- ✅ one query; group the rows in Go with a map
SELECT * FROM balances WHERE company_id = @company_id AND employee_id = ANY(@ids::uuid[]);
```

A bulk write uses `INSERT … SELECT unnest(@ids::uuid[]), unnest(@names::text[])` (`backend-database` → `references/queries.md`).

## D10: Pagination

`OFFSET` reads and drops all earlier rows, and it skips or repeats rows when data changes. Use `platform/pagination`:

- `ParseSort` checks the whitelist (D05). `ParseCursor` refuses a cursor of another sort or type before PostgreSQL sees it.
- `Finish` adds `(column, id) > (@seek_value, @seek_id)`, the order, and `LIMIT` with one extra row. The pair keeps rows with equal
  values.
- `Page` cuts the extra row and makes `next_cursor`.
- The read runs in `db.ListRead`: one snapshot, read-only, 5 seconds at most (ADR 0004).
- Each sort column is `NOT NULL` and has a `(company_id, column, id)` index.

A list has no total. A search with few matches reads all rows of the Company (D02). Check the plan as `hris_app` with realistic data
before a table grows large (`backend-database` → `references/performance.md`).

## D11: Delete strategy

A deleted row that stays in every index makes each query slower for ever. Choose per table, and write the choice into the
header comment of the migration.

| Strategy | Use for | Operation |
|---|---|---|
| **Never** | posted entries, history, records that others name | an action that changes the status |
| **Hard** (default) | data without a need to restore and without references | `DELETE`; the audit entry keeps the fact |
| **Soft** | master data that a user may restore or that history still names | `UPDATE … SET deleted_at = now()` |

A soft-delete table has all of these:

1. Partial indexes `WHERE deleted_at IS NULL` for every normal query and every unique rule. Every normal read has the same condition.
2. An archive table `<table>_deleted` with the same columns in the same order, then `archived_at`. It has the same policy (D16).
3. A retention job that moves old rows to the archive and later deletes them, in batches with `FOR UPDATE SKIP LOCKED`. It skips
   rows that another table still names.

Personal data has a retention period that the owner decides (`docs/conventions/privacy.md`). Soft delete does not fulfil a request
to delete. How-to: `../../../backend-database/references/soft-delete.md`.

## Concurrency and integrity (D12–D14)

A check that reads, decides, and writes is right for one request at a time. Two people, a double click, or a retry run it twice at
once, and both see the old state. D12–D14 make the database the final judge. T07 proves each case.

A rule over several rows ("at least one X remains") needs one shared lock that every writer takes: the parent row, or
`pg_advisory_xact_lock`. A lock per target row does not order two different targets.

## D12: Conditional changes and versions

**Why.** Two HR persons suspend and edit the same employee. Both read `active`. Without a condition, the second write wins
silently, and one change is lost.

```sql
-- the expected status is part of the statement
UPDATE employees SET status = 'suspended', version = version + 1, updated_at = now()
WHERE company_id = @company_id AND id = @id AND status = 'active'
RETURNING *;

-- an edit names the version that the form read
UPDATE employees SET full_name = @full_name, version = version + 1, updated_at = now()
WHERE company_id = @company_id AND id = @id AND version = @version
RETURNING *;
```

- No row: read the record in the same transaction. It is missing → 404. It exists → `invalid_state` or `stale_version` (409).
- Every answer carries `version`, and every edit sends it. "The last save wins" is not an option, also when one person usually
  edits: a second tab is enough. The screen side is `live-updates`.
- A status change raises `version` too, so an open form notices it.

## D13: Constraints back every rule

The service check gives a friendly text. The constraint wins the race.

```sql
CONSTRAINT employees_number_uq UNIQUE (company_id, number),
CONSTRAINT balances_amount_ck CHECK (amount >= 0)
-- one open X per Y
CREATE UNIQUE INDEX imports_one_running_uq ON imports (company_id, module) WHERE status IN ('pending', 'running');
```

- Name each constraint and index: the code maps the name (E03).
- A unique rule on Company data starts with `company_id`. Otherwise its error tells one Company about another (ADR 0009).
- A `CHECK` for text limits repeats the DTO on purpose. Jobs and scripts write too.

## D14: Check and act under one lock

Prefer one statement (D08, D12). When a decision needs several rows, lock them first, ordered by id, so two transactions never wait
for each other in a circle.

```sql
SELECT employee_id, amount FROM balances
WHERE company_id = @company_id AND employee_id = ANY(@ids::uuid[])
ORDER BY employee_id
FOR UPDATE;
```

- `FOR UPDATE` on a missing row locks nothing. A missing row is an error.
- `FOR SHARE` keeps a chosen record alive until the commit: `division.Service.RequireActive`.
- `FOR UPDATE` and `FOR SHARE` need an `UPDATE` grant on at least one column of the table.
- Never carry a value from one transaction into a write of the next one.

## D15: A migration serves two releases

During a deploy, the old API still runs on the new schema. A dropped or renamed column breaks its requests, and a rollback has no
way back. Order: add the new column → write both → fill the old rows in batches → read the new one → remove the old one in a later
release. The rule starts with the first release.

## D16: Row level security

ADR 0009 holds the decision. Copy this block into the migration of each table with a `company_id`:

```sql
ALTER TABLE employees ENABLE ROW LEVEL SECURITY;
ALTER TABLE employees FORCE ROW LEVEL SECURITY;
CREATE POLICY employees_company ON employees
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT ON employees TO hris_app;
```

- The `SELECT` around `current_setting` lets PostgreSQL compute the value once per query, not once per row.
- `USING` also checks new rows when no `WITH CHECK` exists. So an insert for another Company fails.
- Outside `db.InCompany` and `db.ListRead` the table looks empty. An unexpected empty result usually means a missing transaction.
- The value is local to the transaction. A pooled connection never carries it to the next request; a test proves this.
- `audit_logs` has a nullable `company_id` for Group changes. Its policy uses `IS NOT DISTINCT FROM`.
- A superuser and the owner of fixtures see everything. So assert isolation through the pool of `hris_app`.
- A job across Companies loops: one `db.InCompany` per Company. No runtime role gets a bypass.

## D17: Lock timeout

`ALTER TABLE` waits for a running query, and every later query waits behind the `ALTER`. With a limit the migration fails after 5
seconds, and you try again.

- First statement: `SET LOCAL lock_timeout = '5s';`. A file without a transaction uses `SET lock_timeout`.
- A `CHECK` or a foreign key on a large table: `NOT VALID` in one migration, `VALIDATE CONSTRAINT` in the next.
- `NOT NULL` on a large table: PostgreSQL 18 takes `ADD CONSTRAINT x_nn NOT NULL col NOT VALID`, then `VALIDATE`.
- Fill old rows in the worker, 1 000 per transaction, never in the migration.
- A failed `CREATE INDEX CONCURRENTLY` leaves an invalid index. Check `pg_index.indisvalid`, drop it, and repeat.
