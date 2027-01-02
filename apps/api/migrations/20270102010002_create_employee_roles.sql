-- +goose Up
-- ADR 0031: the Jabatan belongs to the Employee, with dates. account_company_roles keeps the access of a person of another
-- Company only.
SET LOCAL lock_timeout = '5s';

-- Delete strategy: hard, only a row that has not started; a passed row is history (BR16). valid_to is the first day that is
-- no longer valid. Rights compare the instants with the time of the server (BR18), so no request looks for a zone.
CREATE TABLE employee_roles (
    id          UUID PRIMARY KEY,
    company_id  UUID NOT NULL,
    employee_id UUID NOT NULL,
    role_id     UUID NOT NULL,
    valid_from  DATE NOT NULL,
    valid_to    DATE CONSTRAINT employee_roles_dates_ck CHECK (valid_to > valid_from),
    starts_at   TIMESTAMPTZ NOT NULL,
    ends_at     TIMESTAMPTZ,
    span        DATERANGE GENERATED ALWAYS AS (
                    CASE WHEN valid_to <= valid_from THEN NULL ELSE daterange(valid_from, valid_to) END) STORED,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT employee_roles_end_ck CHECK (num_nonnulls(valid_to, ends_at) IN (0, 2)),
    CONSTRAINT employee_roles_company_id_id_uq UNIQUE (company_id, id),
    CONSTRAINT employee_roles_span_uq UNIQUE (company_id, employee_id, span WITHOUT OVERLAPS),
    CONSTRAINT employee_roles_company_id_employee_id_fk
        FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id),
    CONSTRAINT employee_roles_company_id_role_id_fk
        FOREIGN KEY (company_id, role_id) REFERENCES company_roles (company_id, id)
);
CREATE INDEX employee_roles_company_id_role_id_idx ON employee_roles (company_id, role_id);
ALTER TABLE employee_roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE employee_roles FORCE ROW LEVEL SECURITY;
CREATE POLICY employee_roles_company ON employee_roles
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
-- The rights of a request are read before a Company is set: the rows of the Employee that the set Account is bound to.
CREATE POLICY employee_roles_self ON employee_roles FOR SELECT
    USING ((company_id, employee_id) IN (
        SELECT bound.company_id, bound.employee_id FROM account_employees bound
        WHERE bound.account_id = (SELECT nullif(current_setting('app.account_id', true), '')::uuid)));
GRANT SELECT, INSERT, DELETE ON employee_roles TO hris_app;
GRANT UPDATE (role_id, valid_from, valid_to, starts_at, ends_at, updated_at) ON employee_roles TO hris_app;

-- The keys of both kinds of Jabatan show to the set Account (ADR 0025).
ALTER POLICY company_role_keys_self ON company_role_keys
    USING ((company_id, role_id) IN (
        SELECT held.company_id, held.role_id FROM account_company_roles held
        WHERE held.account_id = (SELECT nullif(current_setting('app.account_id', true), '')::uuid)
        UNION ALL
        SELECT own.company_id, own.role_id FROM employee_roles own
        JOIN account_employees bound ON bound.company_id = own.company_id AND bound.employee_id = own.employee_id
        WHERE bound.account_id = (SELECT nullif(current_setting('app.account_id', true), '')::uuid)));

-- +goose Down
SET LOCAL lock_timeout = '5s';
ALTER POLICY company_role_keys_self ON company_role_keys
    USING ((company_id, role_id) IN (
        SELECT held.company_id, held.role_id FROM account_company_roles held
        WHERE held.account_id = (SELECT nullif(current_setting('app.account_id', true), '')::uuid)));
DROP TABLE employee_roles;
