# Template 01: Migration and `queries.sql`

Compiled with `goose` 3.30 and `sqlc` 1.32 and run on PostgreSQL 18.4 on 2026-12-31. Rules: D01, D02, D07, D20, D11, D13, D16, S09.

## Example `division`: a master with soft delete

`migrations/20270101000200_create_divisions.sql`:

```sql
-- +goose Up
-- Example of a simple master.
-- Delete strategy: soft delete (D11). Archive after 30 days, purge the archive after 365 days.
CREATE TABLE divisions (
    id         UUID PRIMARY KEY,
    company_id UUID NOT NULL CONSTRAINT divisions_company_fk REFERENCES companies (id),
    code       TEXT NOT NULL CONSTRAINT divisions_code_ck CHECK (code ~ '^[A-Z0-9-]{1,32}$'),
    name       TEXT NOT NULL CONSTRAINT divisions_name_ck CHECK (char_length(name) BETWEEN 1 AND 200),
    version    INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    -- The target of composite foreign keys, so a child row never joins two Companies (S09).
    CONSTRAINT divisions_company_id_uq UNIQUE (company_id, id)
);
-- Active rows only: a deleted code is free again, and deleted rows never slow down a normal query.
CREATE UNIQUE INDEX divisions_code_active_uq ON divisions (company_id, code) WHERE deleted_at IS NULL;
-- One index per sort column of the list: the column, then id (D02, D10).
CREATE INDEX divisions_name_active_idx ON divisions (company_id, name, id) WHERE deleted_at IS NULL;
CREATE INDEX divisions_created_active_idx ON divisions (company_id, created_at, id) WHERE deleted_at IS NULL;
-- For the retention job only.
CREATE INDEX divisions_deleted_at_idx ON divisions (company_id, deleted_at) WHERE deleted_at IS NOT NULL;
ALTER TABLE divisions ENABLE ROW LEVEL SECURITY;
ALTER TABLE divisions FORCE ROW LEVEL SECURITY;
CREATE POLICY divisions_company ON divisions
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON divisions TO hris_app;
GRANT UPDATE (code, name, version, updated_at, deleted_at) ON divisions TO hris_app;

-- Cold storage: the same columns in the same order, then archived_at. No foreign keys.
CREATE TABLE divisions_deleted (
    id          UUID PRIMARY KEY,
    company_id  UUID NOT NULL,
    code        TEXT NOT NULL,
    name        TEXT NOT NULL,
    version     INTEGER NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL,
    deleted_at  TIMESTAMPTZ NOT NULL,
    archived_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX divisions_deleted_archived_at_idx ON divisions_deleted (company_id, archived_at);
ALTER TABLE divisions_deleted ENABLE ROW LEVEL SECURITY;
ALTER TABLE divisions_deleted FORCE ROW LEVEL SECURITY;
CREATE POLICY divisions_deleted_company ON divisions_deleted
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON divisions_deleted TO hris_app;

-- +goose Down
DROP TABLE divisions_deleted;
DROP TABLE divisions;
```

- Hard delete: drop `deleted_at`, the partial `WHERE` clauses, and the archive table. Keep the `DELETE` grant.
- Never delete: no `DELETE` grant, and a status column.
- The `CHECK` constraints repeat the limits of the DTO on purpose (D13).
- The `UPDATE` grant names the columns that the service changes. `company_id` and `created_at` cannot change.
- A table of the whole Group has no `company_id` and no policy. Say so in the header comment, with the reason.

`internal/modules/division/queries.sql`:

```sql
-- name: GetDivision :one
SELECT * FROM divisions WHERE company_id = @company_id AND id = @id AND deleted_at IS NULL;

-- name: InsertDivision :one
INSERT INTO divisions (id, company_id, code, name) VALUES (@id, @company_id, @code, @name) RETURNING *;

-- name: UpdateDivision :one
UPDATE divisions
SET code = @code, name = @name, version = version + 1, updated_at = now()
WHERE company_id = @company_id AND id = @id AND version = @version AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteDivision :execrows
UPDATE divisions SET deleted_at = now(), updated_at = now()
WHERE company_id = @company_id AND id = @id AND deleted_at IS NULL;

-- name: LockDivision :one
SELECT id FROM divisions WHERE company_id = @company_id AND id = @id AND deleted_at IS NULL FOR SHARE;

-- name: ArchiveDivisions :execrows
WITH moved AS (
    DELETE FROM divisions d
    WHERE d.company_id = @company_id AND d.id IN (
        SELECT t.id FROM divisions t
        WHERE t.company_id = @company_id
          AND t.deleted_at < now() - make_interval(days => @days::int)
          AND NOT EXISTS (SELECT 1 FROM employees e WHERE e.company_id = t.company_id AND e.division_id = t.id)
        ORDER BY t.deleted_at
        LIMIT @batch
        FOR UPDATE SKIP LOCKED
    )
    RETURNING d.*
)
INSERT INTO divisions_deleted SELECT moved.*, now() FROM moved;

-- name: PurgeDivisions :execrows
DELETE FROM divisions_deleted p
WHERE p.company_id = @company_id AND p.id IN (
    SELECT t.id FROM divisions_deleted t
    WHERE t.company_id = @company_id AND t.archived_at < now() - make_interval(days => @days::int)
    ORDER BY t.archived_at
    LIMIT @batch
);
```

