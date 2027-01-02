-- +goose Up
-- The employment of an Employee: when (periods) and on which terms. WITHOUT OVERLAPS compares a UUID in a GiST index,
-- which needs btree_gist.
CREATE EXTENSION btree_gist;

-- Delete strategy: never (BR33). starts_at and ends_at are the days as instants, in the zone of the main Location of
-- that day (D18), and they stay as they were at the save. "Tutup sekarang" sets ends_at to the time of the action, so no
-- rule compares both instants.
CREATE TABLE employee_periods (
    id          UUID PRIMARY KEY,
    company_id  UUID NOT NULL,
    employee_id UUID NOT NULL,
    start_date  DATE NOT NULL,
    last_day    DATE CONSTRAINT employee_periods_last_day_ck CHECK (last_day >= start_date),
    end_reason  TEXT CONSTRAINT employee_periods_end_reason_ck CHECK (end_reason IN (
                    'resigned', 'contract_ended', 'work_completed', 'mutual_agreement', 'retired', 'deceased',
                    'long_illness', 'absconded', 'violation', 'detained', 'efficiency', 'company_closed',
                    'court_ruling', 'never_started', 'transferred')),
    starts_at   TIMESTAMPTZ NOT NULL,
    ends_at     TIMESTAMPTZ,
    -- Null only for days that the check of last_day refuses: daterange itself would fail first, without a name.
    span        DATERANGE GENERATED ALWAYS AS (
                    CASE WHEN last_day < start_date THEN NULL ELSE daterange(start_date, last_day, '[]') END) STORED,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT employee_periods_end_ck CHECK (num_nonnulls(last_day, end_reason, ends_at) IN (0, 3)),
    CONSTRAINT employee_periods_company_id_id_uq UNIQUE (company_id, id),
    CONSTRAINT employee_periods_span_uq UNIQUE (company_id, employee_id, span WITHOUT OVERLAPS),
    CONSTRAINT employee_periods_company_id_employee_id_fk
        FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id)
);
CREATE INDEX employee_periods_company_id_ends_at_idx ON employee_periods (company_id, ends_at);
ALTER TABLE employee_periods ENABLE ROW LEVEL SECURITY;
ALTER TABLE employee_periods FORCE ROW LEVEL SECURITY;
CREATE POLICY employee_periods_company ON employee_periods
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT ON employee_periods TO hris_app;
GRANT UPDATE (start_date, last_day, end_reason, starts_at, ends_at, updated_at) ON employee_periods TO hris_app;

-- Delete strategy: never (BR33). valid_from and valid_to are the days on which the kind holds; valid_to is the first day
-- that is no longer valid. end_date is the last day that was agreed: the employment goes on after it until HR acts, and
-- somebody may leave before it.
CREATE TABLE employee_terms (
    id                  UUID PRIMARY KEY,
    company_id          UUID NOT NULL,
    employee_id         UUID NOT NULL,
    period_id           UUID NOT NULL,
    extends_id          UUID, -- the contract that this one extends (BR13)
    kind                TEXT NOT NULL CONSTRAINT employee_terms_kind_ck
                            CHECK (kind IN ('permanent', 'contract', 'daily', 'internship', 'outsourcing')),
    valid_from          DATE NOT NULL,
    valid_to            DATE,
    end_date            DATE,
    probation_end_date  DATE,
    vendor_name         TEXT CONSTRAINT employee_terms_vendor_name_ck CHECK (char_length(vendor_name) BETWEEN 1 AND 200),
    registration_number TEXT CONSTRAINT employee_terms_registration_number_ck
                            CHECK (char_length(registration_number) BETWEEN 1 AND 100),
    registered_on       DATE,
    span                DATERANGE GENERATED ALWAYS AS (
                            CASE WHEN valid_to <= valid_from THEN NULL ELSE daterange(valid_from, valid_to) END) STORED,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT employee_terms_dates_ck
        CHECK (valid_to > valid_from AND end_date >= valid_from AND probation_end_date >= valid_from),
    CONSTRAINT employee_terms_vendor_ck CHECK ((kind = 'outsourcing') = (vendor_name IS NOT NULL)),
    CONSTRAINT employee_terms_end_ck CHECK (kind NOT IN ('contract', 'internship') OR end_date IS NOT NULL),
    CONSTRAINT employee_terms_probation_ck CHECK (kind = 'permanent' OR probation_end_date IS NULL),
    CONSTRAINT employee_terms_company_id_id_uq UNIQUE (company_id, id),
    CONSTRAINT employee_terms_span_uq UNIQUE (company_id, employee_id, span WITHOUT OVERLAPS),
    CONSTRAINT employee_terms_company_id_employee_id_fk
        FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id),
    CONSTRAINT employee_terms_company_id_period_id_fk
        FOREIGN KEY (company_id, period_id) REFERENCES employee_periods (company_id, id),
    CONSTRAINT employee_terms_company_id_extends_id_fk
        FOREIGN KEY (company_id, extends_id) REFERENCES employee_terms (company_id, id)
);
CREATE INDEX employee_terms_company_id_end_date_idx ON employee_terms (company_id, end_date);
CREATE INDEX employee_terms_company_id_period_id_idx ON employee_terms (company_id, period_id);
CREATE INDEX employee_terms_company_id_extends_id_idx ON employee_terms (company_id, extends_id);
ALTER TABLE employee_terms ENABLE ROW LEVEL SECURITY;
ALTER TABLE employee_terms FORCE ROW LEVEL SECURITY;
CREATE POLICY employee_terms_company ON employee_terms
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT ON employee_terms TO hris_app;
GRANT UPDATE (extends_id, kind, valid_from, valid_to, end_date, probation_end_date, vendor_name, registration_number,
    registered_on, updated_at) ON employee_terms TO hris_app;

-- +goose Down
DROP TABLE employee_terms;
DROP TABLE employee_periods;
DROP EXTENSION btree_gist;
