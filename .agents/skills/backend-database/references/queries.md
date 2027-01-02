# Query Patterns

The examples were run on 2026-12-30 with `sqlc` 1.32 and `pgx` 5.14, unless a line says otherwise.

## Fixed query: `queries.sql`

```sql
-- name: GetEmployee :one
SELECT * FROM employees WHERE company_id = @company_id AND id = @id;
```

```go
row, err := store.New(tx).GetEmployee(ctx, store.GetEmployeeParams{CompanyID: companyID, ID: id})
```

| Command | Result | "Nothing found" |
|---|---|---|
| `:one` | one row | `pgx.ErrNoRows` |
| `:many` | slice | empty, `nil` slice: `toDTO` code makes `[]` (G07) |
| `:exec` | – | no signal |
| `:execrows` | count | `0` |

| Need | Write |
|---|---|
| Parameter name | `@company_id`, or `sqlc.arg(company_id)` |
| Parameter that can be `NULL` | `sqlc.narg(note)` → pointer |
| Type that is not clear | `@days::int`, `@ids::uuid[]` |
| Column of an aggregate that is never `NULL` | `coalesce(sum(amount), 0)::bigint AS total` |
| Column from the right side of a `LEFT JOIN` | nullable in the result → pointer |

The types come from `sqlc.yaml`: `uuid.UUID`, `time.Time`, a pointer when nullable.

## Status

`CHECK (status IN ('active', 'suspended'))` gives a `string`. A new value replaces the constraint in one migration: `DROP
CONSTRAINT`, then
`ADD CONSTRAINT … NOT VALID`, then `VALIDATE` in the next one. Do not use an `ENUM` (D20). `sqlc` does not check a status literal;
the test of
the success case finds a typing error.

## Changing query: `repository.go`

`sqlc` cannot check a query with optional filters or a chosen sort. Use `pgx` with named arguments:

```go
args := pgx.NamedArgs{"company_id": companyID}
if in.Status != "" {
	sql += ` AND status = @status`
	args["status"] = in.Status
}
rows, err := tx.Query(ctx, pagination.Finish(sql, args, sort, seek, in.Limit), args)
// …
return pgx.CollectRows(rows, pgx.RowToStructByName[store.Employee])
```

A `paged` list of `hr-web` also answers the total (ADR 0028). `ReadNumbered` counts and reads the page:

```go
rows, total, err := pagination.ReadNumbered[listRow](ctx, tx, sql, args, sort, pagination.Number{Page: in.Page, Limit: in.Limit})
// …
return pagination.Numbered(rows, total, at, toDTO), nil
```

When the list has a CSV or a print, build the query once as a `report.Query` for both (`apps/api/internal/modules/company/repository_list.go`).

- Always `CollectRows` or `CollectOneRow`: they close the rows and check the last error. A forgotten `rows.Err()` turns a broken
  read into
  a short list.
- `pgx` sends a named argument that the text does not use without an error, and a missing one as `NULL`. The list test covers each
  filter.
- One filter with a fixed shape can stay in `queries.sql`: `(sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))`.

## Search

`full_name ILIKE @q` with `"%" + pagination.EscapeLike(q) + "%"` finds a part of a word and reads the rows of one Company. That is
right up to
some 100 000 rows. For a code or a number, prefer equality or a prefix: `number ^@ @q` uses the index `(company_id, number)` when the
column has the text order `C` or `C.UTF-8` (`docs/conventions/operations.md`), not with `id-x-icu`. Decision path:
`performance.md` → Search.

## Batch read (D09)

```sql
-- name: ListBalances :many
SELECT * FROM balances WHERE company_id = @company_id AND employee_id = ANY(@employee_ids::uuid[]);
```

Group the rows in a map, then walk the page and read the map. Two rows with the same key both need the value.

## Bulk write (D09)

```sql
-- name: InsertEmployees :execrows
INSERT INTO employees (id, company_id, division_id, number, full_name)
SELECT unnest(@ids::uuid[]), @company_id, unnest(@division_ids::uuid[]), unnest(@numbers::text[]), unnest(@full_names::text[])
ON CONFLICT (company_id, number) DO NOTHING;
```

One round trip for a chunk of 500 rows. All arrays have the same length; check that before the call, because a short one gives `NULL`.
`sqlc` 1.32 refuses the form `FROM unnest(a, b, c)` with several arrays. `tx.CopyFrom` does not work: PostgreSQL refuses `COPY
FROM` on a
table with row level security.

## Upsert

```sql
INSERT INTO balances (company_id, employee_id) VALUES (@company_id, @employee_id)
ON CONFLICT (company_id, employee_id) DO NOTHING;
```

`DO UPDATE` needs the `UPDATE` grant for its columns. `DO NOTHING RETURNING` gives no row for an existing one.

## Locks

| Lock | Use |
|---|---|
| `FOR UPDATE` | you will change the row, or decide on its values |
| `FOR SHARE` | the row must stay as it is until the commit |
| `FOR UPDATE SKIP LOCKED` | a cleanup job that takes what is free |
| `pg_advisory_xact_lock(hashtextextended(@key, 0))` | a rule over rows that do not exist yet |

Several rows: `ORDER BY id` before the lock.
