# Query Performance and Indexes

## Read the plan first

```sql
BEGIN;
SET LOCAL ROLE hris_app;
SELECT set_config('app.company_id', '<company id>', true);
EXPLAIN (ANALYZE, BUFFERS) <the query with real values>;
ROLLBACK;
```

As a superuser the policy is not part of the plan, so measure as `hris_app`. Use a realistic amount of rows and run `ANALYZE` after a
bulk insert. Look for a `Seq Scan` on a large table, row estimates that are far off, a sort on disk, and a filter that removes most rows.

## Index design (D02)

| Query | Index |
|---|---|
| foreign key | `(company_id, <ref>_id)` |
| `company_id = … AND status = … ORDER BY created_at, id` | `(company_id, status, created_at, id)` |
| list by a sort column | `(company_id, <column>, id)`; it serves both directions |
| rare status in a large table | partial: `(company_id, updated_at) WHERE status = 'pending'` |
| `LIKE`, `ILIKE` | none on a table with a policy, see below |
| soft-delete table | each normal index partial: `WHERE deleted_at IS NULL` |
| overlap of dates | GiST on the `daterange` |

Each index slows writes. Add one for a real query. `pg_stat_user_indexes.idx_scan` shows an unused one.

## Policy cost

The policy adds `company_id = (SELECT …)`. PostgreSQL computes the value once, and the query filter uses the index that starts with
`company_id`. A page of a keyset list stays an index range (measured: 25 buffers for 21 rows out of 60 000).

An operator that is not `LEAKPROOF` runs only after the policy, never as an index condition. `=`, `<`, and `>` on text, numbers, times, and
UUIDs are leakproof. `LIKE`, `ILIKE`, and the trigram operators are not. Measured on PostgreSQL 18.4 with 3 × 60 000 rows: a trigram index, also
one with `company_id` through `btree_gin`, served the superuser in 2 ms and was never used for `hris_app`, which needed 140 ms.

That is fine for some 10 000 employees per Company. When a search is really too slow, ask the owner. The choices are a search table
without personal data, or a superuser who marks the operator function as `LEAKPROOF`. The second one weakens ADR 0009 and needs an ADR.

## Usual fixes

- A query per row → `= ANY(@ids)` (D09).
- `OFFSET` → keyset (D10).
- `count(*)` for each page → no total (ADR 0004).
- A function on an indexed column → an index on the expression, or a normalized column.
- A large report → a summary table that a job fills.

## Pool

`DB_MAX_CONNS` per process, default 10. All processes, the River listener, the live listener, and the tests stay below 80% of
`max_connections`. A transaction holds one connection for its whole life: keep it short. `pool.Stat()` shows the waits.
