-- +goose Up
-- +goose NO TRANSACTION

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_couriers_status_id
ON couriers (status, id);

CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS ux_delivery_order_id
ON delivery (order_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_delivery_courier_id
ON delivery (courier_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_delivery_courier_deadline
ON delivery (courier_id, deadline);

-- +goose Down
-- +goose NO TRANSACTION

DROP INDEX CONCURRENTLY IF EXISTS idx_delivery_courier_deadline;
DROP INDEX CONCURRENTLY IF EXISTS idx_delivery_courier_id;
DROP INDEX CONCURRENTLY IF EXISTS ux_delivery_order_id;
DROP INDEX CONCURRENTLY IF EXISTS idx_couriers_status_id;

