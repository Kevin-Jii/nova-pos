-- +goose Up
ALTER TABLE orders
    ADD COLUMN source VARCHAR(32) NOT NULL DEFAULT 'pos' COMMENT '订单来源：pos, waiter, qr_order, delivery, open_api' AFTER order_type,
    ADD KEY idx_orders_store_created (tenant_id, store_id, created_at),
    ADD CONSTRAINT chk_orders_source CHECK (source IN ('pos', 'waiter', 'qr_order', 'delivery', 'open_api'));

-- +goose Down
ALTER TABLE orders
    DROP CHECK chk_orders_source,
    DROP INDEX idx_orders_store_created,
    DROP COLUMN source;
