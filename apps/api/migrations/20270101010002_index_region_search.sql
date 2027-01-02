-- +goose Up
SET LOCAL lock_timeout = '5s';

-- After the load, so each index is built once from all rows.
CREATE INDEX districts_search_idx ON districts USING gin (search);
CREATE INDEX villages_search_idx ON villages USING gin (search);

-- +goose Down
DROP INDEX villages_search_idx;
DROP INDEX districts_search_idx;
