-- +goose Up
-- SKU 自带单位：规格、单位、SKU 在一处维护。unit_id / unit_name 落到 SKU 上，
-- 商品单位退为新建 SKU 时的默认；历史 SKU 按商品当时的单位回填。

ALTER TABLE catalog_skus
    ADD COLUMN unit_id CHAR(26) NULL COMMENT 'SKU 单位 ID（catalog_units），空为继承商品单位' AFTER quantity_value,
    ADD COLUMN unit_name VARCHAR(32) NOT NULL DEFAULT '' COMMENT 'SKU 单位名称快照，如 克/瓶/杯' AFTER unit_id,
    ADD KEY idx_catalog_skus_unit (tenant_id, unit_id);

UPDATE catalog_skus s
JOIN catalog_products p ON p.tenant_id = s.tenant_id AND p.id = s.product_id
SET s.unit_id = p.unit_id, s.unit_name = p.unit_name;

-- +goose Down
ALTER TABLE catalog_skus DROP KEY idx_catalog_skus_unit;
ALTER TABLE catalog_skus DROP COLUMN unit_name;
ALTER TABLE catalog_skus DROP COLUMN unit_id;
