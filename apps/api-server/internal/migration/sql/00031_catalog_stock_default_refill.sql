-- +goose Up
-- 库存默认量与次日自动补满：default_qty 是补满目标（NULL 未设置），auto_refill 开启后
-- 服务端每日把库存补齐到 default_qty，并以 last_refilled_on 保证同一天只补一次，
-- 补满流水类型为 refill（写入 catalog_stock_movements）。

ALTER TABLE catalog_sku_stocks
    ADD COLUMN default_qty DECIMAL(12,3) NULL COMMENT '默认库存：开启次日自动补满时每日补齐到该数量' AFTER warn_qty,
    ADD COLUMN auto_refill TINYINT(1) NOT NULL DEFAULT 0 COMMENT '1 次日自动补满库存，0 不自动补' AFTER default_qty,
    ADD COLUMN last_refilled_on DATE NULL COMMENT '最近一次自动补满日期，同一天不重复补' AFTER auto_refill,
    ADD CONSTRAINT chk_catalog_sku_stocks_default_nonnegative CHECK (default_qty IS NULL OR default_qty >= 0);

-- +goose Down
ALTER TABLE catalog_sku_stocks DROP CHECK chk_catalog_sku_stocks_default_nonnegative;
ALTER TABLE catalog_sku_stocks DROP COLUMN last_refilled_on;
ALTER TABLE catalog_sku_stocks DROP COLUMN auto_refill;
ALTER TABLE catalog_sku_stocks DROP COLUMN default_qty;
