-- +goose Up
CREATE TABLE drivers (
    id BIGINT  GENERATED ALWAYS AS IDENTITY,
    full_name VARCHAR(100) NOT NULL CHECK (length(trim(full_name)) > 0),
    phone VARCHAR(12) NOT NULL,
    licence_category TEXT NOT NULL CHECK (licence_category IN ('B', 'C', 'CE')),
    status TEXT NOT NULL CHECK (status IN ('available', 'on_trip', 'resting')) DEFAULT 'available',
    rest_until TIMESTAMPTZ,
    CONSTRAINT drivers_pkey      PRIMARY KEY (id),
    CONSTRAINT drivers_full_name_key UNIQUE (full_name),
    CONSTRAINT phone_key UNIQUE (phone)
);

-- +goose Down
DROP TABLE drivers;
