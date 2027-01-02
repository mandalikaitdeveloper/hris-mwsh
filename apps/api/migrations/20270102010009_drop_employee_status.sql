-- +goose Up
-- The period decides whether an Employee works, so the status goes (docs/modules/employee/data.md). The Jabatan of an
-- Account is now the access of a person of another Company only (ADR 0031). The stored ones are invented data, and no
-- released data exists: cmd/seed builds the new model. On a server the policy hides every row from this DELETE, and no
-- row is there.
SET LOCAL lock_timeout = '5s';
ALTER TABLE employees DROP COLUMN status;
DELETE FROM account_company_roles;

-- +goose Down
-- The deleted rows do not come back.
SET LOCAL lock_timeout = '5s';
ALTER TABLE employees ADD COLUMN status TEXT NOT NULL DEFAULT 'active'
    CONSTRAINT employees_status_ck CHECK (status IN ('active', 'inactive'));
