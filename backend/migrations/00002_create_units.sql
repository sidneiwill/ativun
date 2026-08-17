-- +goose Up

CREATE TABLE units (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255)
);

-- +goose Down

DROP TABLE IF EXISTS units;
