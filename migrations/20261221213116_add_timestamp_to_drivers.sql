-- +goose Up
ALTER TABLE drivers ALTER COLUMN rest_until TYPE TIMESTAMPTZ USING rest_until AT TIME ZONE 'UTC';

-- +goose Down
ALTER TABLE drivers ALTER COLUMN rest_until TYPE TIMESTAMP USING rest_until AT TIME ZONE 'UTC';