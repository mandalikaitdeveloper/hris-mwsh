-- +goose Up

-- Delete strategy: never (an Account becomes closed). No company_id: one Account opens both apps, and the Company
-- is not known before a session is proven. display_name is for an Account without an Employee.
CREATE TABLE accounts (
    id            UUID PRIMARY KEY,
    username      TEXT NOT NULL CONSTRAINT accounts_username_ck CHECK (username ~ '^[a-z]{3}$'),
    email         TEXT CONSTRAINT accounts_email_ck CHECK (email = lower(email) AND char_length(email) BETWEEN 3 AND 254),
    display_name  TEXT CONSTRAINT accounts_display_name_ck CHECK (char_length(display_name) BETWEEN 1 AND 200),
    password_hash TEXT CONSTRAINT accounts_password_hash_ck CHECK (char_length(password_hash) BETWEEN 1 AND 500),
    status        TEXT NOT NULL DEFAULT 'active' CONSTRAINT accounts_status_ck CHECK (status IN ('active', 'closed')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT accounts_username_uq UNIQUE (username),
    CONSTRAINT accounts_email_uq UNIQUE (email)
);
-- The UPDATE grant also allows the lock of the Account row.
GRANT SELECT ON accounts TO hris_app;
GRANT UPDATE (password_hash, status, updated_at) ON accounts TO hris_app;

-- Delete strategy: hard. The audit log keeps the change. The key on account_id alone says: one Employee per Account.
CREATE TABLE account_employees (
    account_id  UUID NOT NULL CONSTRAINT account_employees_account_id_fk REFERENCES accounts (id),
    company_id  UUID NOT NULL,
    employee_id UUID NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT account_employees_pk PRIMARY KEY (account_id),
    CONSTRAINT account_employees_company_id_employee_id_uq UNIQUE (company_id, employee_id),
    CONSTRAINT account_employees_company_id_employee_id_fk
        FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id)
);
ALTER TABLE account_employees ENABLE ROW LEVEL SECURITY;
ALTER TABLE account_employees FORCE ROW LEVEL SECURITY;
-- ADR 0015: the request learns its Company from the own row, before it may read the Employee.
CREATE POLICY account_employees_company ON account_employees
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY account_employees_self ON account_employees FOR SELECT
    USING (account_id = (SELECT nullif(current_setting('app.account_id', true), '')::uuid));
GRANT SELECT ON account_employees TO hris_app;

-- +goose Down
DROP TABLE account_employees;
DROP TABLE accounts;
