-- +goose Up

-- CSV imports (ADR 0030, docs/modules/location/data.md → Import tables). platform/imports owns both tables.

-- Delete strategy: hard, by a job, 1 day after the upload when no run of it remains (location BR28). A batch with a
-- finished run stays. No company_id: it holds no data of a Company, only ids and the rows without a known Company.
CREATE TABLE import_batches (
    id              UUID PRIMARY KEY,
    module          TEXT NOT NULL CONSTRAINT import_batches_module_ck CHECK (module ~ '^[a-z][a-z_]{0,39}$'),
    created_by      UUID NOT NULL CONSTRAINT import_batches_created_by_fk REFERENCES accounts (id),
    company_ids     UUID[] NOT NULL CONSTRAINT import_batches_company_ids_ck CHECK (cardinality(company_ids) <= 100),
    rejected        JSONB NOT NULL DEFAULT '[]'
                        CONSTRAINT import_batches_rejected_ck CHECK (jsonb_typeof(rejected) = 'array'),
    wrong           INTEGER NOT NULL DEFAULT 0 CONSTRAINT import_batches_wrong_ck CHECK (wrong >= 0),
    wrong_on_update INTEGER NOT NULL DEFAULT 0
                        CONSTRAINT import_batches_wrong_on_update_ck CHECK (wrong_on_update >= 0),
    ignored_columns TEXT[] NOT NULL DEFAULT '{}'
                        CONSTRAINT import_batches_ignored_columns_ck CHECK (cardinality(ignored_columns) <= 20),
    ready           BOOLEAN NOT NULL DEFAULT false,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX import_batches_created_at_idx ON import_batches (created_at);
CREATE INDEX import_batches_created_by_idx ON import_batches (created_by);
GRANT SELECT, INSERT, DELETE ON import_batches TO hris_app;
GRANT UPDATE (wrong, wrong_on_update, ignored_columns, ready) ON import_batches TO hris_app;

-- Delete strategy: hard, by a job, 1 day after the upload for a run that nobody started; else never (location BR28).
-- A run that ended keeps its counts and no rows. One that failed with rows_changed keeps them for 7 days.
-- ignored_columns goes away with the rows.
CREATE TABLE import_runs (
    id              UUID PRIMARY KEY,
    company_id      UUID NOT NULL CONSTRAINT import_runs_company_id_fk REFERENCES companies (id),
    batch_id        UUID CONSTRAINT import_runs_batch_id_fk REFERENCES import_batches (id),
    module          TEXT NOT NULL CONSTRAINT import_runs_module_ck CHECK (module ~ '^[a-z][a-z_]{0,39}$'),
    status          TEXT NOT NULL DEFAULT 'previewed' CONSTRAINT import_runs_status_ck
                        CHECK (status IN ('previewed', 'pending', 'running', 'done', 'failed')),
    existing        TEXT NOT NULL DEFAULT 'skip'
                        CONSTRAINT import_runs_existing_ck CHECK (existing IN ('skip', 'update')),
    rows            BYTEA NOT NULL DEFAULT '',
    wrong           INTEGER NOT NULL DEFAULT 0 CONSTRAINT import_runs_wrong_ck CHECK (wrong >= 0),
    wrong_on_update INTEGER NOT NULL DEFAULT 0
                        CONSTRAINT import_runs_wrong_on_update_ck CHECK (wrong_on_update >= 0),
    ignored_columns TEXT[] NOT NULL DEFAULT '{}'
                        CONSTRAINT import_runs_ignored_columns_ck CHECK (cardinality(ignored_columns) <= 20),
    counts          JSONB NOT NULL DEFAULT '{}'
                        CONSTRAINT import_runs_counts_ck CHECK (jsonb_typeof(counts) = 'object'),
    failure         TEXT CONSTRAINT import_runs_failure_code_ck CHECK (failure ~ '^[a-z_]{1,40}$'),
    created_by      UUID NOT NULL CONSTRAINT import_runs_created_by_fk REFERENCES accounts (id),
    started_by      UUID CONSTRAINT import_runs_started_by_fk REFERENCES accounts (id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    finished_at     TIMESTAMPTZ,
    CONSTRAINT import_runs_company_id_id_uq UNIQUE (company_id, id),
    -- A run that left the preview has the Account that started it; the worker checks the right of that one.
    CONSTRAINT import_runs_started_by_ck CHECK ((status = 'previewed') = (started_by IS NULL)),
    CONSTRAINT import_runs_finished_at_ck CHECK ((status IN ('done', 'failed')) = (finished_at IS NOT NULL)),
    -- A failed run has a code. A preview can hold 'busy': its start met another import of the Company.
    CONSTRAINT import_runs_failure_ck CHECK (CASE status
        WHEN 'failed' THEN failure IS NOT NULL
        WHEN 'previewed' THEN failure IS NULL OR failure = 'busy'
        ELSE failure IS NULL END),
    -- The rows go away when the run ends (BR28), except after rows_changed (BR31).
    CONSTRAINT import_runs_rows_ck CHECK (status NOT IN ('done', 'failed') OR octet_length(rows) = 0
        OR (status = 'failed' AND failure IS NOT DISTINCT FROM 'rows_changed'))
);
-- One import of a module at a time in a Company.
CREATE UNIQUE INDEX import_runs_company_id_module_active_uq ON import_runs (company_id, module)
    WHERE status IN ('pending', 'running');
-- The schedule that ends a dead run.
CREATE INDEX import_runs_updated_at_active_idx ON import_runs (updated_at) WHERE status IN ('pending', 'running');
CREATE INDEX import_runs_batch_id_idx ON import_runs (batch_id);
CREATE INDEX import_runs_company_id_created_at_idx ON import_runs (company_id, created_at);
CREATE INDEX import_runs_created_by_idx ON import_runs (created_by);
CREATE INDEX import_runs_started_by_idx ON import_runs (started_by);
ALTER TABLE import_runs ENABLE ROW LEVEL SECURITY;
ALTER TABLE import_runs FORCE ROW LEVEL SECURITY;
CREATE POLICY import_runs_company ON import_runs
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON import_runs TO hris_app;
GRANT UPDATE (status, existing, rows, wrong, wrong_on_update, ignored_columns, counts, failure, updated_at,
    finished_at, started_by) ON import_runs TO hris_app;

-- +goose Down
DROP TABLE import_runs;
DROP TABLE import_batches;
