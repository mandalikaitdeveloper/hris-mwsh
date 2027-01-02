-- +goose Up
-- The holidays of the Group (schedule BR24 to BR28). These three tables have no company_id: every Company reads the list,
-- and only the Group mode and the sync write it. source_key and source_date are what the source said last; edited_at
-- is set when a person changed the day, and then no sync changes it. Delete strategy: never for a day of a source, because
-- the next sync would add it again: active is false then. Hard for a day that a person added and no Company decided about.
CREATE TABLE holidays (
    id           UUID PRIMARY KEY,
    holiday_date DATE NOT NULL,
    name         TEXT NOT NULL CONSTRAINT holidays_name_ck CHECK (char_length(name) BETWEEN 1 AND 200),
    kind         TEXT NOT NULL CONSTRAINT holidays_kind_ck CHECK (kind IN ('national', 'joint_leave')),
    active       BOOLEAN NOT NULL DEFAULT true,
    source       TEXT NOT NULL CONSTRAINT holidays_source_ck CHECK (source IN ('nager_date', 'public_calendar', 'manual')),
    source_key   TEXT,
    source_date  DATE,
    edited_at    TIMESTAMPTZ,
    version      INTEGER NOT NULL DEFAULT 1,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT holidays_source_key_ck CHECK (num_nonnulls(source_key, source_date) = CASE source WHEN 'manual' THEN 0 ELSE 2 END),
    CONSTRAINT holidays_source_uq UNIQUE (source, source_key)
);
-- Two holidays of a source can share a date. Without a key, one day per date and kind.
CREATE UNIQUE INDEX holidays_date_uq ON holidays (holiday_date, kind, source_key) NULLS NOT DISTINCT WHERE active;
CREATE INDEX holidays_holiday_date_idx ON holidays (holiday_date);
GRANT SELECT, INSERT, DELETE ON holidays TO hris_app;
GRANT UPDATE (holiday_date, name, active, source_date, edited_at, version, updated_at) ON holidays TO hris_app;

-- A day that the source moved, or that it no longer has (new_date is null). It waits for a person (BR25). Delete strategy:
-- never.
CREATE TABLE holiday_changes (
    id         UUID PRIMARY KEY,
    holiday_id UUID NOT NULL CONSTRAINT holiday_changes_holiday_id_fk REFERENCES holidays (id),
    new_date   DATE,
    status     TEXT NOT NULL DEFAULT 'open' CONSTRAINT holiday_changes_status_ck CHECK (status IN ('open', 'accepted', 'dismissed')),
    decided_by UUID CONSTRAINT holiday_changes_decided_by_fk REFERENCES accounts (id),
    decided_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT holiday_changes_decision_ck CHECK (CASE status
        WHEN 'open' THEN num_nonnulls(decided_by, decided_at) = 0
        WHEN 'accepted' THEN num_nonnulls(decided_by, decided_at) = 2
        WHEN 'dismissed' THEN num_nonnulls(decided_by, decided_at) = 2
        ELSE true END) -- holiday_changes_status_ck refuses another status
);
CREATE UNIQUE INDEX holiday_changes_open_uq ON holiday_changes (holiday_id) WHERE status = 'open';
CREATE INDEX holiday_changes_holiday_id_idx ON holiday_changes (holiday_id);
CREATE INDEX holiday_changes_decided_by_idx ON holiday_changes (decided_by);
GRANT SELECT, INSERT ON holiday_changes TO hris_app;
GRANT UPDATE (new_date, status, decided_by, decided_at, updated_at) ON holiday_changes TO hris_app;

-- One run of a source. started_by is null for the weekly run. failure is a code, never the answer of the source (S03).
-- Delete strategy: hard, by a job after 1 year. About 104 rows per year and the ones of the button.
CREATE TABLE holiday_syncs (
    id            UUID PRIMARY KEY,
    source        TEXT NOT NULL CONSTRAINT holiday_syncs_source_ck CHECK (source IN ('nager_date', 'public_calendar')),
    outcome       TEXT NOT NULL DEFAULT 'running' CONSTRAINT holiday_syncs_outcome_ck
                      CHECK (outcome IN ('running', 'succeeded', 'failed')),
    failure       TEXT CONSTRAINT holiday_syncs_failure_ck CHECK (char_length(failure) BETWEEN 1 AND 100),
    started_by    UUID CONSTRAINT holiday_syncs_started_by_fk REFERENCES accounts (id),
    started_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    ended_at      TIMESTAMPTZ,
    added_count   INTEGER NOT NULL DEFAULT 0,
    waiting_count INTEGER NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT holiday_syncs_counts_ck CHECK (added_count >= 0 AND waiting_count >= 0),
    CONSTRAINT holiday_syncs_end_ck CHECK ((outcome = 'running') = (ended_at IS NULL))
);
CREATE UNIQUE INDEX holiday_syncs_running_uq ON holiday_syncs (source) WHERE outcome = 'running';
CREATE INDEX holiday_syncs_source_started_at_idx ON holiday_syncs (source, started_at);
CREATE INDEX holiday_syncs_started_by_idx ON holiday_syncs (started_by);
GRANT SELECT, INSERT, DELETE ON holiday_syncs TO hris_app;
GRANT UPDATE (outcome, failure, ended_at, added_count, waiting_count, updated_at) ON holiday_syncs TO hris_app;

-- +goose Down
DROP TABLE holiday_syncs;
DROP TABLE holiday_changes;
DROP TABLE holidays;
