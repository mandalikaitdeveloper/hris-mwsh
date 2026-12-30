# Tables That Grow with Time (D21)

Attendance events, audit rows, and logs of messages: rows are added all day, read by a range of time, and never changed. Example:
10 000 employees with 4
events on 300 days are 12 million rows a year. One PostgreSQL table handles that. Write into the header comment: rows per year,
retention, and
the future partition key.

## Indexes

Measured on 2026-12-31 with 5 million rows, 10 Companies, 250 days, as `hris_app`:

| Read | B-tree | BRIN on the time |
|---|---|---|
| one Company, one day (2 000 rows) | 1.2 ms, 265 pages | 4.9 ms, 387 pages |
| one employee, one month | 0.1 ms, 65 pages | 42 ms, 7 595 pages |
| size | 281 MB per index | 32 kB |

- Take the B-tree: `(company_id, employee_id, occurred_at)` for the person, and `(company_id, occurred_at, id)` for the day. Two
  indexes, not five.
- BRIN fits a table that only a job reads by time, and only while the rows arrive in the order of that column. An import of old
  days breaks it.
- The primary key is `uuid.NewV7()`: new keys go to the end of the index.

## Vacuum and statistics

A table that only grows still needs vacuum: it marks pages as all-visible, and only then an index-only scan skips the table. The
default waits for
20% new rows, which is weeks of data. Set it in the migration:

```sql
ALTER TABLE attendance_events SET (
    autovacuum_vacuum_insert_scale_factor = 0.02, autovacuum_analyze_scale_factor = 0.02);
```

The planner also learns the newest days only from `ANALYZE`. An old estimate of "today" gives a bad plan every morning.

## Partitions: add when

- a retention job deletes more than some million rows per run, or
- the table has more than 50 million rows, or its index no longer fits into memory and the p95 of its main read shows it.

These numbers are starting points, not limits of PostgreSQL. Before that, partitions only add work. What you must know when the
time comes (tried on 2026-12-31, except the last point
and the default partition, which come from the PostgreSQL manual):

- `PARTITION BY RANGE (occurred_at)`, one partition per month. The key is a part of the primary key and of each unique constraint.
  So a rule
  "one row per employee and shift" needs its own small table.
- The policy and the grants sit on the parent. **A partition has no policy of its own**: with a grant on it, `hris_app` read every
  Company. Never grant
  on a partition; the schema test checks it.
- A row without a partition is refused. `hris_app` cannot create one. So `cmd/migrate` creates the partitions of the next 3 months
  as the owner on a
  schedule of the server, and an alert fires when fewer than 2 future ones exist.
- Retention: `ALTER TABLE … DETACH PARTITION … CONCURRENTLY`, then `DROP TABLE`. It took milliseconds. It does not work with a
  default partition.
- An existing table becomes a partition of a new parent with `ATTACH PARTITION`. A `CHECK` with the same range, validated before,
  avoids the scan under lock.

## Duplicates

A phone sends an event again. A unique constraint over the natural key, for example `(company_id, employee_id, client_event_id)`,
drops the second one with
`ON CONFLICT DO NOTHING` (S11). Which events count as the same is a rule of the module.
