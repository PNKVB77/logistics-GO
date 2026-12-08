-- +goose Up
CREATE TABLE vehicles (
    id BIGINT GENERATED ALWAYS AS IDENTITY,
    model_name VARCHAR(100) NOT NULL,
    plate_number VARCHAR(100) NOT NULL,
    capacity_tons NUMERIC NOT NULL CHECK (capacity_tons > 0),
    min_licence TEXT NOT NULL CHECK (min_licence IN('B', 'C', 'CE')) DEFAULT 'B',
    status TEXT NOT NULL CHECK (status IN ('available', 'on_trip', 'resting')) DEFAULT 'available',
    CONSTRAINT vehicles_pkey      PRIMARY KEY (id),
    CONSTRAINT vehicles_plate_number_key UNIQUE (plate_number)
);

-- +goose Down
DROP TABLE vehicles;
