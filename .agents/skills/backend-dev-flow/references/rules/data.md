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
- **The operator decides whether an index helps** (D20). A partial index and the search path:
  `../../../backend-database/references/performance.md`.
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
| Instant (clock-in, posting) | `TIMESTAMPTZ` | `time.Time` | One meaning in every zone |
| Calendar date (birth, hire, period) | `DATE` | `localtime.Date` | A date moved through a time zone changes |
| Time of a plan ("shift starts at 22:00") | `TIME`, or minutes as `INTEGER`, next to the zone of its place | hour and minute | It becomes an instant only with a day and a zone |
| Id | `UUID` | `uuid.UUID` from the standard library, made with `uuid.NewV7()` | Sorted by time |
| Status, kind | `TEXT` with a named `CHECK (x IN (…))` | `string`; a named type where code branches | An ENUM column gets no index condition and no statistics under a policy (D20). A `CHECK` also changes and loses a value in one transaction |
| Client address | `inet` | `netip.Addr` | Valid by type |
| Coordinate of a place | `DOUBLE PRECISION` in the columns `latitude` and `longitude` only, each with its range `CHECK` on the same line | `float64` | A measurement, never an amount. The scan refuses every other inexact column |
| Data without a fixed shape | `JSONB` | a struct with `json` tags | Never for a field that you filter by |

Each table has `created_at` and `updated_at TIMESTAMPTZ NOT NULL DEFAULT now()`, except an append-only table. Each `UPDATE` sets
`updated_at = now()`. `now()` is the start of the transaction. Use `clock_timestamp()` for a time after a lock wait that a rule
compares
with other rows.

The server clock decides; a client time is a claim (ADR 0005). The business day: D18.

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

Two shapes exist. Both order by `(sort column, id)` and run in `db.ListRead`: one snapshot, read-only, 5 seconds at most. Never write the paging by hand;
use `platform/pagination`.

| Shape | For | Calls |
|---|---|---|
| `NumberedPage` (ADR 0028) | a `paged` list of `hr-web`: total and page numbers | `ParseSort`, `ReadNumbered`, `Numbered` |
| `CursorPage` (ADR 0004) | an infinite list, `/me/*`, and every list without a table in `hr-web` | `ParseSort`, `ParseCursor`, `Finish`, `Page` |

`OFFSET` reads and drops all earlier rows. A change between two reads can skip or repeat a row. So `page` ends at 1 000, and a numbered list that passes
100 000 rows needs a new decision. `ReadNumbered` counts first. A page after the last one answers no rows and the true total.

Keyset:

- `ParseSort` checks the whitelist (D05). `ParseCursor` refuses a cursor of another sort or type before PostgreSQL sees it.
- `Finish` adds `(column, id) > (@seek_value, @seek_id)`, the order, and `LIMIT` with one extra row. The pair keeps rows with equal
  values.
- `Page` cuts the extra row and makes `next_cursor`.
- Each sort column is `NOT NULL` and has a `(company_id, column, id)` index.

The count and a search with few matches read all rows of the Company (D20). Check the plan as `hris_app` with realistic data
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
- Check what the lock protects again after the lock, in the transaction that writes (L001): the status, the hash, the role, or the session of
  the locked Account. An early check only saves work. Test it with a second transaction that holds the row while the call waits.
- The keys of the caller are not such a check. The `Authenticator` reads them once per request, so a revoke holds from the next request (ADR 0010).

## D15: A migration serves two releases

During a deploy, the old API still runs on the new schema. A dropped or renamed column breaks its requests, and a rollback has no
way back. Order: add the new column → write both → fill the old rows in batches → read the new one → remove the old one in a later
release. The rule starts with the first release.

- **An `UPDATE` of Company rows inside a migration changes nothing on a server.** `FORCE` binds the owner role too, and no Company
  is set, so it finds 0 rows and
  reports success. On a developer machine it works, because the owner there is a superuser.
- So filling old rows is a job (J02 to J12), with one `db.InCompany` per Company: 1 000 rows per transaction, in id order, and the
  progress
  in the data itself (`WHERE new_column IS NULL`). So it can stop and go on.
- `NOT NULL` or `VALIDATE` comes in a later migration, after a query shows that no old row is left.
- A new `CHECK` value of a status is such a change too: an old release must survive a row that has it.
- Who runs it, and in which order: `docs/conventions/operations.md` → Migrations with a running release.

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

