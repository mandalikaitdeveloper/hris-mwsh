-- +goose Up

-- Delete strategy: hard, by a job, 30 days after the end. No company_id: a session belongs to an Account.
-- password_at is the time when the person typed the password; a handoff copies it (BR9). Only an employee session
-- has no fixed end (BR7).
CREATE TABLE sessions (
    id           UUID PRIMARY KEY,
    account_id   UUID NOT NULL CONSTRAINT sessions_account_id_fk REFERENCES accounts (id),
    audience     TEXT NOT NULL CONSTRAINT sessions_audience_ck CHECK (audience IN ('hr', 'employee')),
    token_hash   BYTEA NOT NULL CONSTRAINT sessions_token_hash_ck CHECK (octet_length(token_hash) = 32),
    password_at  TIMESTAMPTZ NOT NULL,
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at   TIMESTAMPTZ,
    revoked_at   TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT sessions_token_hash_uq UNIQUE (token_hash),
    CONSTRAINT sessions_expires_at_ck CHECK (expires_at > created_at),
    CONSTRAINT sessions_audience_expires_at_ck CHECK (expires_at IS NOT NULL OR audience = 'employee')
);
CREATE INDEX sessions_account_id_idx ON sessions (account_id);
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);
GRANT SELECT, INSERT, DELETE ON sessions TO hris_app;
GRANT UPDATE (last_seen_at, revoked_at, updated_at) ON sessions TO hris_app;

-- Delete strategy: hard, by a job, 1 day after the end. No company_id: it belongs to an Account.
-- needs_password marks a handoff challenge that also asks for the password; password_at is the time that the new
-- session takes.
CREATE TABLE sign_in_challenges (
    id             UUID PRIMARY KEY,
    account_id     UUID NOT NULL CONSTRAINT sign_in_challenges_account_id_fk REFERENCES accounts (id),
    token_hash     BYTEA NOT NULL CONSTRAINT sign_in_challenges_token_hash_ck CHECK (octet_length(token_hash) = 32),
    kind           TEXT NOT NULL CONSTRAINT sign_in_challenges_kind_ck CHECK (kind IN ('code', 'setup')),
    attempts       INTEGER NOT NULL DEFAULT 0 CONSTRAINT sign_in_challenges_attempts_ck CHECK (attempts BETWEEN 0 AND 5),
    needs_password BOOLEAN NOT NULL DEFAULT false,
    password_at    TIMESTAMPTZ NOT NULL,
    expires_at     TIMESTAMPTZ NOT NULL,
    used_at        TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT sign_in_challenges_token_hash_uq UNIQUE (token_hash)
);
CREATE INDEX sign_in_challenges_account_id_idx ON sign_in_challenges (account_id);
CREATE INDEX sign_in_challenges_expires_at_idx ON sign_in_challenges (expires_at);
GRANT SELECT, INSERT, DELETE ON sign_in_challenges TO hris_app;
GRANT UPDATE (attempts, used_at, updated_at) ON sign_in_challenges TO hris_app;

-- +goose Down
DROP TABLE sign_in_challenges;
DROP TABLE sessions;