`ArchiveDivisions` looks at `employees`: a guard for references is the one query that may name a foreign table (A02).

## Example `employee`: Company data with a status

`migrations/20270101000300_create_employees.sql`:

```sql
-- +goose Up
-- Example of Company data. Delete strategy: never; the status ends the use of a row (D11).
CREATE TABLE employees (
    id                UUID PRIMARY KEY,
    company_id        UUID NOT NULL CONSTRAINT employees_company_fk REFERENCES companies (id),
    division_id       UUID NOT NULL,
    number            TEXT NOT NULL CONSTRAINT employees_number_ck CHECK (char_length(number) BETWEEN 1 AND 32),
    full_name         TEXT NOT NULL CONSTRAINT employees_full_name_ck CHECK (char_length(full_name) BETWEEN 1 AND 200),
    -- Text, not an ENUM: the policy keeps an ENUM out of every index condition (D20).
    status            TEXT NOT NULL DEFAULT 'active' CONSTRAINT employees_status_ck CHECK (status IN ('active', 'suspended')),
    suspend_notice_at TIMESTAMPTZ,
    version           INTEGER NOT NULL DEFAULT 1,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- The target of composite foreign keys, so a child row never joins two Companies (S09).
    CONSTRAINT employees_company_id_uq UNIQUE (company_id, id),
    CONSTRAINT employees_number_uq UNIQUE (company_id, number),
    CONSTRAINT employees_division_fk FOREIGN KEY (company_id, division_id) REFERENCES divisions (company_id, id)
);
CREATE INDEX employees_company_name_idx ON employees (company_id, full_name, id);
CREATE INDEX employees_company_created_idx ON employees (company_id, created_at, id);
-- The filters of the list, then its default sort. The first one also serves the foreign key (D02).
CREATE INDEX employees_division_idx ON employees (company_id, division_id, full_name, id);
CREATE INDEX employees_status_idx ON employees (company_id, status, full_name, id);

ALTER TABLE employees ENABLE ROW LEVEL SECURITY;
ALTER TABLE employees FORCE ROW LEVEL SECURITY;
CREATE POLICY employees_company ON employees
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT ON employees TO hris_app;
GRANT UPDATE (division_id, number, full_name, status, suspend_notice_at, version, updated_at) ON employees TO hris_app;

-- +goose Down
DROP TABLE employees;
```

`internal/modules/employee/queries.sql`:

```sql
-- name: GetEmployee :one
SELECT * FROM employees WHERE company_id = @company_id AND id = @id;

-- name: InsertEmployee :one
INSERT INTO employees (id, company_id, division_id, number, full_name)
VALUES (@id, @company_id, @division_id, @number, @full_name)
RETURNING *;

-- name: UpdateEmployee :one
UPDATE employees
SET division_id = @division_id, number = @number, full_name = @full_name,
    version = version + 1, updated_at = now()
WHERE company_id = @company_id AND id = @id AND version = @version
RETURNING *;

-- name: SuspendEmployee :one
UPDATE employees
SET status = 'suspended', version = version + 1, updated_at = now()
WHERE company_id = @company_id AND id = @id AND status = 'active'
RETURNING *;

-- name: MarkSuspendNotice :execrows
UPDATE employees SET suspend_notice_at = now()
WHERE company_id = @company_id AND id = @id AND suspend_notice_at IS NULL;

-- name: LockEmployeeStatuses :many
SELECT id, status FROM employees
WHERE company_id = @company_id AND id = ANY(@ids::uuid[])
ORDER BY id
FOR UPDATE;

-- name: SuspendEmployees :exec
UPDATE employees
SET status = 'suspended', version = version + 1, updated_at = now()
WHERE company_id = @company_id AND id = ANY(@ids::uuid[]) AND status = 'active';
```

## Notes for `sqlc`

- Use named parameters (`@company_id`). A query with more than one parameter gets a struct with these names, so ids cannot be swapped
  (G17).
- `:one` returns `pgx.ErrNoRows` without a row. `:execrows` returns the count. `:many` needs a `LIMIT` or a bounded key list.
- Write the cast where the type is not clear: `@days::int`, `@ids::uuid[]`.
- `SELECT *` and `RETURNING *` are fine here: `sqlc` writes the column names into the generated query. Do not use `*` in
  `repository.go`.
- Add the block of the module to `sqlc.yaml`, then run `go tool sqlc generate`.
