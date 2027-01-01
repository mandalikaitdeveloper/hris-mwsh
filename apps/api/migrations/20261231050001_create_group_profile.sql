-- +goose Up

-- Delete strategy: never. No company_id: the one row with the name of the Group. The key can only be true, so a second
-- row is impossible.
CREATE TABLE group_profile (
    id         BOOLEAN NOT NULL DEFAULT true CONSTRAINT group_profile_id_ck CHECK (id),
    name       TEXT NOT NULL CONSTRAINT group_profile_name_ck CHECK (char_length(name) BETWEEN 1 AND 200),
    version    INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT group_profile_pk PRIMARY KEY (id)
);
GRANT SELECT, INSERT ON group_profile TO hris_app;
GRANT UPDATE (name, version, updated_at) ON group_profile TO hris_app;

-- +goose Down
DROP TABLE group_profile;
