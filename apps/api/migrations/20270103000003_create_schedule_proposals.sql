-- +goose Up
-- A change of the own begun day that somebody else decides (schedule BR19, BR35). employee_id is the person who proposes; a
-- swap holds both people in its days. decided_by is the person who approved or rejected. Delete strategy: hard, by the
-- erasure, 10 years after the end of the employment.
CREATE TABLE schedule_proposals (
    id              UUID PRIMARY KEY,
    company_id      UUID NOT NULL,
    employee_id     UUID NOT NULL,
    kind            TEXT NOT NULL CONSTRAINT schedule_proposals_kind_ck CHECK (kind IN ('days', 'swap')),
    reason          TEXT NOT NULL CONSTRAINT schedule_proposals_reason_ck CHECK (char_length(reason) BETWEEN 1 AND 500),
    status          TEXT NOT NULL DEFAULT 'open' CONSTRAINT schedule_proposals_status_ck
                        CHECK (status IN ('open', 'approved', 'rejected', 'withdrawn')),
    proposed_by     UUID NOT NULL CONSTRAINT schedule_proposals_proposed_by_fk REFERENCES accounts (id),
    decided_by      UUID CONSTRAINT schedule_proposals_decided_by_fk REFERENCES accounts (id),
    decided_at      TIMESTAMPTZ,
    decision_reason TEXT CONSTRAINT schedule_proposals_decision_reason_ck CHECK (char_length(decision_reason) BETWEEN 1 AND 500),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT schedule_proposals_decider_ck CHECK (decided_by <> proposed_by),
    CONSTRAINT schedule_proposals_decision_ck CHECK (CASE status
        WHEN 'open' THEN num_nonnulls(decided_by, decided_at, decision_reason) = 0
        WHEN 'approved' THEN num_nonnulls(decided_by, decided_at) = 2 AND decision_reason IS NULL
        WHEN 'rejected' THEN num_nonnulls(decided_by, decided_at, decision_reason) = 3
        WHEN 'withdrawn' THEN decided_at IS NOT NULL AND num_nonnulls(decided_by, decision_reason) = 0
        ELSE true END), -- schedule_proposals_status_ck refuses another status
    CONSTRAINT schedule_proposals_company_id_id_status_uq UNIQUE (company_id, id, status),
    CONSTRAINT schedule_proposals_company_id_employee_id_fk
        FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id)
);
CREATE INDEX schedule_proposals_company_id_status_created_at_idx ON schedule_proposals (company_id, status, created_at);
CREATE INDEX schedule_proposals_company_id_employee_id_idx ON schedule_proposals (company_id, employee_id);
CREATE INDEX schedule_proposals_proposed_by_idx ON schedule_proposals (proposed_by);
CREATE INDEX schedule_proposals_decided_by_idx ON schedule_proposals (decided_by);
ALTER TABLE schedule_proposals ENABLE ROW LEVEL SECURITY;
ALTER TABLE schedule_proposals FORCE ROW LEVEL SECURITY;
CREATE POLICY schedule_proposals_company ON schedule_proposals
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON schedule_proposals TO hris_app;
GRANT UPDATE (status, decided_by, decided_at, decision_reason, updated_at) ON schedule_proposals TO hris_app;

-- The days of a proposal: the version that was read, null for an empty day, and the new value. 'default' asks to remove the
-- value. status is the one of the proposal: the key copies each change, so one partial index keeps one open proposal per
-- person and day. Delete strategy: with its proposal.
CREATE TABLE schedule_proposal_days (
    company_id    UUID NOT NULL,
    proposal_id   UUID NOT NULL,
    employee_id   UUID NOT NULL,
    work_date     DATE NOT NULL,
    status        TEXT NOT NULL DEFAULT 'open',
    old_version   INTEGER,
    value         TEXT NOT NULL,
    shift_id      UUID CONSTRAINT schedule_proposal_days_shift_id_fk REFERENCES work_shifts (id),
    start_time    TIME,
    end_time      TIME,
    ends_next_day BOOLEAN NOT NULL DEFAULT false, -- "selesai besok"
    break_minutes INTEGER,
    place         TEXT CONSTRAINT schedule_proposal_days_place_ck CHECK (place IN ('wfo', 'wfa')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT schedule_proposal_days_pk PRIMARY KEY (proposal_id, employee_id, work_date),
    CONSTRAINT schedule_proposal_days_value_ck CHECK (CASE value
        WHEN 'shift' THEN shift_id IS NOT NULL AND num_nonnulls(start_time, end_time, break_minutes) = 0
        WHEN 'hours' THEN shift_id IS NULL AND num_nonnulls(start_time, end_time, break_minutes, place) = 4
        WHEN 'off' THEN num_nonnulls(shift_id, start_time, end_time, break_minutes, place) = 0
        WHEN 'place' THEN num_nonnulls(shift_id, start_time, end_time, break_minutes) = 0 AND place IS NOT NULL
        WHEN 'default' THEN num_nonnulls(shift_id, start_time, end_time, break_minutes, place) = 0
        ELSE false END),
    CONSTRAINT schedule_proposal_days_hours_ck CHECK (num_nonnulls(start_time, end_time) IN (0, 2)
        AND (start_time IS NOT NULL OR NOT ends_next_day)
        AND end_time - start_time + CASE WHEN ends_next_day THEN interval '24 hours' ELSE interval '0' END
            BETWEEN interval '1 minute' AND interval '16 hours'),
    -- schedule_proposal_days_hours_ck refuses an end before the start, so this rule leaves it out.
    CONSTRAINT schedule_proposal_days_break_ck CHECK (break_minutes >= 0
        AND (end_time <= start_time AND NOT ends_next_day OR break_minutes * interval '1 minute'
            < end_time - start_time + CASE WHEN ends_next_day THEN interval '24 hours' ELSE interval '0' END)),
    CONSTRAINT schedule_proposal_days_company_id_proposal_id_status_fk
        FOREIGN KEY (company_id, proposal_id, status) REFERENCES schedule_proposals (company_id, id, status)
        ON UPDATE CASCADE ON DELETE CASCADE,
    CONSTRAINT schedule_proposal_days_company_id_employee_id_fk
        FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id)
);
CREATE UNIQUE INDEX schedule_proposals_open_uq ON schedule_proposal_days (company_id, employee_id, work_date) WHERE status = 'open';
CREATE INDEX schedule_proposal_days_company_id_proposal_id_status_idx
    ON schedule_proposal_days (company_id, proposal_id, status);
CREATE INDEX schedule_proposal_days_company_id_employee_id_work_date_idx
    ON schedule_proposal_days (company_id, employee_id, work_date);
CREATE INDEX schedule_proposal_days_shift_id_idx ON schedule_proposal_days (shift_id);
CREATE CONSTRAINT TRIGGER schedule_proposal_days_owner_ck
    AFTER INSERT OR UPDATE OF company_id, shift_id ON schedule_proposal_days
    FOR EACH ROW EXECUTE FUNCTION check_shared_owner('work_shifts', 'shift_id', 'use');
ALTER TABLE schedule_proposal_days ENABLE ROW LEVEL SECURITY;
ALTER TABLE schedule_proposal_days FORCE ROW LEVEL SECURITY;
CREATE POLICY schedule_proposal_days_company ON schedule_proposal_days
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT ON schedule_proposal_days TO hris_app;

-- +goose Down
DROP TABLE schedule_proposal_days;
DROP TABLE schedule_proposals;
