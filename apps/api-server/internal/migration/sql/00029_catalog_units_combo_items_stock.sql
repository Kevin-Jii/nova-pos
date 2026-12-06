-- +goose Up
-- 商品重构：商品单位、套餐固定打包与独立套餐价、门店 SKU 库存。
-- 套餐由「分组任选」改为「固定打包」：catalog_combo_items 记录组成 SKU 与数量，
-- catalog_combos.price_amount 是套餐独立售价（分），不再借套餐商品 SKU 的价格。
-- 旧 catalog_combo_groups / catalog_combo_options 表保留，仅用于兼容历史发布快照，不再维护。
-- 库存本期只做维护与售罄联动：catalog_stock_movements 只产生 init / adjust 两类流水，
-- 下单扣减（deduct）与退菜回库（return）是验收点 26 的范围，本迁移只预留类型值。

ALTER TABLE catalog_products
    ADD COLUMN unit_name VARCHAR(32) NOT NULL DEFAULT '' COMMENT '销售单位，如 份/杯/瓶/斤' AFTER product_type;

ALTER TABLE catalog_combos
    ADD COLUMN price_amount BIGINT NOT NULL DEFAULT 0 COMMENT '套餐售价（分），独立于组成 SKU 价格之和' AFTER name,
    ADD CONSTRAINT chk_catalog_combos_price_nonnegative CHECK (price_amount >= 0);

-- 回填套餐价：先取套餐商品默认 SKU 的价格。
UPDATE catalog_combos c
JOIN catalog_skus s ON s.tenant_id = c.tenant_id AND s.product_id = c.product_id AND s.is_default = 1
SET c.price_amount = s.price_amount;

-- 无默认 SKU 的套餐，取排序最靠前的启用 SKU 价格回填。
UPDATE catalog_combos c
SET c.price_amount = (
    SELECT s.price_amount
    FROM catalog_skus s
    WHERE s.tenant_id = c.tenant_id AND s.product_id = c.product_id AND s.status = 1
    ORDER BY s.sort_order, s.id
    LIMIT 1
)
WHERE c.price_amount = 0
  AND EXISTS (
    SELECT 1 FROM catalog_skus s2
    WHERE s2.tenant_id = c.tenant_id AND s2.product_id = c.product_id AND s2.status = 1
  );

CREATE TABLE catalog_combo_items (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    combo_id CHAR(26) NOT NULL,
    sku_id CHAR(26) NOT NULL,
    quantity INT UNSIGNED NOT NULL DEFAULT 1 COMMENT '打包数量',
    sort_order INT NOT NULL DEFAULT 0,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_catalog_combo_items_tenant_id (tenant_id, id),
    UNIQUE KEY uk_catalog_combo_items_combo_sku (tenant_id, combo_id, sku_id),
    KEY idx_catalog_combo_items_combo_sort (tenant_id, combo_id, sort_order),
    KEY idx_catalog_combo_items_sku (tenant_id, sku_id),
    CONSTRAINT fk_catalog_combo_items_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_catalog_combo_items_combo FOREIGN KEY (tenant_id, combo_id) REFERENCES catalog_combos (tenant_id, id),
    CONSTRAINT fk_catalog_combo_items_sku FOREIGN KEY (tenant_id, sku_id) REFERENCES catalog_skus (tenant_id, id),
    CONSTRAINT chk_catalog_combo_items_quantity CHECK (quantity >= 1)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 回填套餐组成：旧模型里每个分组的默认选项视为固定打包的一项，数量 1。
INSERT INTO catalog_combo_items (id, tenant_id, combo_id, sku_id, quantity, sort_order)
SELECT SUBSTRING(REPLACE(UUID(), '-', ''), 1, 26), o.tenant_id, g.combo_id, o.sku_id, 1, o.sort_order
FROM catalog_combo_options o
JOIN catalog_combo_groups g ON g.tenant_id = o.tenant_id AND g.id = o.combo_group_id
WHERE o.is_default = 1 AND o.status = 1
ON DUPLICATE KEY UPDATE quantity = VALUES(quantity), sort_order = VALUES(sort_order);

CREATE TABLE catalog_sku_stocks (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    sku_id CHAR(26) NOT NULL,
    track_stock TINYINT(1) NOT NULL DEFAULT 0 COMMENT '1 跟踪库存，0 不跟踪（不限量）',
    stock_qty DECIMAL(12,3) NOT NULL DEFAULT 0 COMMENT '当前库存，按 SKU 销售单位计',
    warn_qty DECIMAL(12,3) NULL COMMENT '低库存预警阈值，NULL 不预警',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_catalog_sku_stocks_tenant_id (tenant_id, id),
    UNIQUE KEY uk_catalog_sku_stocks_store_sku (tenant_id, store_id, sku_id),
    KEY idx_catalog_sku_stocks_store (tenant_id, store_id),
    CONSTRAINT fk_catalog_sku_stocks_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_catalog_sku_stocks_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT fk_catalog_sku_stocks_sku FOREIGN KEY (tenant_id, sku_id) REFERENCES catalog_skus (tenant_id, id),
    CONSTRAINT chk_catalog_sku_stocks_warn_nonnegative CHECK (warn_qty IS NULL OR warn_qty >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE catalog_stock_movements (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    sku_id CHAR(26) NOT NULL,
    movement_type VARCHAR(16) NOT NULL COMMENT 'init, adjust；deduct, return 为验收点 26 预留',
    change_qty DECIMAL(12,3) NOT NULL,
    before_qty DECIMAL(12,3) NOT NULL,
    after_qty DECIMAL(12,3) NOT NULL,
    remark VARCHAR(255) NOT NULL DEFAULT '',
    created_by VARCHAR(26) NOT NULL DEFAULT '',
    platform_created_by VARCHAR(26) NOT NULL DEFAULT '',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_catalog_stock_movements_store_sku_time (tenant_id, store_id, sku_id, created_at),
    CONSTRAINT fk_catalog_stock_movements_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_catalog_stock_movements_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT fk_catalog_stock_movements_sku FOREIGN KEY (tenant_id, sku_id) REFERENCES catalog_skus (tenant_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE catalog_stock_movements;
DROP TABLE catalog_sku_stocks;
DROP TABLE catalog_combo_items;
ALTER TABLE catalog_combos DROP CHECK chk_catalog_combos_price_nonnegative;
ALTER TABLE catalog_combos DROP COLUMN price_amount;
ALTER TABLE catalog_products DROP COLUMN unit_name;
