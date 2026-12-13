-- +goose Up
-- 菜品单打印标记：提交并支付的订单支付成功后才打，标记防重复出票。
CREATE TABLE IF NOT EXISTS order_print_marks (
    tenant_id VARCHAR(26) NOT NULL,
    store_id VARCHAR(26) NOT NULL,
    order_id VARCHAR(26) NOT NULL,
    batch_no INT NOT NULL DEFAULT 0,
    printed_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (tenant_id, store_id, order_id, batch_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- +goose Down
DROP TABLE IF EXISTS order_print_marks;
