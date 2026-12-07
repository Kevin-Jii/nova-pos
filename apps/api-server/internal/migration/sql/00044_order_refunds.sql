-- +goose Up
-- 订单退款补强（历史订单整单退款 / 按菜品部分退款 + 微信退款 P2）：
-- 1) refund_items：退款单与订单菜品行的明细关联，记录每行退几份、退多少钱。
--    部分退款据此防重复退同一道菜；金额由服务端按行金额比例计算，不接受客户端合计。
-- 2) payment_refunds：微信渠道退款执行记录（商户退款单号、微信退款单号、状态）。
--    refunds 仍是退款工作流单（申请/审批/完成三段流，现金与微信共用），
--    本表只跟踪微信侧的受理与最终结果（processing → success/closed/abnormal）。

CREATE TABLE refund_items (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    refund_id CHAR(26) NOT NULL,
    order_id CHAR(26) NOT NULL,
    order_item_id CHAR(26) NOT NULL,
    quantity INT UNSIGNED NOT NULL,
    amount BIGINT NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_refund_items_refund (tenant_id, refund_id),
    KEY idx_refund_items_order_item (tenant_id, order_id, order_item_id),
    CONSTRAINT fk_refund_items_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_refund_items_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT fk_refund_items_refund FOREIGN KEY (tenant_id, store_id, refund_id) REFERENCES refunds (tenant_id, store_id, id),
    CONSTRAINT fk_refund_items_order_item FOREIGN KEY (tenant_id, store_id, order_id, order_item_id) REFERENCES order_items (tenant_id, store_id, order_id, id),
    CONSTRAINT chk_refund_items_quantity CHECK (quantity > 0),
    CONSTRAINT chk_refund_items_amount CHECK (amount >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE payment_refunds (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    order_id CHAR(26) NOT NULL,
    refund_id CHAR(26) NOT NULL,
    payment_transaction_id CHAR(26) NOT NULL,
    out_refund_no VARCHAR(64) NOT NULL COMMENT '商户退款单号（与 refunds.refund_no 相同）',
    wx_refund_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '微信退款单号',
    out_trade_no VARCHAR(64) NOT NULL DEFAULT '' COMMENT '原支付商户订单号',
    external_transaction_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '原支付微信交易号',
    refund_amount BIGINT NOT NULL,
    total_amount BIGINT NOT NULL COMMENT '原支付金额（分）',
    status VARCHAR(16) NOT NULL DEFAULT 'processing' COMMENT 'processing, success, closed, abnormal',
    reason VARCHAR(500) NOT NULL DEFAULT '',
    notify_digest TEXT NULL COMMENT '最近一次退款回调解密报文（审计留存）',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_payment_refunds_tenant_refund (tenant_id, refund_id),
    UNIQUE KEY uk_payment_refunds_out_refund_no (tenant_id, out_refund_no),
    KEY idx_payment_refunds_status (status, updated_at),
    CONSTRAINT fk_payment_refunds_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_payment_refunds_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT fk_payment_refunds_refund FOREIGN KEY (tenant_id, store_id, refund_id) REFERENCES refunds (tenant_id, store_id, id),
    CONSTRAINT fk_payment_refunds_payment FOREIGN KEY (tenant_id, store_id, order_id, payment_transaction_id) REFERENCES payment_transactions (tenant_id, store_id, order_id, id),
    CONSTRAINT chk_payment_refunds_status CHECK (status IN ('processing', 'success', 'closed', 'abnormal')),
    CONSTRAINT chk_payment_refunds_amount CHECK (refund_amount > 0 AND total_amount >= refund_amount)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE payment_refunds;
DROP TABLE refund_items;
