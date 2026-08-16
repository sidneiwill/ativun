-- +goose Up

CREATE TABLE unidades (
    id UUID PRIMARY KEY,
    nome VARCHAR(50)
);

-- +goose Down

DROP TABLE IF EXISTS unidades;
