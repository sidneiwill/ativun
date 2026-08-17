-- +goose Up

CREATE EXTENSION IF NOT EXISTS pgcrypto;

ALTER TABLE agencies
    ALTER COLUMN id SET DEFAULT gen_random_uuid();

-- +goose Down

ALTER TABLE agencies
    ALTER COLUMN id DROP DEFAULT;
