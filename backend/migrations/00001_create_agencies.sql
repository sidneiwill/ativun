-- +goose Up

CREATE TABLE agencies (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL
);

-- +goose Down

DROP TABLE IF EXISTS agencies;
