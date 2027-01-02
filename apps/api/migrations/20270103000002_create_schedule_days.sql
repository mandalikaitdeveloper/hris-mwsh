-- +goose Up
-- The value of the calendar for one person and day (schedule BR13). It wins over the levels. Delete strategy: hard, by
-- "Ikut Jam Kerja" and by the erasure; schedule_day_changes keeps the change. About 365 rows per person with shifts in a
-- year: 730 000 for 2 000 people, far below the trigger for partitions (D21).
CREATE TABLE schedule_days (
    company_id    UUID NOT NULL,
    employee_id   UUID NOT NULL,
    work_date     DATE NOT NULL,
    value         TEXT NOT NULL,
    shift_id      UUID CONSTRAINT schedule_days_shift_id_fk REFERENCES work_shifts (id),
    start_time    TIME,
    end_time      TIME,
    ends_next_day BOOLEAN NOT NULL DEFAULT false, -- "selesai besok"
    break_minutes INTEGER,
    place         TEXT CONSTRAINT schedule_days_place_ck CHECK (place IN ('wfo', 'wfa')),
    version       INTEGER NOT NULL DEFAULT 1,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT schedule_days_pk PRIMARY KEY (company_id, employee_id, work_date),
    CONSTRAINT schedule_days_value_ck CHECK (CASE value
        WHEN 'shift' THEN shift_id IS NOT NULL AND num_nonnulls(start_time, end_time, break_minutes) = 0
        WHEN 'hours' THEN shift_id IS NULL AND num_nonnulls(start_time, end_time, break_minutes, place) = 4
        WHEN 'off' THEN num_nonnulls(shift_id, start_time, end_time, break_minutes, place) = 0
        WHEN 'place' THEN num_nonnulls(shift_id, start_time, end_time, break_minutes) = 0 AND place IS NOT NULL
        ELSE false END),
    CONSTRAINT schedule_days_hours_ck CHECK (num_nonnulls(start_time, end_time) IN (0, 2)
        AND (start_time IS NOT NULL OR NOT ends_next_day)
        AND end_time - start_time + CASE WHEN ends_next_day THEN interval '24 hours' ELSE interval '0' END
            BETWEEN interval '1 minute' AND interval '16 hours'),
    -- schedule_days_hours_ck refuses an end before the start, so this rule leaves it out.
    CONSTRAINT schedule_days_break_ck CHECK (break_minutes >= 0
        AND (end_time <= start_time AND NOT ends_next_day OR break_minutes * interval '1 minute'
            < end_time - start_time + CASE WHEN ends_next_day THEN interval '24 hours' ELSE interval '0' END)),
    CONSTRAINT schedule_days_company_id_employee_id_fk
        FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id)
);
CREATE INDEX schedule_days_company_id_work_date_idx ON schedule_days (company_id, work_date);
CREATE INDEX schedule_days_shift_id_idx ON schedule_days (shift_id);
CREATE CONSTRAINT TRIGGER schedule_days_owner_ck
    AFTER INSERT OR UPDATE OF company_id, shift_id ON schedule_days
    FOR EACH ROW EXECUTE FUNCTION check_shared_owner('work_shifts', 'shift_id', 'use');
ALTER TABLE schedule_days ENABLE ROW LEVEL SECURITY;
ALTER TABLE schedule_days FORCE ROW LEVEL SECURITY;
CREATE POLICY schedule_days_company ON schedule_days
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON schedule_days TO hris_app;
GRANT UPDATE (value, shift_id, start_time, end_time, ends_next_day, break_minutes, place, version, updated_at) ON
    schedule_days TO hris_app;

-- The history of the calendar: the old and the new value are copies on purpose. A null value means that the day followed
-- the levels. approved_by is the person who approved a change of the own begun day (BR35). Append-only: no UPDATE. Delete
-- strategy: hard, by the erasure, 10 years after the end of the employment. About one row per change of schedule_days; a
-- partition key would be created_at (D21).
CREATE TABLE schedule_day_changes (
    id                UUID PRIMARY KEY,
    company_id        UUID NOT NULL,
    employee_id       UUID NOT NULL,
    work_date         DATE NOT NULL,
    old_value         TEXT CONSTRAINT schedule_day_changes_old_value_ck CHECK (old_value IN ('shift', 'hours', 'off', 'place')),
    old_shift_id      UUID CONSTRAINT schedule_day_changes_old_shift_id_fk REFERENCES work_shifts (id),
    old_start_time    TIME,
    old_end_time      TIME,
    old_ends_next_day BOOLEAN NOT NULL DEFAULT false,
    old_break_minutes INTEGER,
    old_place         TEXT CONSTRAINT schedule_day_changes_old_place_ck CHECK (old_place IN ('wfo', 'wfa')),
    new_value         TEXT CONSTRAINT schedule_day_changes_new_value_ck CHECK (new_value IN ('shift', 'hours', 'off', 'place')),
    new_shift_id      UUID CONSTRAINT schedule_day_changes_new_shift_id_fk REFERENCES work_shifts (id),
    new_start_time    TIME,
    new_end_time      TIME,
    new_ends_next_day BOOLEAN NOT NULL DEFAULT false,
    new_break_minutes INTEGER,
    new_place         TEXT CONSTRAINT schedule_day_changes_new_place_ck CHECK (new_place IN ('wfo', 'wfa')),
    reason            TEXT CONSTRAINT schedule_day_changes_reason_ck CHECK (char_length(reason) BETWEEN 1 AND 500),
    changed_by        UUID NOT NULL CONSTRAINT schedule_day_changes_changed_by_fk REFERENCES accounts (id),
    approved_by       UUID CONSTRAINT schedule_day_changes_approved_by_fk REFERENCES accounts (id),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT schedule_day_changes_approver_ck CHECK (approved_by <> changed_by),
    CONSTRAINT schedule_day_changes_company_id_employee_id_fk
        FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id)
);
CREATE INDEX schedule_day_changes_company_id_employee_id_id_idx ON schedule_day_changes (company_id, employee_id, id);
CREATE INDEX schedule_day_changes_company_id_work_date_idx ON schedule_day_changes (company_id, work_date);
CREATE INDEX schedule_day_changes_old_shift_id_idx ON schedule_day_changes (old_shift_id);
CREATE INDEX schedule_day_changes_new_shift_id_idx ON schedule_day_changes (new_shift_id);
CREATE INDEX schedule_day_changes_changed_by_idx ON schedule_day_changes (changed_by);
CREATE INDEX schedule_day_changes_approved_by_idx ON schedule_day_changes (approved_by);
CREATE CONSTRAINT TRIGGER schedule_day_changes_old_owner_ck
    AFTER INSERT OR UPDATE OF company_id, old_shift_id ON schedule_day_changes
    FOR EACH ROW EXECUTE FUNCTION check_shared_owner('work_shifts', 'old_shift_id', 'use');
CREATE CONSTRAINT TRIGGER schedule_day_changes_new_owner_ck
    AFTER INSERT OR UPDATE OF company_id, new_shift_id ON schedule_day_changes
    FOR EACH ROW EXECUTE FUNCTION check_shared_owner('work_shifts', 'new_shift_id', 'use');
ALTER TABLE schedule_day_changes ENABLE ROW LEVEL SECURITY;
ALTER TABLE schedule_day_changes FORCE ROW LEVEL SECURITY;
CREATE POLICY schedule_day_changes_company ON schedule_day_changes
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON schedule_day_changes TO hris_app;

-- +goose Down
DROP TABLE schedule_day_changes;
DROP TABLE schedule_days;
