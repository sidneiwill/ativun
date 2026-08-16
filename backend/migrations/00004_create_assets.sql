-- +goose Up

CREATE TABLE assets (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    id_plate VARCHAR(255) NOT NULL,
    agency_id UUID NOT NULL,
    unit_id UUID NOT NULL,
    person_in_charge_id UUID NOT NULL,
    description VARCHAR(255) NOT NULL,
    acquisition_date DATE,
    condition VARCHAR(255) NOT NULL
        CONSTRAINT assets_condition_check
        CHECK (
            condition IN (
                'excellent',
                'good',
                'fair',
                'poor',
                'very_poor',
                'out_of_service'
            )
        ),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at DATE NOT NULL DEFAULT CURRENT_DATE,
    updated_at DATE NOT NULL DEFAULT CURRENT_DATE,

    CONSTRAINT assets_agency_id_fkey
        FOREIGN KEY (agency_id) REFERENCES agencies (id),
    CONSTRAINT assets_unit_id_fkey
        FOREIGN KEY (unit_id) REFERENCES units (id),
    CONSTRAINT assets_person_in_charge_id_fkey
        FOREIGN KEY (person_in_charge_id) REFERENCES people_in_charge (id)
);

-- +goose Down

DROP TABLE IF EXISTS assets;
