-- +goose Up
-- +goose StatementBegin
ALTER TABLE couriers
ADD COLUMN completed_deliveries_total BIGINT NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP COLUMN completed_deliveries_total;
-- +goose StatementEnd
