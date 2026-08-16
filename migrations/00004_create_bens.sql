-- +goose Up

CREATE TABLE bens (
    id UUID PRIMARY KEY,
    placa VARCHAR(255) NOT NULL,
    orgao_responsavel UUID NOT NULL,
    unidade_responsavel UUID NOT NULL,
    responsavel UUID NOT NULL,
    descricao VARCHAR(255) NOT NULL,
    data_aquisicao DATE,
    estado VARCHAR(255) NOT NULL
        CONSTRAINT bens_estado_check
        CHECK (
            estado IN (
                'excelente',
                'bom',
                'regular',
                'ruim',
                'péssimo',
                'inservível'
            )
        ),
    baixado BOOLEAN NOT NULL DEFAULT FALSE,
    created_at DATE NOT NULL DEFAULT CURRENT_DATE,
    updated_at DATE NOT NULL DEFAULT CURRENT_DATE,

    CONSTRAINT fk_orgaos_id_bens
        FOREIGN KEY (orgao_responsavel) REFERENCES orgaos (id),
    CONSTRAINT fk_unidades_id_bens
        FOREIGN KEY (unidade_responsavel) REFERENCES unidades (id),
    CONSTRAINT fk_responsaveis_id_bens
        FOREIGN KEY (responsavel) REFERENCES responsaveis (id)
);

-- +goose Down

DROP TABLE IF EXISTS bens;
