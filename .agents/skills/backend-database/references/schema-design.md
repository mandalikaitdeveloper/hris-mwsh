# Schema Design

Read this before the migration of a new table or a big schema change. It extends D02, D07, D11, D13, and D16. The result goes into
`docs/modules/<module>/data.md`.

## 1. Normal forms

Target: BCNF, or 3NF when BCNF needs a table that nothing reads. One row per table:

| Table | Determinants (keys) | Check | Form |
|---|---|---|---|

1. A column holds a list or JSON of values that you filter by → a child table, one row per value.
2. A column depends on a part of the key → its own table.
3. A column depends on a non-key column → move it. The name of a division does not belong in the employee table.
4. A value can be computed from others → do not store it.

Allowed exceptions, with the reason in the header comment:
- a snapshot that must not change later, for example a rule version that was valid at the posting;
- a total that SQL changes atomically (D08), backed by entries that prove it;
- a summary that a job fills.

**History by date.** Many facts of an employee are valid from a day on: division, position, salary. Ask in the design: does the
screen or a rule need the past value? Then the fact is a table with `valid_from`, and a constraint forbids overlaps
(`EXCLUDE USING gist` with a `daterange`; it needs the extension `btree_gist`). Do not overwrite a value that a past calculation used.

## 2. Columns and constraints

| Need | Use |
|---|---|
| Id | `UUID` from `uuid.NewV7()` |
| Time | `TIMESTAMPTZ`; a calendar date is `DATE` |
| Status | `ENUM`; the down part drops the type |
| Normalized text (email) | store it normalized, `CHECK (email = lower(email))` |
| Text of a user | `CHECK (char_length(x) BETWEEN a AND b)` |
| Counter | `INTEGER` with `CHECK (x >= 0)` |
| Order of times | `CHECK (ends_at > starts_at)` |
| Foreign key | `NO ACTION` by default; `CASCADE` only for rows that live and die with the parent |

- A code or an employee number is text, also when it has only digits: zeros at the start matter.
- A natural key is unique per Company: `UNIQUE (company_id, number)`.
- The composite foreign key needs `UNIQUE (company_id, id)` on the parent. It doubles no work: PostgreSQL uses it for the check.
- `JSONB` only for data without a fixed shape that you never filter by.

## 3. Time

- Compare with the database clock (`now()`), not with the clock of one API process.
- Slow down a frequent write with one condition: `… SET last_seen_at = now() WHERE id = @id AND last_seen_at < now() - interval '1 minute'`.
- Migrations hold no business data. A seed command uses `ON CONFLICT DO NOTHING`.

## 4. Hot path and storage

- A read on every request, such as the session, is one query over primary keys and unique indexes. Test its statement count.
- Do not index a column that changes often. An update without index changes is cheaper (HOT).
- A table that grows with time (attendance, audit, logs) names its future partition key in the header comment. PostgreSQL needs that
  key in the primary key and in each unique index, so decide it now. Do not partition before a measurement.

## 5. Grants and policies

- Migrations run as the owner. `hris_app` owns nothing, so a new table gives it nothing without a `GRANT`.
- Grant exactly the operations of the design: no `DELETE` for "never delete", `UPDATE` with a column list, no `TRUNCATE`.
- `SELECT … FOR UPDATE` and `FOR SHARE` need an `UPDATE` grant on one column at least.
- A sequence needs `GRANT USAGE`. UUID keys need none.
- A view runs with the rights of its owner and passes the policies. Create it `WITH (security_invoker = true)`, or do not use one.
- A `SECURITY DEFINER` function also runs as the owner. It needs a review and `SET search_path = pg_catalog, public`.
- The list of grants per table goes into the module `data.md`. A test proves the ones that protect history (S17, S13).

## 6. Split of migrations

One logical change per file, ordered by foreign keys. Create an enum in the file of its first table. The down part drops in reverse
order.
