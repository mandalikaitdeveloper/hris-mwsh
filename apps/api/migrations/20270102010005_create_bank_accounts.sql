-- +goose Up

-- Fixed reference data without a company_id: every Company reads the same banks. Delete strategy: never by the
-- application, which may only read; a migration changes the rows. They come later, from an official list.
CREATE TABLE banks (
    code TEXT PRIMARY KEY CONSTRAINT banks_code_ck CHECK (char_length(code) BETWEEN 1 AND 20),
    name TEXT NOT NULL CONSTRAINT banks_name_ck CHECK (char_length(name) BETWEEN 1 AND 200)
             CONSTRAINT banks_name_uq UNIQUE
);
GRANT SELECT ON banks TO hris_app;

-- The account that is valid now. Delete strategy: hard, by the job of the erasure, 10 years after the last day (BR31).
CREATE TABLE employee_bank_accounts (
    company_id    UUID NOT NULL,
    employee_id   UUID NOT NULL,
    bank_code     TEXT NOT NULL CONSTRAINT employee_bank_accounts_bank_code_fk REFERENCES banks (code),
    sealed_number BYTEA NOT NULL CONSTRAINT employee_bank_accounts_sealed_number_ck
                      CHECK (octet_length(sealed_number) BETWEEN 1 AND 200),
    digest        BYTEA NOT NULL CONSTRAINT employee_bank_accounts_digest_ck CHECK (octet_length(digest) = 32),
    holder_name   TEXT NOT NULL CONSTRAINT employee_bank_accounts_holder_name_ck CHECK (char_length(holder_name) BETWEEN 1 AND 200),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT employee_bank_accounts_pk PRIMARY KEY (company_id, employee_id),
    CONSTRAINT employee_bank_accounts_digest_uq UNIQUE (company_id, bank_code, digest),
    CONSTRAINT employee_bank_accounts_company_id_employee_id_fk
        FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id)
);
CREATE INDEX employee_bank_accounts_bank_code_idx ON employee_bank_accounts (bank_code);
ALTER TABLE employee_bank_accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE employee_bank_accounts FORCE ROW LEVEL SECURITY;
CREATE POLICY employee_bank_accounts_company ON employee_bank_accounts
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON employee_bank_accounts TO hris_app;
GRANT UPDATE (bank_code, sealed_number, digest, holder_name, updated_at) ON employee_bank_accounts TO hris_app;

-- A proposal and its decision. Delete strategy: hard, by the job of the erasure (BR31). A proposal never changes its
-- number. decided_by is the person who approved or rejected; the audit log names who withdrew one.
CREATE TABLE bank_account_changes (
    id              UUID PRIMARY KEY,
    company_id      UUID NOT NULL,
    employee_id     UUID NOT NULL,
    bank_code       TEXT NOT NULL CONSTRAINT bank_account_changes_bank_code_fk REFERENCES banks (code),
    sealed_number BYTEA NOT NULL CONSTRAINT bank_account_changes_sealed_number_ck
                      CHECK (octet_length(sealed_number) BETWEEN 1 AND 200),
    digest        BYTEA NOT NULL CONSTRAINT bank_account_changes_digest_ck CHECK (octet_length(digest) = 32),
    holder_name   TEXT NOT NULL CONSTRAINT bank_account_changes_holder_name_ck CHECK (char_length(holder_name) BETWEEN 1 AND 200),
    reason          TEXT NOT NULL CONSTRAINT bank_account_changes_reason_ck
                        CHECK (reason IN ('account_closed', 'bank_changed', 'typo', 'other')),
    status          TEXT NOT NULL DEFAULT 'open' CONSTRAINT bank_account_changes_status_ck
                        CHECK (status IN ('open', 'approved', 'rejected', 'withdrawn')),
    proposed_by     UUID NOT NULL CONSTRAINT bank_account_changes_proposed_by_fk REFERENCES accounts (id),
    decided_by      UUID CONSTRAINT bank_account_changes_decided_by_fk REFERENCES accounts (id),
    decided_at      TIMESTAMPTZ,
    decision_reason TEXT CONSTRAINT bank_account_changes_decision_reason_ck
                        CHECK (char_length(decision_reason) BETWEEN 1 AND 500),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT bank_account_changes_decider_ck CHECK (decided_by <> proposed_by),
    CONSTRAINT bank_account_changes_decision_ck CHECK (CASE status
        WHEN 'open' THEN num_nonnulls(decided_by, decided_at, decision_reason) = 0
        WHEN 'approved' THEN num_nonnulls(decided_by, decided_at) = 2 AND decision_reason IS NULL
        WHEN 'rejected' THEN num_nonnulls(decided_by, decided_at, decision_reason) = 3
        WHEN 'withdrawn' THEN decided_at IS NOT NULL AND num_nonnulls(decided_by, decision_reason) = 0
        ELSE true END), -- bank_account_changes_status_ck refuses another status
    CONSTRAINT bank_account_changes_company_id_id_uq UNIQUE (company_id, id),
    CONSTRAINT bank_account_changes_company_id_employee_id_fk
        FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id)
);
CREATE UNIQUE INDEX bank_account_changes_open_uq ON bank_account_changes (company_id, employee_id) WHERE status = 'open';
CREATE UNIQUE INDEX bank_account_changes_open_digest_uq ON bank_account_changes (company_id, bank_code, digest)
    WHERE status = 'open';
CREATE INDEX bank_account_changes_company_id_status_created_at_idx
    ON bank_account_changes (company_id, status, created_at);
CREATE INDEX bank_account_changes_company_id_employee_id_idx ON bank_account_changes (company_id, employee_id);
CREATE INDEX bank_account_changes_bank_code_idx ON bank_account_changes (bank_code);
CREATE INDEX bank_account_changes_proposed_by_idx ON bank_account_changes (proposed_by);
CREATE INDEX bank_account_changes_decided_by_idx ON bank_account_changes (decided_by);
ALTER TABLE bank_account_changes ENABLE ROW LEVEL SECURITY;
ALTER TABLE bank_account_changes FORCE ROW LEVEL SECURITY;
CREATE POLICY bank_account_changes_company ON bank_account_changes
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON bank_account_changes TO hris_app;
GRANT UPDATE (status, decided_by, decided_at, decision_reason, updated_at) ON bank_account_changes TO hris_app;

-- +goose Down
DROP TABLE bank_account_changes;
DROP TABLE employee_bank_accounts;
DROP TABLE banks;
