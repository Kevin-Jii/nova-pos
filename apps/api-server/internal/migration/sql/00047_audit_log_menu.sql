-- +goose Up
-- 新增「操作日志」菜单（租户端，route=audit-logs），可见性由 audit.read 权限控制；
-- 给持有 role.permission.assign 的角色补授 audit.read（管理员默认可见），
-- 并回填 role_menus。菜单 ID 未占用、audience 显式 tenant（参照 00040，避免 00037 撞号教训）。
INSERT INTO role_permissions (tenant_id, role_id, permission_id)
SELECT r.tenant_id, r.id, p.id
FROM roles r
JOIN role_permissions rp ON rp.tenant_id = r.tenant_id AND rp.role_id = r.id
JOIN permissions assign_perm ON assign_perm.id = rp.permission_id AND assign_perm.code = 'role.permission.assign'
JOIN permissions p ON p.code = 'audit.read'
WHERE r.status = 1
ON DUPLICATE KEY UPDATE permission_id = VALUES(permission_id);

INSERT INTO menus (id, parent_id, code, name, route, icon, permission_code, menu_type, sort_order, visible, audience)
VALUES ('01JMENU0000000000000000130', NULL, 'menu.audit_logs', '操作日志', 'audit-logs', 'scroll-text', 'audit.read', 'page', 88, 1, 'tenant')
ON DUPLICATE KEY UPDATE
    parent_id = VALUES(parent_id),
    code = VALUES(code),
    name = VALUES(name),
    route = VALUES(route),
    icon = VALUES(icon),
    permission_code = VALUES(permission_code),
    menu_type = VALUES(menu_type),
    sort_order = VALUES(sort_order),
    visible = VALUES(visible),
    audience = VALUES(audience);

INSERT INTO role_menus (tenant_id, role_id, menu_id)
SELECT r.tenant_id, r.id, m.id
FROM roles r
JOIN menus m ON m.id = '01JMENU0000000000000000130'
JOIN role_permissions rp ON rp.tenant_id = r.tenant_id AND rp.role_id = r.id
JOIN permissions p ON p.id = rp.permission_id AND p.code = m.permission_code
WHERE r.status = 1
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

-- +goose Down
DELETE rm FROM role_menus rm WHERE rm.menu_id = '01JMENU0000000000000000130';
DELETE FROM menus WHERE id = '01JMENU0000000000000000130';
