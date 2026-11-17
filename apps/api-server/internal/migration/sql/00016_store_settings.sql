-- +goose Up
ALTER TABLE stores
    ADD COLUMN business_hours_start TIME NOT NULL DEFAULT '10:00:00' AFTER business_day_cutoff,
    ADD COLUMN business_hours_end TIME NOT NULL DEFAULT '22:00:00' AFTER business_hours_start;

ALTER TABLE cash_drawers
    ADD COLUMN is_default TINYINT(1) NOT NULL DEFAULT 0 AFTER device_id,
    ADD KEY idx_cash_drawers_store_default (tenant_id, store_id, is_default);

UPDATE cash_drawers c
JOIN (
    SELECT tenant_id, store_id, MIN(CONCAT(code, '#', id)) AS keyv
    FROM cash_drawers
    WHERE status = 1
    GROUP BY tenant_id, store_id
) first_drawer
    ON first_drawer.tenant_id = c.tenant_id
    AND first_drawer.store_id = c.store_id
    AND first_drawer.keyv = CONCAT(c.code, '#', c.id)
LEFT JOIN (
    SELECT tenant_id, store_id FROM cash_drawers WHERE is_default = 1
) already
    ON already.tenant_id = c.tenant_id AND already.store_id = c.store_id
SET c.is_default = 1
WHERE already.store_id IS NULL;

INSERT INTO permissions (id, code, name, module, description) VALUES
    ('01JSTORE000000000000000001', 'store.read', '查看门店设置', 'store', '查看当前门店资料、营业时间与钱箱'),
    ('01JSTORE000000000000000002', 'store.update', '编辑门店设置', 'store', '编辑门店名称、时区、营业时间与营业日切换时间'),
    ('01JSTORE000000000000000003', 'store.disable', '启停门店', 'store', '启用或停用当前门店'),
    ('01JSTORE000000000000000004', 'cash_drawer.create', '新建钱箱', 'store', '为当前门店创建钱箱'),
    ('01JSTORE000000000000000005', 'cash_drawer.update', '编辑钱箱', 'store', '编辑钱箱资料并设置默认钱箱'),
    ('01JSTORE000000000000000006', 'cash_drawer.disable', '启停钱箱', 'store', '启用或停用钱箱');

INSERT INTO role_permissions (tenant_id, role_id, permission_id)
SELECT r.tenant_id, r.id, p.id
FROM roles r
JOIN permissions p ON p.code IN (
    'store.read', 'store.update', 'store.disable',
    'cash_drawer.create', 'cash_drawer.update', 'cash_drawer.disable'
)
WHERE r.code IN ('super_admin', 'store_admin') AND r.built_in = 1 AND r.status = 1
ON DUPLICATE KEY UPDATE permission_id = VALUES(permission_id);

-- +goose Down
DELETE rp FROM role_permissions rp
JOIN permissions p ON p.id = rp.permission_id
WHERE p.code IN (
    'store.read', 'store.update', 'store.disable',
    'cash_drawer.create', 'cash_drawer.update', 'cash_drawer.disable'
);

DELETE FROM permissions WHERE code IN (
    'store.read', 'store.update', 'store.disable',
    'cash_drawer.create', 'cash_drawer.update', 'cash_drawer.disable'
);

ALTER TABLE cash_drawers
    DROP INDEX idx_cash_drawers_store_default,
    DROP COLUMN is_default;

ALTER TABLE stores
    DROP COLUMN business_hours_end,
    DROP COLUMN business_hours_start;
