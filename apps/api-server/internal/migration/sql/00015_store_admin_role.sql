-- +goose Up
-- 为每个租户补齐内置「门店管理员」角色。默认只具备门店运营权限，不含员工/角色管理权限；
-- 需由租户超级管理员另行授权后，门店管理员才能给下级分配权限。
-- 若租户已有同名角色则跳过，避免覆盖租户自定义配置。
INSERT INTO roles (id, tenant_id, code, name, data_scope, built_in, status)
SELECT CONCAT('01JSTADM0N', RIGHT(t.id, 16)), t.id, 'store_admin', '门店管理员', 'assigned_stores', 1, 1
FROM tenants t
WHERE NOT EXISTS (
    SELECT 1 FROM roles r WHERE r.tenant_id = t.id AND r.code = 'store_admin'
);

INSERT INTO role_permissions (tenant_id, role_id, permission_id)
SELECT r.tenant_id, r.id, p.id
FROM roles r
JOIN permissions p ON p.code IN (
    'catalog.read',
    'dining.read', 'dining.session.open', 'dining.session.close',
    'order.read', 'order.create', 'order.modify', 'order.confirm',
    'order.return', 'order.cancel', 'order.complete',
    'shift.read', 'shift.open', 'shift.close',
    'payment.cash.create', 'payment.read'
)
WHERE r.code = 'store_admin' AND r.built_in = 1 AND r.status = 1
ON DUPLICATE KEY UPDATE permission_id = VALUES(permission_id);

-- +goose Down
DELETE rp FROM role_permissions rp
JOIN roles r ON r.tenant_id = rp.tenant_id AND r.id = rp.role_id
WHERE r.code = 'store_admin' AND r.built_in = 1;

DELETE FROM roles WHERE code = 'store_admin' AND built_in = 1;
