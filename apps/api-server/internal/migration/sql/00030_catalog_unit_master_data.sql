-- +goose Up
-- 单位主数据化：单位（克/瓶/杯/份…）改为 catalog_units 维护，商品用 unit_id 引用；
-- catalog_products.unit_name 保留为展示快照，由服务在保存商品时按单位主数据同步。
-- SKU 增加 quantity_value（数量值，如 80/160），与商品单位组合展示为「80克」「160克」。

CREATE TABLE catalog_units (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(32) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    status TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1 active, 2 disabled',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_catalog_units_tenant_id (tenant_id, id),
    UNIQUE KEY uk_catalog_units_tenant_code (tenant_id, code),
    UNIQUE KEY uk_catalog_units_tenant_name (tenant_id, name),
    CONSTRAINT fk_catalog_units_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE catalog_products
    ADD COLUMN unit_id CHAR(26) NULL COMMENT '销售单位 ID，引用 catalog_units' AFTER unit_name,
    ADD KEY idx_catalog_products_unit (tenant_id, unit_id);

-- 回填：把已有自由文本单位转成主数据（同租户同名单位只建一条）。
INSERT INTO catalog_units (id, tenant_id, code, name, sort_order, status)
SELECT SUBSTRING(REPLACE(UUID(), '-', ''), 1, 26), d.tenant_id, CONCAT('unit-', SUBSTRING(MD5(d.unit_name), 1, 10)), d.unit_name, 0, 1
FROM (SELECT DISTINCT tenant_id, unit_name FROM catalog_products WHERE unit_name <> '') d;

UPDATE catalog_products p
JOIN catalog_units u ON u.tenant_id = p.tenant_id AND u.name = p.unit_name
SET p.unit_id = u.id
WHERE p.unit_name <> '';

ALTER TABLE catalog_skus
    ADD COLUMN quantity_value DECIMAL(10,3) NULL COMMENT '数量值，如 80（克）；NULL 表示不按数量区分' AFTER name;

-- +goose Down
ALTER TABLE catalog_skus DROP COLUMN quantity_value;
ALTER TABLE catalog_products DROP KEY idx_catalog_products_unit;
ALTER TABLE catalog_products DROP COLUMN unit_id;
DROP TABLE catalog_units;
