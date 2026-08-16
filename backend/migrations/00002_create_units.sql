-- +goose Up

CREATE TABLE units (
    id UUID PRIMARY KEY,
    name VARCHAR(255)
);

-- +goose Down

DROP TABLE IF EXISTS units;
