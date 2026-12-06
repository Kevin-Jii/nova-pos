-- +goose Up
-- 新增「管理支付配置」权限（payment.config.manage），并授予内置门店管理员与超级管理员。
INSERT INTO permissions (id, code, name, module, description) VALUES
    ('01JFIN00000000000000000010', 'payment.config.manage', '管理支付配置', 'payment', '维护租户微信支付商户配置');

INSERT INTO role_permissions (tenant_id, role_id, permission_id)
SELECT r.tenant_id, r.id, p.id
FROM roles r
JOIN permissions p ON p.code = 'payment.config.manage'
WHERE r.code IN ('store_admin', 'super_admin') AND r.built_in = 1 AND r.status = 1
ON DUPLICATE KEY UPDATE permission_id = VALUES(permission_id);

-- +goose Down
DELETE rp FROM role_permissions rp
JOIN roles r ON r.tenant_id = rp.tenant_id AND r.id = rp.role_id
JOIN permissions p ON p.id = rp.permission_id
WHERE r.code IN ('store_admin', 'super_admin') AND r.built_in = 1 AND p.code = 'payment.config.manage';
DELETE FROM permissions WHERE code = 'payment.config.manage';
