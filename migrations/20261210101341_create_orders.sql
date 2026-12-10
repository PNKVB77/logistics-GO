-- +goose Up
CREATE TABLE orders (
    id BIGINT GENERATED ALWAYS AS IDENTITY,
    cargo_name VARCHAR(100) NOT NULL,
    weight_tons NUMERIC NOT NULL CHECK (weight_tons > 0),
    order_date DATE NOT NULL DEFAULT now(),
    route_id BIGINT NOT NULL,
    status TEXT NOT NULL CHECK (status IN('new', 'assigned', 'in_progress', 'done')) DEFAULT 'new',
    CONSTRAINT orders_pkey PRIMARY KEY (id),
    CONSTRAINT orders_route_id_fkey FOREIGN KEY (route_id) REFERENCES routes (id) ON DELETE RESTRICT
);
    CREATE INDEX idx_orders_route_id ON orders(route_id);
-- +goose Down
DROP TABLE orders;
