-- +goose Up
-- The role hris_app exists before the first migration (AGENTS.md → Local setup). It owns nothing.

-- Delete strategy: never by the application (S17). company_id is NULL for a Group change.
-- The foreign key of company_id comes with the companies table.
CREATE TABLE audit_logs (
    id         UUID PRIMARY KEY,
    company_id UUID,
    account_id UUID,
    session_id UUID,
    action     TEXT NOT NULL CONSTRAINT audit_logs_action_ck CHECK (action ~ '^[a-z_]+\.[a-z_]+$'),
    entity_id  UUID NOT NULL,
    changed    TEXT[] NOT NULL,
    details    JSONB NOT NULL,
    request_id TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX audit_logs_company_created_idx ON audit_logs (company_id, created_at, id);
CREATE INDEX audit_logs_entity_idx ON audit_logs (entity_id, created_at);
ALTER TABLE audit_logs ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_logs FORCE ROW LEVEL SECURITY;
-- IS NOT DISTINCT FROM: a Group entry has no Company and is visible only when no Company is set.
CREATE POLICY audit_logs_company ON audit_logs
    USING (company_id IS NOT DISTINCT FROM (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT ON audit_logs TO hris_app;

-- +goose Down
DROP TABLE audit_logs;
