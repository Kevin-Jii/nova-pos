-- +goose Up
-- 为内置门店管理员和超级管理员补齐商品维护与菜单发布权限，收银员仍只保留 catalog.read。
INSERT INTO role_permissions (tenant_id, role_id, permission_id)
SELECT r.tenant_id, r.id, p.id
FROM roles r
JOIN permissions p ON p.code IN ('catalog.write', 'catalog.publish')
WHERE r.code IN ('store_admin', 'super_admin') AND r.built_in = 1 AND r.status = 1
ON DUPLICATE KEY UPDATE permission_id = VALUES(permission_id);

-- +goose Down
DELETE rp FROM role_permissions rp
JOIN roles r ON r.tenant_id = rp.tenant_id AND r.id = rp.role_id
JOIN permissions p ON p.id = rp.permission_id
WHERE r.code = 'store_admin' AND r.built_in = 1 AND p.code IN ('catalog.write', 'catalog.publish');
