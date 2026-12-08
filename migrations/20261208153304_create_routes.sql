-- +goose Up
CREATE TABLE routes (
    id BIGINT GENERATED ALWAYS AS IDENTITY,
    origin VARCHAR(100) NOT NULL,
    destination VARCHAR(100) NOT NULL,
    distance_km NUMERIC NOT NULL CHECK (distance_km > 0),
    CONSTRAINT routes_pkey PRIMARY KEY (id),
    CONSTRAINT routes_origin_destination_key UNIQUE (origin, destination)
);

-- +goose Down
DROP TABLE routes;