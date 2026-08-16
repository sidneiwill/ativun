-- +goose Up

CREATE TABLE responsaveis (
    id UUID PRIMARY KEY,
    nome VARCHAR(255) NOT NULL,
    mail VARCHAR(100)
);

-- +goose Down

DROP TABLE IF EXISTS responsaveis;