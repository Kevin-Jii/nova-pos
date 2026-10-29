-- +goose Up
INSERT INTO permissions (id, code, name, module, description) VALUES
    ('01JUSER0000000000000000001', 'user.read', '查看员工', 'identity', '查看租户员工、角色与门店范围'),
    ('01JUSER0000000000000000002', 'user.create', '新建员工', 'identity', '创建租户员工账号'),
    ('01JUSER0000000000000000003', 'user.update', '编辑员工', 'identity', '编辑员工基础资料'),
    ('01JUSER0000000000000000004', 'user.disable', '启停员工', 'identity', '启用或停用员工账号'),
    ('01JUSER0000000000000000005', 'user.password.reset', '重置员工密码', 'identity', '重置员工登录密码'),
    ('01JUSER0000000000000000006', 'user.role.assign', '分配员工角色', 'identity', '替换员工角色'),
    ('01JUSER0000000000000000007', 'user.store.assign', '分配员工门店', 'identity', '替换员工可访问门店');

-- Every built-in tenant-scoped super administrator receives the new grants.
INSERT INTO role_permissions (tenant_id, role_id, permission_id)
SELECT r.tenant_id, r.id, p.id
FROM roles r
JOIN permissions p ON p.code IN (
    'user.read', 'user.create', 'user.update', 'user.disable',
    'user.password.reset', 'user.role.assign', 'user.store.assign'
)
WHERE r.code = 'super_admin' AND r.built_in = 1 AND r.data_scope = 'tenant' AND r.status = 1
ON DUPLICATE KEY UPDATE permission_id = VALUES(permission_id);

-- +goose Down
DELETE rp FROM role_permissions rp
JOIN permissions p ON p.id = rp.permission_id
WHERE p.code IN (
    'user.read', 'user.create', 'user.update', 'user.disable',
    'user.password.reset', 'user.role.assign', 'user.store.assign'
);
DELETE FROM permissions WHERE code IN (
    'user.read', 'user.create', 'user.update', 'user.disable',
    'user.password.reset', 'user.role.assign', 'user.store.assign'
);
