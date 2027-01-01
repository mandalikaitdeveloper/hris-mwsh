-- +goose Up
-- The rights of the person at the issue of the link: the mark of the system role, the keys of the Group role, and the
-- keys per Company id. The link ends when the person holds more (docs/modules/auth/flow.md → Access link). It holds ids
-- and keys only. An existing row gets the empty snapshot, so its link ends when the person holds any right.
SET LOCAL lock_timeout = '5s';

-- No UPDATE for hris_app: the snapshot never changes.
ALTER TABLE access_links
    ADD COLUMN rights JSONB NOT NULL DEFAULT '{}'
    CONSTRAINT access_links_rights_ck CHECK (jsonb_typeof(rights) = 'object');

-- +goose Down
SET LOCAL lock_timeout = '5s';
ALTER TABLE access_links DROP COLUMN rights;
