-- +goose Up

CREATE TABLE orgaos (
    id UUID PRIMARY KEY,
    nome VARCHAR(50) NOT NULL
);

-- +goose Down

DROP TABLE IF EXISTS orgaos;