-- +goose Up
-- The Jam Kerja of a level (schedule BR10), from valid_from on. valid_to is the first day that is no longer valid. Delete
-- strategy: hard, only a row that has not started; a begun one is history.
CREATE TABLE work_hours_defaults (
    id            UUID PRIMARY KEY,
    company_id    UUID NOT NULL CONSTRAINT work_hours_defaults_company_id_fk REFERENCES companies (id),
    level         TEXT NOT NULL CONSTRAINT work_hours_defaults_level_ck
                      CHECK (level IN ('company', 'division', 'location_kind', 'role', 'employee')),
    division_id   UUID,
    location_kind TEXT CONSTRAINT work_hours_defaults_location_kind_ck
                      CHECK (location_kind IN ('office', 'store', 'warehouse', 'factory', 'other')),
    role_id       UUID,
    employee_id   UUID,
    work_hours_id UUID NOT NULL CONSTRAINT work_hours_defaults_work_hours_id_fk REFERENCES work_hours (id),
    valid_from    DATE NOT NULL,
    valid_to      DATE CONSTRAINT work_hours_defaults_period_ck CHECK (valid_to > valid_from),
    span          DATERANGE GENERATED ALWAYS AS (
                      CASE WHEN valid_to <= valid_from THEN NULL ELSE daterange(valid_from, valid_to) END) STORED,
    version       INTEGER NOT NULL DEFAULT 1,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT work_hours_defaults_target_ck CHECK (
        level NOT IN ('company', 'division', 'location_kind', 'role', 'employee') -- work_hours_defaults_level_ck refuses it
        OR (level = 'division') = (division_id IS NOT NULL) AND (level = 'location_kind') = (location_kind IS NOT NULL)
        AND (level = 'role') = (role_id IS NOT NULL) AND (level = 'employee') = (employee_id IS NOT NULL)),
    -- The target stands in one of four columns, and null is equal to nothing. So the rule compares one value for all.
    CONSTRAINT work_hours_defaults_span_ex EXCLUDE USING gist (
        company_id WITH =, level WITH =, (coalesce(division_id, role_id, employee_id, company_id)) WITH =,
        (coalesce(location_kind, '')) WITH =, span WITH &&),
    CONSTRAINT work_hours_defaults_company_id_division_id_fk
        FOREIGN KEY (company_id, division_id) REFERENCES divisions (company_id, id),
    CONSTRAINT work_hours_defaults_company_id_role_id_fk
        FOREIGN KEY (company_id, role_id) REFERENCES company_roles (company_id, id),
    CONSTRAINT work_hours_defaults_company_id_employee_id_fk
        FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id)
);
CREATE INDEX work_hours_defaults_work_hours_id_company_id_idx ON work_hours_defaults (work_hours_id, company_id);
CREATE INDEX work_hours_defaults_company_id_division_id_idx ON work_hours_defaults (company_id, division_id);
CREATE INDEX work_hours_defaults_company_id_role_id_idx ON work_hours_defaults (company_id, role_id);
CREATE INDEX work_hours_defaults_company_id_employee_id_idx ON work_hours_defaults (company_id, employee_id);
CREATE CONSTRAINT TRIGGER work_hours_defaults_owner_ck
    AFTER INSERT OR UPDATE OF company_id, work_hours_id ON work_hours_defaults
    FOR EACH ROW EXECUTE FUNCTION check_shared_owner('work_hours', 'work_hours_id', 'use');
ALTER TABLE work_hours_defaults ENABLE ROW LEVEL SECURITY;
ALTER TABLE work_hours_defaults FORCE ROW LEVEL SECURITY;
CREATE POLICY work_hours_defaults_company ON work_hours_defaults
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON work_hours_defaults TO hris_app;
GRANT UPDATE (work_hours_id, valid_to, version, updated_at) ON work_hours_defaults TO hris_app;

-- +goose Down
DROP TABLE work_hours_defaults;
