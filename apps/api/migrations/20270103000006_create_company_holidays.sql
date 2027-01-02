-- +goose Up
-- What a Company does with a day of the Group, or a day off of its own (schedule BR26). holiday_date is the new date of a
-- moved day, or the date of an own one. Delete strategy: hard: without a row the Company follows the Group.
CREATE TABLE company_holidays (
    id           UUID PRIMARY KEY,
    company_id   UUID NOT NULL CONSTRAINT company_holidays_company_id_fk REFERENCES companies (id),
    holiday_id   UUID CONSTRAINT company_holidays_holiday_id_fk REFERENCES holidays (id),
    decision     TEXT NOT NULL,
    holiday_date DATE,
    name         TEXT CONSTRAINT company_holidays_name_ck CHECK (char_length(name) BETWEEN 1 AND 200),
    version      INTEGER NOT NULL DEFAULT 1,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT company_holidays_decision_ck CHECK (CASE decision
        WHEN 'off' THEN holiday_id IS NOT NULL AND num_nonnulls(holiday_date, name) = 0
        WHEN 'working' THEN holiday_id IS NOT NULL AND num_nonnulls(holiday_date, name) = 0
        WHEN 'moved' THEN num_nonnulls(holiday_id, holiday_date) = 2 AND name IS NULL
        WHEN 'own' THEN holiday_id IS NULL AND num_nonnulls(holiday_date, name) = 2
        ELSE false END),
    CONSTRAINT company_holidays_holiday_uq UNIQUE (company_id, holiday_id),
    CONSTRAINT company_holidays_date_uq UNIQUE (company_id, holiday_date)
);
CREATE INDEX company_holidays_holiday_id_idx ON company_holidays (holiday_id);
ALTER TABLE company_holidays ENABLE ROW LEVEL SECURITY;
ALTER TABLE company_holidays FORCE ROW LEVEL SECURITY;
CREATE POLICY company_holidays_company ON company_holidays
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON company_holidays TO hris_app;
GRANT UPDATE (decision, holiday_date, name, version, updated_at) ON company_holidays TO hris_app;

-- +goose Down
DROP TABLE company_holidays;
