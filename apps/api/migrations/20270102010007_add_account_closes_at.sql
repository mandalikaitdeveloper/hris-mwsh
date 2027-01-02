-- +goose Up
-- ADR 0031: from this instant no session of the Account works (BR23). The worker closes the Account later.
SET LOCAL lock_timeout = '5s';
ALTER TABLE accounts ADD COLUMN closes_at TIMESTAMPTZ;
GRANT UPDATE (closes_at) ON accounts TO hris_app;

-- +goose Down
SET LOCAL lock_timeout = '5s';
ALTER TABLE accounts DROP COLUMN closes_at;
