-- +goose Up

-- Delete strategy: hard, by a job, 30 days after the end. No company_id: it belongs to an Account.
-- The open-link rule does not know the time, so a new link first voids each open one, an expired one too.
CREATE TABLE access_links (
    id         UUID PRIMARY KEY,
    account_id UUID NOT NULL CONSTRAINT access_links_account_id_fk REFERENCES accounts (id),
    token_hash BYTEA NOT NULL CONSTRAINT access_links_token_hash_ck CHECK (octet_length(token_hash) = 32),
    purpose    TEXT NOT NULL CONSTRAINT access_links_purpose_ck CHECK (purpose IN ('activate', 'reset')),
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    voided_at  TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT access_links_token_hash_uq UNIQUE (token_hash),
    CONSTRAINT access_links_used_at_voided_at_ck CHECK (used_at IS NULL OR voided_at IS NULL)
);
CREATE UNIQUE INDEX access_links_account_id_open_uq ON access_links (account_id)
    WHERE used_at IS NULL AND voided_at IS NULL;
-- The partial index above does not serve the foreign key for the closed links.
CREATE INDEX access_links_account_id_idx ON access_links (account_id);
CREATE INDEX access_links_expires_at_idx ON access_links (expires_at);
GRANT SELECT, INSERT, DELETE ON access_links TO hris_app;
GRANT UPDATE (used_at, voided_at, updated_at) ON access_links TO hris_app;

-- Delete strategy: hard, by a job, 1 day after the end. No company_id: it belongs to a session.
CREATE TABLE handoff_keys (
    id         UUID PRIMARY KEY,
    session_id UUID NOT NULL CONSTRAINT handoff_keys_session_id_fk REFERENCES sessions (id),
    token_hash BYTEA NOT NULL CONSTRAINT handoff_keys_token_hash_ck CHECK (octet_length(token_hash) = 32),
    audience   TEXT NOT NULL CONSTRAINT handoff_keys_audience_ck CHECK (audience IN ('hr', 'employee')),
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT handoff_keys_token_hash_uq UNIQUE (token_hash)
);
CREATE INDEX handoff_keys_session_id_idx ON handoff_keys (session_id);
CREATE INDEX handoff_keys_expires_at_idx ON handoff_keys (expires_at);
GRANT SELECT, INSERT, DELETE ON handoff_keys TO hris_app;
GRANT UPDATE (used_at, updated_at) ON handoff_keys TO hris_app;

-- +goose Down
DROP TABLE handoff_keys;
DROP TABLE access_links;
