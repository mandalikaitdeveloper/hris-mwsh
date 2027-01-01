-- +goose Up
-- An admin adds and changes an Account (docs/modules/organization/data.md). For an Account with an Employee,
-- display_name is a stored copy of the name of the Employee: the Group searches people by name, and the policy of
-- employees hides the name there.
SET LOCAL lock_timeout = '5s';

ALTER TABLE accounts ADD COLUMN version INTEGER NOT NULL DEFAULT 1;
UPDATE accounts SET display_name = username, updated_at = now() WHERE display_name IS NULL;
ALTER TABLE accounts ALTER COLUMN display_name SET NOT NULL;
CREATE INDEX accounts_display_name_id_idx ON accounts (lower(display_name), id);

-- A new Account has no password: only its owner sets one, with a link.
GRANT INSERT (id, username, email, display_name) ON accounts TO hris_app;
GRANT UPDATE (email, display_name, version) ON accounts TO hris_app;

-- +goose Down
SET LOCAL lock_timeout = '5s';
REVOKE INSERT (id, username, email, display_name) ON accounts FROM hris_app;
REVOKE UPDATE (email, display_name, version) ON accounts FROM hris_app;
DROP INDEX accounts_display_name_id_idx;
ALTER TABLE accounts ALTER COLUMN display_name DROP NOT NULL;
ALTER TABLE accounts DROP COLUMN version;
