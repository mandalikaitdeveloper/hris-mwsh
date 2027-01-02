-- +goose Up
-- The opening hours of a Location (schedule BR34). A weekday without a row is closed; weekday 1 is Monday. Delete strategy:
-- hard: the calendar only warns with them.
CREATE TABLE location_opening_hours (
    company_id      UUID NOT NULL,
    location_id     UUID NOT NULL,
    weekday         INTEGER NOT NULL CONSTRAINT location_opening_hours_weekday_ck CHECK (weekday BETWEEN 1 AND 7),
    opens_at        TIME NOT NULL,
    closes_at       TIME NOT NULL,
    closes_next_day BOOLEAN NOT NULL DEFAULT false, -- "sampai besok"
    version         INTEGER NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT location_opening_hours_pk PRIMARY KEY (company_id, location_id, weekday),
    CONSTRAINT location_opening_hours_hours_ck CHECK (closes_next_day = (closes_at <= opens_at)),
    CONSTRAINT location_opening_hours_company_id_location_id_fk
        FOREIGN KEY (company_id, location_id) REFERENCES locations (company_id, id) ON DELETE RESTRICT
);
ALTER TABLE location_opening_hours ENABLE ROW LEVEL SECURITY;
ALTER TABLE location_opening_hours FORCE ROW LEVEL SECURITY;
CREATE POLICY location_opening_hours_company ON location_opening_hours
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON location_opening_hours TO hris_app;
GRANT UPDATE (opens_at, closes_at, closes_next_day, version, updated_at) ON location_opening_hours TO hris_app;

-- The rest between two shifts (BR30). Without a row the service uses 11 hours. Delete strategy: never, one row per Company.
CREATE TABLE schedule_settings (
    company_id UUID NOT NULL CONSTRAINT schedule_settings_company_id_fk REFERENCES companies (id),
    rest_hours INTEGER NOT NULL DEFAULT 11 CONSTRAINT schedule_settings_rest_ck CHECK (rest_hours BETWEEN 0 AND 24),
    version    INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT schedule_settings_pk PRIMARY KEY (company_id)
);
ALTER TABLE schedule_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE schedule_settings FORCE ROW LEVEL SECURITY;
CREATE POLICY schedule_settings_company ON schedule_settings
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT ON schedule_settings TO hris_app;
GRANT UPDATE (rest_hours, version, updated_at) ON schedule_settings TO hris_app;

-- +goose Down
DROP TABLE schedule_settings;
DROP TABLE location_opening_hours;
