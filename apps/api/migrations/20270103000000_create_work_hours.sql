-- +goose Up
-- ADR 0032: company_id is null for a Jam Kerja that every Company shares. In these five tables a Company reads its own and
-- the shared rows, and writes its own; the Group mode, without a Company, reads and writes the shared ones. The policy for
-- UPDATE shows the shared rows too, because SELECT ... FOR SHARE needs it: a save locks the Jam Kerja that it uses (D14).
-- WITH CHECK then refuses the change, and no grant names company_id, so a Company cannot take a shared row over.

-- A composite foreign key cannot compare a company_id that is null. This trigger replaces it: a part ('part') has the
-- same owner as its parent, and Company data ('use') points at the own or at a shared row. Arguments: the table of the
-- parent, the column with its id, and the rule. A reader that cannot see the parent gets the same refusal.
-- +goose StatementBegin
CREATE FUNCTION check_shared_owner() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = pg_catalog, public
AS $$
DECLARE
    parent UUID := (to_jsonb(NEW) ->> TG_ARGV[1])::uuid;
    allowed BOOLEAN;
BEGIN
    IF parent IS NULL THEN
        RETURN NULL;
    END IF;
    EXECUTE format('SELECT p.company_id IS NOT DISTINCT FROM $1 OR p.company_id IS NULL AND $2
        FROM %I p WHERE p.id = $3', TG_ARGV[0])
        INTO allowed USING NEW.company_id, TG_ARGV[2] = 'use', parent;
    IF allowed IS NOT TRUE THEN
        RAISE EXCEPTION 'the row of % belongs to another owner', TG_ARGV[0]
            USING ERRCODE = 'foreign_key_violation', CONSTRAINT = TG_NAME, TABLE = TG_TABLE_NAME;
    END IF;
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

-- Delete strategy: hard, only an unused row (schedule BR32): the keys of the later tables refuse; else inactive. Its parts
-- go with it. The way never changes.
CREATE TABLE work_hours (
    id         UUID PRIMARY KEY,
    company_id UUID CONSTRAINT work_hours_company_id_fk REFERENCES companies (id),
    name       TEXT NOT NULL CONSTRAINT work_hours_name_ck CHECK (char_length(name) BETWEEN 1 AND 100),
    way        TEXT NOT NULL CONSTRAINT work_hours_way_ck CHECK (way IN ('fixed', 'shift', 'flexible')),
    status     TEXT NOT NULL DEFAULT 'active' CONSTRAINT work_hours_status_ck CHECK (status IN ('active', 'inactive')),
    version    INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT work_hours_id_way_uq UNIQUE (id, way)
);
CREATE UNIQUE INDEX work_hours_name_uq ON work_hours (company_id, lower(name)) NULLS NOT DISTINCT;
ALTER TABLE work_hours ENABLE ROW LEVEL SECURITY;
ALTER TABLE work_hours FORCE ROW LEVEL SECURITY;
CREATE POLICY work_hours_read ON work_hours FOR SELECT
    USING (company_id IS NULL OR company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY work_hours_insert ON work_hours FOR INSERT
    WITH CHECK (company_id IS NOT DISTINCT FROM (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY work_hours_update ON work_hours FOR UPDATE
    USING (company_id IS NULL OR company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid))
    WITH CHECK (company_id IS NOT DISTINCT FROM (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY work_hours_delete ON work_hours FOR DELETE
    USING (company_id IS NOT DISTINCT FROM (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON work_hours TO hris_app;
GRANT UPDATE (name, status, version, updated_at) ON work_hours TO hris_app;

-- Delete strategy: hard, only a version that has not started; a begun one is history (BR9). valid_to is the first day that
-- is no longer valid. Jam Tetap repeats its weeks from first_monday; Bebas has one week and a target per day.
CREATE TABLE work_hours_versions (
    id                UUID PRIMARY KEY,
    company_id        UUID,
    work_hours_id     UUID NOT NULL,
    way               TEXT NOT NULL,
    weeks             INTEGER CONSTRAINT work_hours_versions_weeks_ck
                          CHECK (weeks BETWEEN 1 AND 4 AND (way = 'fixed') = (weeks IS NOT NULL)),
    first_monday      DATE CONSTRAINT work_hours_versions_anchor_ck
                          CHECK (extract(isodow FROM first_monday) = 1 AND (way = 'fixed') = (first_monday IS NOT NULL)),
    tolerance_minutes INTEGER NOT NULL DEFAULT 0 CONSTRAINT work_hours_versions_tolerance_ck
                          CHECK (tolerance_minutes BETWEEN 0 AND 240 AND (way = 'fixed' OR tolerance_minutes = 0)),
    target_minutes    INTEGER CONSTRAINT work_hours_versions_target_ck
                          CHECK (target_minutes BETWEEN 1 AND 960 AND (way = 'flexible') = (target_minutes IS NOT NULL)),
    valid_from        DATE NOT NULL,
    valid_to          DATE CONSTRAINT work_hours_versions_period_ck CHECK (valid_to > valid_from),
    span              DATERANGE GENERATED ALWAYS AS (
                          CASE WHEN valid_to <= valid_from THEN NULL ELSE daterange(valid_from, valid_to) END) STORED,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT work_hours_versions_span_uq UNIQUE (work_hours_id, span WITHOUT OVERLAPS),
    CONSTRAINT work_hours_versions_work_hours_id_way_fk
        FOREIGN KEY (work_hours_id, way) REFERENCES work_hours (id, way) ON DELETE CASCADE
);
CREATE INDEX work_hours_versions_work_hours_id_way_idx ON work_hours_versions (work_hours_id, way);
CREATE CONSTRAINT TRIGGER work_hours_versions_owner_ck
    AFTER INSERT OR UPDATE OF company_id, work_hours_id ON work_hours_versions
    FOR EACH ROW EXECUTE FUNCTION check_shared_owner('work_hours', 'work_hours_id', 'part');
ALTER TABLE work_hours_versions ENABLE ROW LEVEL SECURITY;
ALTER TABLE work_hours_versions FORCE ROW LEVEL SECURITY;
CREATE POLICY work_hours_versions_read ON work_hours_versions FOR SELECT
    USING (company_id IS NULL OR company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY work_hours_versions_insert ON work_hours_versions FOR INSERT
    WITH CHECK (company_id IS NOT DISTINCT FROM (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY work_hours_versions_update ON work_hours_versions FOR UPDATE
    USING (company_id IS NULL OR company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid))
    WITH CHECK (company_id IS NOT DISTINCT FROM (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY work_hours_versions_delete ON work_hours_versions FOR DELETE
    USING (company_id IS NOT DISTINCT FROM (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON work_hours_versions TO hris_app;
GRANT UPDATE (valid_to, updated_at) ON work_hours_versions TO hris_app;

-- A weekday without a row is a day off. Weekday 1 is Monday. A working day of Bebas has no hours (BR5). Delete strategy:
-- as its version.
CREATE TABLE work_hours_days (
    company_id    UUID,
    version_id    UUID NOT NULL CONSTRAINT work_hours_days_version_id_fk REFERENCES work_hours_versions (id) ON DELETE CASCADE,
    week          INTEGER NOT NULL CONSTRAINT work_hours_days_week_ck CHECK (week BETWEEN 1 AND 4),
    weekday       INTEGER NOT NULL CONSTRAINT work_hours_days_weekday_ck CHECK (weekday BETWEEN 1 AND 7),
    start_time    TIME,
    end_time      TIME,
    ends_next_day BOOLEAN NOT NULL DEFAULT false, -- "selesai besok"
    break_minutes INTEGER NOT NULL DEFAULT 0,
    place         TEXT NOT NULL CONSTRAINT work_hours_days_place_ck CHECK (place IN ('wfo', 'wfa')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT work_hours_days_pk PRIMARY KEY (version_id, week, weekday),
    CONSTRAINT work_hours_days_hours_ck CHECK (num_nonnulls(start_time, end_time) IN (0, 2)
        AND (start_time IS NOT NULL OR NOT ends_next_day)
        AND end_time - start_time + CASE WHEN ends_next_day THEN interval '24 hours' ELSE interval '0' END
            BETWEEN interval '1 minute' AND interval '16 hours'),
    -- work_hours_days_hours_ck refuses an end before the start, so this rule leaves it out.
    CONSTRAINT work_hours_days_break_ck CHECK (break_minutes >= 0
        AND (start_time IS NOT NULL OR break_minutes = 0)
        AND (end_time <= start_time AND NOT ends_next_day OR break_minutes * interval '1 minute'
            < end_time - start_time + CASE WHEN ends_next_day THEN interval '24 hours' ELSE interval '0' END))
);
CREATE CONSTRAINT TRIGGER work_hours_days_owner_ck
    AFTER INSERT OR UPDATE OF company_id, version_id ON work_hours_days
    FOR EACH ROW EXECUTE FUNCTION check_shared_owner('work_hours_versions', 'version_id', 'part');
ALTER TABLE work_hours_days ENABLE ROW LEVEL SECURITY;
ALTER TABLE work_hours_days FORCE ROW LEVEL SECURITY;
CREATE POLICY work_hours_days_read ON work_hours_days FOR SELECT
    USING (company_id IS NULL OR company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY work_hours_days_insert ON work_hours_days FOR INSERT
    WITH CHECK (company_id IS NOT DISTINCT FROM (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY work_hours_days_update ON work_hours_days FOR UPDATE
    USING (company_id IS NULL OR company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid))
    WITH CHECK (company_id IS NOT DISTINCT FROM (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY work_hours_days_delete ON work_hours_days FOR DELETE
    USING (company_id IS NOT DISTINCT FROM (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
-- The right on updated_at only allows the lock.
GRANT SELECT, INSERT, DELETE ON work_hours_days TO hris_app;
GRANT UPDATE (updated_at) ON work_hours_days TO hris_app;

-- Delete strategy: hard, only an unused shift (BR32); else inactive. The unique rule is checked at the end of a statement,
-- so two shifts can exchange their codes.
CREATE TABLE work_shifts (
    id            UUID PRIMARY KEY,
    company_id    UUID,
    work_hours_id UUID NOT NULL CONSTRAINT work_shifts_work_hours_id_fk REFERENCES work_hours (id) ON DELETE CASCADE,
    code          TEXT NOT NULL CONSTRAINT work_shifts_code_ck CHECK (char_length(code) BETWEEN 1 AND 20),
    code_key      TEXT NOT NULL GENERATED ALWAYS AS (lower(code)) STORED,
    name          TEXT NOT NULL CONSTRAINT work_shifts_name_ck CHECK (char_length(name) BETWEEN 1 AND 100),
    status        TEXT NOT NULL DEFAULT 'active' CONSTRAINT work_shifts_status_ck CHECK (status IN ('active', 'inactive')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT work_shifts_code_uq UNIQUE (work_hours_id, code_key) DEFERRABLE INITIALLY IMMEDIATE
);
CREATE CONSTRAINT TRIGGER work_shifts_owner_ck
    AFTER INSERT OR UPDATE OF company_id, work_hours_id ON work_shifts
    FOR EACH ROW EXECUTE FUNCTION check_shared_owner('work_hours', 'work_hours_id', 'part');
ALTER TABLE work_shifts ENABLE ROW LEVEL SECURITY;
ALTER TABLE work_shifts FORCE ROW LEVEL SECURITY;
CREATE POLICY work_shifts_read ON work_shifts FOR SELECT
    USING (company_id IS NULL OR company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY work_shifts_insert ON work_shifts FOR INSERT
    WITH CHECK (company_id IS NOT DISTINCT FROM (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY work_shifts_update ON work_shifts FOR UPDATE
    USING (company_id IS NULL OR company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid))
    WITH CHECK (company_id IS NOT DISTINCT FROM (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY work_shifts_delete ON work_shifts FOR DELETE
    USING (company_id IS NOT DISTINCT FROM (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON work_shifts TO hris_app;
GRANT UPDATE (code, name, status, updated_at) ON work_shifts TO hris_app;

-- Delete strategy: as work_hours_versions. A night shift belongs to the day on which it starts (BR16).
CREATE TABLE work_shift_versions (
    id            UUID PRIMARY KEY,
    company_id    UUID,
    shift_id      UUID NOT NULL CONSTRAINT work_shift_versions_shift_id_fk REFERENCES work_shifts (id) ON DELETE CASCADE,
    start_time    TIME NOT NULL,
    end_time      TIME NOT NULL,
    ends_next_day BOOLEAN NOT NULL DEFAULT false, -- "selesai besok"
    break_minutes INTEGER NOT NULL,
    tolerance_minutes INTEGER NOT NULL DEFAULT 0 CONSTRAINT work_shift_versions_tolerance_ck
                          CHECK (tolerance_minutes BETWEEN 0 AND 240),
    place         TEXT NOT NULL CONSTRAINT work_shift_versions_place_ck CHECK (place IN ('wfo', 'wfa')),
    valid_from    DATE NOT NULL,
    valid_to      DATE CONSTRAINT work_shift_versions_period_ck CHECK (valid_to > valid_from),
    span          DATERANGE GENERATED ALWAYS AS (
                      CASE WHEN valid_to <= valid_from THEN NULL ELSE daterange(valid_from, valid_to) END) STORED,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT work_shift_versions_span_uq UNIQUE (shift_id, span WITHOUT OVERLAPS),
    CONSTRAINT work_shift_versions_hours_ck CHECK (end_time - start_time + CASE WHEN ends_next_day THEN interval '24 hours' ELSE interval '0' END
            BETWEEN interval '1 minute' AND interval '16 hours'),
    -- work_shift_versions_hours_ck refuses an end before the start, so this rule leaves it out.
    CONSTRAINT work_shift_versions_break_ck CHECK (break_minutes >= 0
        AND (end_time <= start_time AND NOT ends_next_day OR break_minutes * interval '1 minute'
            < end_time - start_time + CASE WHEN ends_next_day THEN interval '24 hours' ELSE interval '0' END))
);
CREATE CONSTRAINT TRIGGER work_shift_versions_owner_ck
    AFTER INSERT OR UPDATE OF company_id, shift_id ON work_shift_versions
    FOR EACH ROW EXECUTE FUNCTION check_shared_owner('work_shifts', 'shift_id', 'part');
ALTER TABLE work_shift_versions ENABLE ROW LEVEL SECURITY;
ALTER TABLE work_shift_versions FORCE ROW LEVEL SECURITY;
CREATE POLICY work_shift_versions_read ON work_shift_versions FOR SELECT
    USING (company_id IS NULL OR company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY work_shift_versions_insert ON work_shift_versions FOR INSERT
    WITH CHECK (company_id IS NOT DISTINCT FROM (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY work_shift_versions_update ON work_shift_versions FOR UPDATE
    USING (company_id IS NULL OR company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid))
    WITH CHECK (company_id IS NOT DISTINCT FROM (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY work_shift_versions_delete ON work_shift_versions FOR DELETE
    USING (company_id IS NOT DISTINCT FROM (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON work_shift_versions TO hris_app;
GRANT UPDATE (valid_to, updated_at) ON work_shift_versions TO hris_app;

-- +goose Down
DROP TABLE work_shift_versions;
DROP TABLE work_shifts;
DROP TABLE work_hours_days;
DROP TABLE work_hours_versions;
DROP TABLE work_hours;
DROP FUNCTION check_shared_owner();
