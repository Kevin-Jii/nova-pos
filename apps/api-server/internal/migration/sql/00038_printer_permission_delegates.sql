-- +goose Up
-- 打印机权限的可见性补授：00037 只把 printer.* 授予内置门店管理员/超级管理员，
-- 但权限树按「可分配范围」过滤——自定义角色即使负责分配权限（role.permission.assign），
-- 自己没有 printer.* 就看不到、也分配不出去。此处把 printer.read / printer.manage
-- 补授给所有持有 role.permission.assign 的启用角色，并按 printer.read 回填打印机菜单，
-- 让负责分配权限的人能把打印机权限继续分配给其他角色。
INSERT INTO role_permissions (tenant_id, role_id, permission_id)
SELECT r.tenant_id, r.id, p.id
FROM roles r
JOIN role_permissions anchor_rp ON anchor_rp.tenant_id = r.tenant_id AND anchor_rp.role_id = r.id
JOIN permissions anchor ON anchor.id = anchor_rp.permission_id AND anchor.code = 'role.permission.assign'
JOIN permissions p ON p.code IN ('printer.read', 'printer.manage')
WHERE r.status = 1
ON DUPLICATE KEY UPDATE permission_id = VALUES(permission_id);

INSERT INTO role_menus (tenant_id, role_id, menu_id)
SELECT r.tenant_id, r.id, m.id
FROM roles r
JOIN menus m ON m.id = '01JMENU0000000000000000110'
JOIN role_permissions rp ON rp.tenant_id = r.tenant_id AND rp.role_id = r.id
JOIN permissions p ON p.id = rp.permission_id AND p.code = m.permission_code
WHERE r.status = 1
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

-- +goose Down
DELETE rp FROM role_permissions rp
JOIN permissions p ON p.id = rp.permission_id AND p.code IN ('printer.read', 'printer.manage')
JOIN roles r ON r.tenant_id = rp.tenant_id AND r.id = rp.role_id AND r.built_in = 0
JOIN role_permissions anchor_rp ON anchor_rp.tenant_id = r.tenant_id AND anchor_rp.role_id = r.id
JOIN permissions anchor ON anchor.id = anchor_rp.permission_id AND anchor.code = 'role.permission.assign';
