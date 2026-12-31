-- +goose Up
-- The profile, the logo, and the status of a Company (docs/modules/company/data.md). Delete strategy: never, as before,
-- so hris_app gets no DELETE.
SET LOCAL lock_timeout = '5s';

ALTER TABLE companies
    ADD COLUMN address  TEXT CONSTRAINT companies_address_ck CHECK (char_length(address) BETWEEN 1 AND 500),
    ADD COLUMN phone    TEXT CONSTRAINT companies_phone_ck CHECK (char_length(phone) BETWEEN 1 AND 30),
    ADD COLUMN email    TEXT CONSTRAINT companies_email_ck CHECK (char_length(email) BETWEEN 3 AND 254),
    -- The key of the object in the storage. Only the completion of an upload and the removal write it.
    ADD COLUMN logo_key TEXT CONSTRAINT companies_logo_key_ck CHECK (char_length(logo_key) BETWEEN 1 AND 200);

-- The code is unique without a difference of capitals. It keeps its name, which the service maps to an error.
ALTER TABLE companies DROP CONSTRAINT companies_code_uq;
CREATE UNIQUE INDEX companies_code_uq ON companies (upper(code));
CREATE INDEX companies_name_id_idx ON companies (name, id);

GRANT INSERT ON companies TO hris_app;
GRANT UPDATE (code, name, address, phone, email, logo_key, status, version, updated_at) ON companies TO hris_app;

-- +goose Down
SET LOCAL lock_timeout = '5s';
REVOKE INSERT ON companies FROM hris_app;
REVOKE UPDATE (code, name, address, phone, email, logo_key, status, version, updated_at) ON companies FROM hris_app;
DROP INDEX companies_name_id_idx;
DROP INDEX companies_code_uq;
ALTER TABLE companies ADD CONSTRAINT companies_code_uq UNIQUE (code);
ALTER TABLE companies DROP COLUMN address, DROP COLUMN phone, DROP COLUMN email, DROP COLUMN logo_key;
