-- +goose Up

-- Delete strategy: hard, only a row that has not started; a passed row is history (BR17). valid_to is the first day that is
-- no longer valid.
CREATE TABLE employee_locations (
    id          UUID PRIMARY KEY,
    company_id  UUID NOT NULL,
    employee_id UUID NOT NULL,
    location_id UUID NOT NULL,
    is_main     BOOLEAN NOT NULL,
    valid_from  DATE NOT NULL,
    valid_to    DATE CONSTRAINT employee_locations_dates_ck CHECK (valid_to > valid_from),
    span        DATERANGE GENERATED ALWAYS AS (
                    CASE WHEN valid_to <= valid_from THEN NULL ELSE daterange(valid_from, valid_to) END) STORED,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT employee_locations_company_id_id_uq UNIQUE (company_id, id),
    CONSTRAINT employee_locations_span_uq UNIQUE (company_id, employee_id, location_id, span WITHOUT OVERLAPS),
    -- No unique constraint takes a condition, so the rule for the main rows is an exclusion.
    CONSTRAINT employee_locations_main_ex
        EXCLUDE USING gist (company_id WITH =, employee_id WITH =, span WITH &&) WHERE (is_main),
    CONSTRAINT employee_locations_company_id_employee_id_fk
        FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id),
    CONSTRAINT employee_locations_company_id_location_id_fk
        FOREIGN KEY (company_id, location_id) REFERENCES locations (company_id, id) ON DELETE RESTRICT
);
CREATE INDEX employee_locations_company_id_location_id_idx ON employee_locations (company_id, location_id);
ALTER TABLE employee_locations ENABLE ROW LEVEL SECURITY;
ALTER TABLE employee_locations FORCE ROW LEVEL SECURITY;
CREATE POLICY employee_locations_company ON employee_locations
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON employee_locations TO hris_app;
GRANT UPDATE (location_id, is_main, valid_from, valid_to, updated_at) ON employee_locations TO hris_app;

-- +goose Down
DROP TABLE employee_locations;
