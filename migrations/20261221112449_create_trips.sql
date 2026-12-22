-- +goose Up
CREATE TABLE trips (
    id BIGINT GENERATED ALWAYS AS IDENTITY,
    order_id BIGINT NOT NULL,
    driver_id BIGINT NOT NULL,
    vehicle_id BIGINT NOT NULL,
    trip_date DATE,
    status TEXT NOT NULL DEFAULT 'assigned' CHECK (status IN ('assigned', 'in_progress', 'done', 'cancelled')),
    notes VARCHAR(100),
    started_at timestamptz,
    created_at timestamptz DEFAULT now(),
    CONSTRAINT trips_pkey      PRIMARY KEY (id),
    CONSTRAINT trips_order_id_fkey FOREIGN KEY (order_id) REFERENCES orders (id) ON DELETE RESTRICT,
    CONSTRAINT trips_driver_id_fkey FOREIGN KEY (driver_id) REFERENCES drivers (id) ON DELETE RESTRICT,
    CONSTRAINT trips_vehicle_id_fkey FOREIGN KEY (vehicle_id) REFERENCES vehicles (id) ON DELETE RESTRICT
);

CREATE INDEX idx_order_id ON trips (order_id) WHERE (status IN ('assigned', 'in_progress'));
CREATE INDEX idx_driver_id ON trips (driver_id) WHERE (status IN ('assigned', 'in_progress'));
CREATE INDEX idx_vehicle_id ON trips (vehicle_id) WHERE (status IN ('assigned', 'in_progress'));

-- +goose Down
DROP TABLE trips;
