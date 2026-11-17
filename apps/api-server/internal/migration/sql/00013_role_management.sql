-- +goose Up
INSERT INTO permissions (id, code, name, module, description) VALUES
    ('01JROLE0000000000000000001', 'role.read', '查看角色', 'identity', '查看租户角色、权限树与成员'),
    ('01JROLE0000000000000000002', 'role.create', '新建角色', 'identity', '创建租户角色并配置数据范围'),
    ('01JROLE0000000000000000003', 'role.update', '编辑角色', 'identity', '编辑角色名称与数据范围'),
    ('01JROLE0000000000000000004', 'role.disable', '启停角色', 'identity', '启用或停用租户角色'),
    ('01JROLE0000000000000000005', 'role.permission.assign', '配置角色权限', 'identity', '更新角色权限与菜单授权'),
    ('01JROLE0000000000000000006', 'role.member.assign', '管理角色成员', 'identity', '将员工加入或移出角色');

-- Every built-in tenant-scoped super administrator receives the new grants.
INSERT INTO role_permissions (tenant_id, role_id, permission_id)
SELECT r.tenant_id, r.id, p.id
FROM roles r
JOIN permissions p ON p.code IN (
    'role.read', 'role.create', 'role.update', 'role.disable',
    'role.permission.assign', 'role.member.assign'
)
WHERE r.code = 'super_admin' AND r.built_in = 1 AND r.data_scope = 'tenant' AND r.status = 1
ON DUPLICATE KEY UPDATE permission_id = VALUES(permission_id);

-- +goose Down
DELETE rp FROM role_permissions rp
JOIN permissions p ON p.id = rp.permission_id
WHERE p.code IN (
    'role.read', 'role.create', 'role.update', 'role.disable',
    'role.permission.assign', 'role.member.assign'
);
DELETE FROM permissions WHERE code IN (
    'role.read', 'role.create', 'role.update', 'role.disable',
    'role.permission.assign', 'role.member.assign'
);
