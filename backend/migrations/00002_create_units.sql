-- +goose Up

CREATE TABLE units (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    name VARCHAR(255)
);

-- +goose Down

DROP TABLE IF EXISTS units;
