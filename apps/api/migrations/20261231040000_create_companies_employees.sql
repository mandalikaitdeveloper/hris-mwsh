-- +goose Up
-- companies and employees: the basic records that the sign-in needs. Their operations come with their own modules,
-- so hris_app only reads them.

-- Delete strategy: never (a Company becomes inactive). No company_id: this is the Company.
CREATE TABLE companies (
    id         UUID PRIMARY KEY,
    code       TEXT NOT NULL CONSTRAINT companies_code_ck CHECK (char_length(code) BETWEEN 1 AND 20),
    name       TEXT NOT NULL CONSTRAINT companies_name_ck CHECK (char_length(name) BETWEEN 1 AND 200),
    status     TEXT NOT NULL DEFAULT 'active' CONSTRAINT companies_status_ck CHECK (status IN ('active', 'inactive')),
    version    INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT companies_code_uq UNIQUE (code)
);
GRANT SELECT ON companies TO hris_app;

-- Delete strategy: never (an Employee becomes inactive).
CREATE TABLE employees (
    id         UUID PRIMARY KEY,
    company_id UUID NOT NULL CONSTRAINT employees_company_id_fk REFERENCES companies (id),
    number     TEXT NOT NULL CONSTRAINT employees_number_ck CHECK (char_length(number) BETWEEN 1 AND 50),
    name       TEXT NOT NULL CONSTRAINT employees_name_ck CHECK (char_length(name) BETWEEN 1 AND 200),
    -- Digits with the country code, for wa.me. Without a number, HR copies the access link by hand.
    phone      TEXT CONSTRAINT employees_phone_ck CHECK (phone ~ '^[1-9][0-9]{7,14}$'),
    status     TEXT NOT NULL DEFAULT 'active' CONSTRAINT employees_status_ck CHECK (status IN ('active', 'inactive')),
    version    INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT employees_company_id_id_uq UNIQUE (company_id, id),
    CONSTRAINT employees_company_id_number_uq UNIQUE (company_id, number)
);
ALTER TABLE employees ENABLE ROW LEVEL SECURITY;
ALTER TABLE employees FORCE ROW LEVEL SECURITY;
CREATE POLICY employees_company ON employees
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT ON employees TO hris_app;

SET LOCAL lock_timeout = '5s';
ALTER TABLE audit_logs ADD CONSTRAINT audit_logs_company_id_fk FOREIGN KEY (company_id) REFERENCES companies (id);

-- +goose Down
ALTER TABLE audit_logs DROP CONSTRAINT audit_logs_company_id_fk;
DROP TABLE employees;
DROP TABLE companies;
