-- +goose Up

-- Delete strategy: hard, at a reset (a secret has no history). No company_id: it belongs to an Account.
-- secret is sealed with AES-256-GCM; last_step refuses a second use of a code.
CREATE TABLE second_factors (
    account_id   UUID NOT NULL CONSTRAINT second_factors_account_id_fk REFERENCES accounts (id),
    secret       BYTEA NOT NULL CONSTRAINT second_factors_secret_ck CHECK (octet_length(secret) BETWEEN 1 AND 200),
    confirmed_at TIMESTAMPTZ,
    last_step    BIGINT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT second_factors_pk PRIMARY KEY (account_id)
);
GRANT SELECT, INSERT, DELETE ON second_factors TO hris_app;
GRANT UPDATE (secret, confirmed_at, last_step, updated_at) ON second_factors TO hris_app;

-- Delete strategy: hard, at a use and at a reset. No company_id: it belongs to an Account.
CREATE TABLE recovery_codes (
    account_id UUID NOT NULL CONSTRAINT recovery_codes_account_id_fk REFERENCES accounts (id),
    code_hash  BYTEA NOT NULL CONSTRAINT recovery_codes_code_hash_ck CHECK (octet_length(code_hash) = 32),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT recovery_codes_pk PRIMARY KEY (account_id, code_hash)
);
GRANT SELECT, INSERT, DELETE ON recovery_codes TO hris_app;

-- Delete strategy: hard, by a job, 30 days after the end. No company_id: it belongs to an Account.
CREATE TABLE trusted_devices (
    id           UUID PRIMARY KEY,
    account_id   UUID NOT NULL CONSTRAINT trusted_devices_account_id_fk REFERENCES accounts (id),
    token_hash   BYTEA NOT NULL CONSTRAINT trusted_devices_token_hash_ck CHECK (octet_length(token_hash) = 32),
    label        TEXT NOT NULL CONSTRAINT trusted_devices_label_ck CHECK (char_length(label) BETWEEN 1 AND 200),
    last_used_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at   TIMESTAMPTZ NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT trusted_devices_token_hash_uq UNIQUE (token_hash),
    CONSTRAINT trusted_devices_expires_at_ck CHECK (expires_at > created_at)
);
CREATE INDEX trusted_devices_account_id_idx ON trusted_devices (account_id);
CREATE INDEX trusted_devices_expires_at_idx ON trusted_devices (expires_at);
GRANT SELECT, INSERT, DELETE ON trusted_devices TO hris_app;
GRANT UPDATE (last_used_at, updated_at) ON trusted_devices TO hris_app;

-- +goose Down
DROP TABLE trusted_devices;
DROP TABLE recovery_codes;
DROP TABLE second_factors;
