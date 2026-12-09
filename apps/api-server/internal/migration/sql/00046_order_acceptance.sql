-- +goose Up
-- 扫码订单的接单状态与内部履约状态分开：顾客提交后订单仍立即确认为 confirmed，
-- 以便微信 JSAPI 等支付继续接受 confirmed/preparing/ready。接单进度用 acceptance_status 表达。
ALTER TABLE orders
    ADD COLUMN acceptance_status VARCHAR(16) NOT NULL DEFAULT 'none' COMMENT '接单状态：none, pending, accepted, rejected' AFTER source,
    ADD COLUMN reject_reason VARCHAR(500) NOT NULL DEFAULT '' COMMENT '拒单原因' AFTER acceptance_status,
    ADD COLUMN pending_batch_no INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '当前待接单的加菜批次，0 表示没有' AFTER reject_reason,
    ADD COLUMN accepted_at DATETIME(3) NULL AFTER pending_batch_no,
    ADD COLUMN rejected_at DATETIME(3) NULL AFTER accepted_at,
    ADD KEY idx_orders_store_acceptance (tenant_id, store_id, acceptance_status, created_at),
    ADD CONSTRAINT chk_orders_acceptance CHECK (acceptance_status IN ('none', 'pending', 'accepted', 'rejected'));

-- +goose Down
ALTER TABLE orders
    DROP CHECK chk_orders_acceptance,
    DROP INDEX idx_orders_store_acceptance,
    DROP COLUMN rejected_at,
    DROP COLUMN accepted_at,
    DROP COLUMN pending_batch_no,
    DROP COLUMN reject_reason,
    DROP COLUMN acceptance_status;
