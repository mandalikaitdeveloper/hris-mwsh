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
bulk insert. Look for a `Seq Scan` on a large table, row estimates that are far off, a sort on disk, and a filter that removes
most rows.

## Index design (D02, D20)

Order of the columns: `company_id`, the columns with `=`, the sort column, `id`. A range on another column than the sort stays a
filter.

| Query | Index |
|---|---|
| foreign key | `(company_id, <ref>_id)`; add the default sort and `id` when the list filters by it |
| list by a sort column | `(company_id, <column>, id)`; it serves both directions |
| `status = …`, sorted by name | `(company_id, status, full_name, id)` |
| one rare status of a large table | partial: `(company_id, created_at, id) WHERE status = 'pending'` |
| a range of days | `(company_id, <day>, id)`, and the list sorts by that day |
| soft-delete table | each normal index partial: `WHERE deleted_at IS NULL` |
| overlap of periods | the unique constraint `WITHOUT OVERLAPS` (D19) |

- Do not make an index per combination. Take the default list and the filters that the design names. The rest filters what an
  index found.
- The planner proves a partial index from the value. `pgx` sends a parameter, and PostgreSQL then plans with the real value: 12
  repeats of a
  prepared query kept the good plan. A plan forced to be generic lost the partial index.
- Each index slows writes. `pg_stat_user_indexes.idx_scan` shows an unused one.

## What the policy costs

The policy adds `company_id = (SELECT …)`. PostgreSQL computes the value once, and the filter of the query uses the index. A
`SELECT` around
`current_setting` is as fast as the bare call here; keep it, because it also holds for a function that is slow.

Measured on 2026-12-31 on PostgreSQL 18.4 as `hris_app`: 60 000 rows per Company, 3 Companies, warm cache, 21 rows of the list,
one developer
machine. Times change with the machine; the pages read do not.

| Filter, sorted by name | Without its index | With its index |
|---|---|---|
| rare status, `TEXT` | 1.9 ms, 3 626 pages | 0.05 ms, 5 pages |
| rare status, `ENUM` | 1.8 ms, 3 626 pages | **2.0 ms, 3 626 pages: the index is not used** |
| division | 0.4 ms, 1 012 pages | 0.05 ms, 5 pages |
| rare status and division, 5 rows in all | 20 ms, 8 280 pages | 0.13 ms, 301 pages |
| active, one division, 90 days of hire dates | 21 ms, 8 280 pages | 0.6 ms, 1 477 pages |
| 30 days, sorted by the day | 19 ms, 8 280 pages | 0.05 ms, 24 pages |

The planner expected 20 016 suspended rows for the `ENUM` and 314 for the `TEXT` column; 300 were there. A wrong estimate also
spoils joins. A partial
index with an `ENUM` in its condition does work, because the policy does not stop that proof.

## Search

| Step | When | How |
|---|---|---|
| 1 | default | `ILIKE '%…%'` in `db.ListRead`, with a `minLength` of 2 or 3. The database reads the rows of one Company |
| 2 | the search operation has a p95 above 200 ms on the server, or a Company has more than 100 000 searchable rows | a table of search words |

Step 1 took 27 to 46 ms for a rare text over 60 000 rows, and below 1 ms for a frequent one. It grows with the rows of the
Company. So a group with some
ten thousand employees stays at step 1. A trigram index does not help: it served the superuser in 0.1 ms and was never used for
`hris_app`.

**Step 2, the word table:**

```sql
-- Personal data: the words of a name. Delete strategy: hard, with the employee.
CREATE TABLE employee_search_terms (
    company_id  UUID NOT NULL,
    term        TEXT COLLATE "C" NOT NULL,
    employee_id UUID NOT NULL,
    PRIMARY KEY (company_id, term, employee_id),
    CONSTRAINT employee_search_terms_employee_fk FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id) ON DELETE CASCADE
);
CREATE INDEX employee_search_terms_employee_idx ON employee_search_terms (company_id, employee_id);
-- then the policy block of D16 and the grants SELECT, INSERT, DELETE

-- one condition per word of the search
AND id IN (SELECT employee_id FROM employee_search_terms WHERE company_id = @company_id AND term ^@ @word)
```

| Search over 60 000 rows | Time |
|---|---|
| rare word, or no match | 0.05 to 0.1 ms |
| frequent word start (about 3 900 matches) | 19 to 29 ms |
| two frequent words | 18 to 32 ms |

- **The behavior changes.** It finds the start of each word, not the middle: "tika" no longer finds "Kartika". Ask the owner first.
- The service replaces the words in the transaction that writes the name, and a job fills the old rows.
- Writer and search share one function: `norm.NFKD` of `golang.org/x/text/unicode/norm`, drop the marks (`unicode.Mn`), lower
  case, split at each
  character that is no letter and no digit.
- The words are personal data: same policy, same deletion, same retention as the name.
- A frequent start is not faster than step 1. Only a rare one is. So measure before you build it.
- An options endpoint follows the same path, with 20 rows and no cursor.

Marking an operator as `LEAKPROOF` by hand weakens ADR 0009 for the whole database. It needs an ADR.

## Usual fixes

- A query per row → `= ANY(@ids)` (D09).
- `OFFSET` by hand → `pagination.ReadNumbered` with its bounds, or keyset (D10).
- A slow `count(*)` of a numbered list → an index that serves the filter, then the mode `infinite` (ADR 0028).
- A function on an indexed column → an index on the expression, or a normalized column.
- A large report → a summary table that a job fills.

## Pool

| Process | Connections | Default |
|---|---|---|
| API | `DB_MAX_CONNS` | 10 |
| Worker | `DB_MAX_CONNS` + 4; the sum of `MaxWorkers` (10) stays below it (J08) | 14 |
| `migrate`, backup, a person with `psql` | about 5 | 5 |

During a deploy the old and the new processes run together: 2 × (10 + 14) + 5 = 53, below 80% of `max_connections` = 100. Count
again before you
add a process or raise a pool.

- A transaction holds one connection for its whole life: keep it short. A request never holds two.
- A bigger pool does not make a busy database faster. First look at `pool.Stat()`: `EmptyAcquireCount` and `EmptyAcquireWaitTime`
  grow when requests
  wait. Then find the slow statement. Raise the pool only when the CPU of the database is free.
- A pooler such as PgBouncer: add it when the processes need more than 80% of `max_connections`. `set_config(…, true)` works in
  its transaction
  mode; the listener of River and of `live-updates` needs a direct connection.
