-- +goose Up

-- A move to another Company (BR25). The row belongs to the source: the policy hides it from the target. Delete strategy:
-- never. starts_at is the first day as an instant in the zone of the new main Location; the job compares it.
CREATE TABLE employee_transfers (
    id              UUID PRIMARY KEY,
    company_id      UUID NOT NULL,
    employee_id     UUID NOT NULL,
    to_company_id   UUID NOT NULL CONSTRAINT employee_transfers_to_company_id_ck CHECK (to_company_id <> company_id),
    new_employee_id UUID NOT NULL,
    start_date      DATE NOT NULL,
    starts_at       TIMESTAMPTZ NOT NULL,
    status          TEXT NOT NULL DEFAULT 'planned' CONSTRAINT employee_transfers_status_ck
                        CHECK (status IN ('planned', 'done', 'taken_back')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT employee_transfers_company_id_id_uq UNIQUE (company_id, id),
    CONSTRAINT employee_transfers_company_id_employee_id_fk
        FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id),
    CONSTRAINT employee_transfers_to_company_id_new_employee_id_fk
        FOREIGN KEY (to_company_id, new_employee_id) REFERENCES employees (company_id, id)
);
CREATE UNIQUE INDEX employee_transfers_planned_uq ON employee_transfers (company_id, employee_id) WHERE status = 'planned';
CREATE INDEX employee_transfers_company_id_status_starts_at_idx ON employee_transfers (company_id, status, starts_at);
CREATE INDEX employee_transfers_company_id_employee_id_idx ON employee_transfers (company_id, employee_id);
CREATE INDEX employee_transfers_to_company_id_new_employee_id_idx ON employee_transfers (to_company_id, new_employee_id);
ALTER TABLE employee_transfers ENABLE ROW LEVEL SECURITY;
ALTER TABLE employee_transfers FORCE ROW LEVEL SECURITY;
CREATE POLICY employee_transfers_company ON employee_transfers
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT ON employee_transfers TO hris_app;
GRANT UPDATE (status, updated_at) ON employee_transfers TO hris_app;

-- +goose Down
DROP TABLE employee_transfers;
