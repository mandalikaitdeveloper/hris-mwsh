-- +goose Up

-- Delete strategy: hard, by a job, 1 day after the end or the completion (docs/modules/company/data.md). One row is one
-- started transfer to the file storage (ADR 0024). platform/filestore owns it.
CREATE TABLE file_uploads (
    id            UUID PRIMARY KEY,
    company_id    UUID NOT NULL CONSTRAINT file_uploads_company_id_fk REFERENCES companies (id),
    account_id    UUID NOT NULL CONSTRAINT file_uploads_account_id_fk REFERENCES accounts (id),
    purpose       TEXT NOT NULL CONSTRAINT file_uploads_purpose_ck CHECK (purpose IN ('company_logo')),
    temporary_key TEXT NOT NULL CONSTRAINT file_uploads_temporary_key_ck CHECK (char_length(temporary_key) BETWEEN 1 AND 200),
    final_key     TEXT NOT NULL CONSTRAINT file_uploads_final_key_ck CHECK (char_length(final_key) BETWEEN 1 AND 200),
    content_type  TEXT NOT NULL CONSTRAINT file_uploads_content_type_ck CHECK (char_length(content_type) BETWEEN 1 AND 100),
    size_bytes    BIGINT NOT NULL CONSTRAINT file_uploads_size_bytes_ck CHECK (size_bytes > 0),
    expires_at    TIMESTAMPTZ NOT NULL,
    completed_at  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT file_uploads_expires_at_ck CHECK (expires_at > created_at),
    -- The keys are random, so their errors tell one Company nothing about another.
    CONSTRAINT file_uploads_temporary_key_uq UNIQUE (temporary_key),
    CONSTRAINT file_uploads_final_key_uq UNIQUE (final_key)
);
CREATE INDEX file_uploads_company_id_account_id_idx ON file_uploads (company_id, account_id);
CREATE INDEX file_uploads_account_id_idx ON file_uploads (account_id);
CREATE INDEX file_uploads_expires_at_idx ON file_uploads (expires_at);
ALTER TABLE file_uploads ENABLE ROW LEVEL SECURITY;
ALTER TABLE file_uploads FORCE ROW LEVEL SECURITY;
CREATE POLICY file_uploads_company ON file_uploads
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
GRANT SELECT, INSERT, DELETE ON file_uploads TO hris_app;
GRANT UPDATE (completed_at, updated_at) ON file_uploads TO hris_app;

-- +goose Down
DROP TABLE file_uploads;
