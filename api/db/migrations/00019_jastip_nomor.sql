-- +goose Up
DROP INDEX jastip_orders_number_key;
CREATE UNIQUE INDEX jastip_orders_session_number_key ON jastip_orders (session_id, number);

-- +goose Down
DROP INDEX jastip_orders_session_number_key;
CREATE UNIQUE INDEX jastip_orders_number_key ON jastip_orders (number);
