-- +goose Up

-- Delete strategy: hard, only an unused row (organization BR15). The audit log keeps the change.
CREATE TABLE divisions (
    id         UUID PRIMARY KEY,
    company_id UUID NOT NULL CONSTRAINT divisions_company_id_fk REFERENCES companies (id),
    parent_id  UUID CONSTRAINT divisions_parent_id_ck CHECK (parent_id <> id),
    name       TEXT NOT NULL CONSTRAINT divisions_name_ck CHECK (char_length(name) BETWEEN 1 AND 100),
    version    INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT divisions_company_id_id_uq UNIQUE (company_id, id),
    CONSTRAINT divisions_company_id_parent_id_fk FOREIGN KEY (company_id, parent_id) REFERENCES divisions (company_id, id)
);
-- NULLS NOT DISTINCT: two Divisions without a parent are siblings too (BR2). It also serves both foreign keys.
CREATE UNIQUE INDEX divisions_company_id_parent_id_name_uq
    ON divisions (company_id, parent_id, lower(name)) NULLS NOT DISTINCT;
ALTER TABLE divisions ENABLE ROW LEVEL SECURITY;
ALTER TABLE divisions FORCE ROW LEVEL SECURITY;
CREATE POLICY divisions_company ON divisions
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON divisions TO hris_app;
GRANT UPDATE (parent_id, name, version, updated_at) ON divisions TO hris_app;

-- Delete strategy: hard, only an unused row (BR15). No company_id: one ranked list of the Group (BR3).
CREATE TABLE positions (
    id         UUID PRIMARY KEY,
    name       TEXT NOT NULL CONSTRAINT positions_name_ck CHECK (char_length(name) BETWEEN 1 AND 100),
    rank       INTEGER NOT NULL CONSTRAINT positions_rank_ck CHECK (rank >= 1),
    version    INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- Deferrable, so one statement can give every row its new rank: the check runs at the end of the statement.
    CONSTRAINT positions_rank_uq UNIQUE (rank) DEFERRABLE INITIALLY IMMEDIATE
);
CREATE UNIQUE INDEX positions_name_uq ON positions (lower(name));
GRANT SELECT, INSERT, DELETE ON positions TO hris_app;
GRANT UPDATE (name, rank, version, updated_at) ON positions TO hris_app;

-- +goose Down
DROP TABLE positions;
DROP TABLE divisions;