- First statement: `SET LOCAL lock_timeout = '5s';`.
- A `CHECK` or a foreign key on a large table: `NOT VALID` in one migration, `VALIDATE CONSTRAINT` in the next. The validation
  blocks no
  read and no write.
- `NOT NULL` on a large table: PostgreSQL 18 takes `ADD CONSTRAINT x_nn NOT NULL col NOT VALID`, then `VALIDATE`.
- A `UNIQUE` rule on a large table: `CREATE UNIQUE INDEX CONCURRENTLY`, then `ADD CONSTRAINT … UNIQUE USING INDEX`.
- A column with a constant default is instant. A volatile default or a stored generated column rewrites the table under an
  exclusive lock.
- **`CREATE INDEX CONCURRENTLY` gets no `lock_timeout`.** It waits for old transactions and blocks nobody meanwhile. Tried on
  2026-12-31: with a limit of 1 second it failed and left an invalid index. Put it alone into a file with `-- +goose NO TRANSACTION`.
- After a failure, check `pg_index.indisvalid`, drop the index, and repeat.

## D18: The business day

**Why.** Indonesia has three zones: WIB, WITA, and WIT. 22:30 in Jakarta is 00:30 of the next day in Jayapura. A day taken from
the server
puts a clock-in on the wrong day, and the attendance and the pay of that day are wrong.

- Store the instant (`TIMESTAMPTZ`). Store the zone as an IANA name (`Asia/Jayapura`) with the thing that has a place. Which thing that
  is, the owner decides (ADR 0014, proposed).
- `localtime.DateIn(instant, zone)` gives the day. Store the result next to the instant (`business_date DATE`), with the zone that
  was used.
  A later change of the zone then does not move old records.
- A shift belongs to the day on which it starts. Match a clock-in to the planned start and end as instants, never by "same date".
- A range of days in a query: `localtime.Date.Bounds` gives two instants, and the query uses `>= @from AND < @to`. A function on
  the column
  (`occurred_at::date`, `AT TIME ZONE`) uses the session zone or no index.
- "Every night" means a night per zone: `../../../backend-jobs/references/schedules.md`.

Code and examples: `../../../backend-database/references/time-and-history.md`.

## D19: Facts that change on a date

**Why.** HR enters a transfer today that is valid from next month. With one column `division_id`, the change is too early, and the
report of
the last month shows the new division for ever.

One row per period, half open: `valid_from <= day AND (valid_to IS NULL OR valid_to > day)`. The constraint forbids an overlap,
also for two
parallel requests. Two different actions exist, each with its own operation: a **new period** from a date, and a **correction** of
a wrong
row. Pattern: `../../../backend-database/references/time-and-history.md`.

## D20: Operators under a policy

**Why.** PostgreSQL runs a function before the policy only when it is marked `LEAKPROOF`. Otherwise it reads all rows of the
Company and
filters them afterwards. It also ignores the statistics of the column, so the plan of a join can be far off. Nothing warns you: as a
superuser the same query is fast.

| Works in an index condition | Does not |
|---|---|
| `=`, `<`, `<=`, `>`, `>=`, `= ANY` on `text`, `uuid`, `bigint`, `integer`, `boolean`, `date`, `timestamptz`, `inet`, `bytea` | any operator on an ENUM, `numeric`, an array, `jsonb`, or a range |
| `^@` (starts with) on `text` | `LIKE`, `ILIKE`, trigram, full text search, `&&`, `@>` |
| the row comparison of the keyset cursor | a `date` column compared with a `timestamptz` value, a function such as `lower(x)` |

- A filter on an array or a label list → a child table, one row per value.
- An exact unique rule on normalized text → store the normalized text (`CHECK (email = lower(email))`).
- `numeric` is fine as a value that nobody filters by.
- Check an operator: `SELECT oprcode, proleakproof FROM pg_operator JOIN pg_proc p ON p.oid = oprcode WHERE oprname = '='`.
- The rule matters from some thousand rows per Company on. A master list with 200 rows may use anything.

## D21: Tables that grow with time

Attendance events and audit rows only grow. Index choice, partitions, vacuum settings, and retention:
`../../../backend-database/references/large-tables.md`.
