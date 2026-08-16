-- +goose Up

CREATE TABLE people_in_charge (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255)
);

-- +goose Down

DROP TABLE IF EXISTS people_in_charge;
