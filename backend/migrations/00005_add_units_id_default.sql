-- +goose Up

CREATE EXTENSION IF NOT EXISTS pgcrypto;

ALTER TABLE units
    ALTER COLUMN id SET DEFAULT gen_random_uuid();

-- +goose Down

ALTER TABLE units
    ALTER COLUMN id DROP DEFAULT;
