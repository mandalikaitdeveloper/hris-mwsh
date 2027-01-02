-- +goose Up
-- The module employee writes its records (docs/modules/employee/data.md). Nobody deletes an Employee (BR33), so
-- hris_app gets no DELETE. The column status stays until the code of the sign-in reads the period.
SET LOCAL lock_timeout = '5s';

ALTER TABLE employees ADD COLUMN erased_at TIMESTAMPTZ; -- the time of the erasure (BR31)
-- BR2: fla-0007 and FLA-0007 are one number.
ALTER TABLE employees DROP CONSTRAINT employees_company_id_number_uq;
CREATE UNIQUE INDEX employees_company_id_number_uq ON employees (company_id, upper(number));
CREATE INDEX employees_company_id_name_id_idx ON employees (company_id, name, id);
GRANT INSERT ON employees TO hris_app;
GRANT UPDATE (number, name, phone, version, erased_at, updated_at) ON employees TO hris_app;

-- A new Employee gets a binding, and a move replaces it: the row of one Company goes, the row of the other one comes.
GRANT INSERT, DELETE ON account_employees TO hris_app;

-- Delete strategy: never, one row per Company. Without a row the service uses its own format.
CREATE TABLE employee_number_formats (
    company_id UUID NOT NULL CONSTRAINT employee_number_formats_company_id_fk REFERENCES companies (id),
    prefix     TEXT NOT NULL CONSTRAINT employee_number_formats_prefix_ck CHECK (char_length(prefix) <= 10),
    digits     INTEGER NOT NULL CONSTRAINT employee_number_formats_digits_ck CHECK (digits BETWEEN 3 AND 6),
    version    INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT employee_number_formats_pk PRIMARY KEY (company_id)
);
ALTER TABLE employee_number_formats ENABLE ROW LEVEL SECURITY;
ALTER TABLE employee_number_formats FORCE ROW LEVEL SECURITY;
CREATE POLICY employee_number_formats_company ON employee_number_formats
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT ON employee_number_formats TO hris_app;
GRANT UPDATE (prefix, digits, version, updated_at) ON employee_number_formats TO hris_app;

-- +goose Down
SET LOCAL lock_timeout = '5s';
DROP TABLE employee_number_formats;
REVOKE INSERT, DELETE ON account_employees FROM hris_app;
REVOKE INSERT ON employees FROM hris_app;
REVOKE UPDATE (number, name, phone, version, erased_at, updated_at) ON employees FROM hris_app;
DROP INDEX employees_company_id_name_id_idx;
DROP INDEX employees_company_id_number_uq;
ALTER TABLE employees ADD CONSTRAINT employees_company_id_number_uq UNIQUE (company_id, number);
ALTER TABLE employees DROP COLUMN erased_at;
