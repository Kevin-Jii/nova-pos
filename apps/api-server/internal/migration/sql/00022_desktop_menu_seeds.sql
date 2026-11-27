-- +goose Up
-- 初始化收银桌面菜单定义，并按角色已有权限码回填 role_menus。
-- 菜单可见性需同时满足：role_menus 授予该菜单，且 permission_code 为空（目录）或角色已有对应权限。
-- 目录和平台菜单的 permission_code 必须为 NULL，不能写空字符串，否则会撞 fk_menus_permission。
INSERT INTO menus (id, parent_id, code, name, route, icon, permission_code, menu_type, sort_order, visible)
VALUES
    ('01JMENU0000000000000000001', NULL, 'menu.org', '组织管理', '', 'building', NULL, 'directory', 40, 1),
    ('01JMENU0000000000000000010', NULL, 'menu.pos', '收银', 'pos', 'utensils', 'order.read', 'page', 10, 1),
    ('01JMENU0000000000000000020', NULL, 'menu.tables', '桌台', 'tables', 'armchair', 'dining.read', 'page', 20, 1),
    ('01JMENU0000000000000000030', NULL, 'menu.catalog', '商品', 'catalog', 'package', 'catalog.read', 'page', 30, 1),
    ('01JMENU0000000000000000040', '01JMENU0000000000000000001', 'menu.users', '员工', 'users', 'users', 'user.read', 'page', 50, 1),
    ('01JMENU0000000000000000050', '01JMENU0000000000000000001', 'menu.roles', '角色', 'roles', 'key-round', 'role.read', 'page', 60, 1),
    ('01JMENU0000000000000000060', NULL, 'menu.shifts', '班次', 'shifts', 'clock', 'shift.read', 'page', 70, 1),
    ('01JMENU0000000000000000070', '01JMENU0000000000000000001', 'menu.settings', '门店', 'settings', 'store', 'store.read', 'page', 80, 1),
    ('01JMENU0000000000000000080', NULL, 'menu.restaurants', '餐厅', 'restaurants', 'utensils-crossed', NULL, 'page', 5, 1)
ON DUPLICATE KEY UPDATE
    parent_id = VALUES(parent_id),
    name = VALUES(name),
    route = VALUES(route),
    icon = VALUES(icon),
    permission_code = VALUES(permission_code),
    menu_type = VALUES(menu_type),
    sort_order = VALUES(sort_order),
    visible = VALUES(visible);

-- 已启用角色：按 permission_code 授予对应页面菜单。
INSERT INTO role_menus (tenant_id, role_id, menu_id)
SELECT r.tenant_id, r.id, m.id
FROM roles r
JOIN menus m ON m.visible = 1
    AND m.permission_code IS NOT NULL
    AND m.permission_code <> ''
JOIN role_permissions rp ON rp.tenant_id = r.tenant_id AND rp.role_id = r.id
JOIN permissions p ON p.id = rp.permission_id AND p.code = m.permission_code
WHERE r.status = 1
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

-- 为已授权页面补齐可见祖先目录，保证菜单树完整。
INSERT INTO role_menus (tenant_id, role_id, menu_id)
SELECT DISTINCT rm.tenant_id, rm.role_id, parent.id
FROM role_menus rm
JOIN menus child ON child.id = rm.menu_id
JOIN menus parent ON parent.id = child.parent_id AND parent.visible = 1
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

-- +goose Down
DELETE rm FROM role_menus rm
WHERE rm.menu_id IN (
    '01JMENU0000000000000000001',
    '01JMENU0000000000000000010',
    '01JMENU0000000000000000020',
    '01JMENU0000000000000000030',
    '01JMENU0000000000000000040',
    '01JMENU0000000000000000050',
    '01JMENU0000000000000000060',
    '01JMENU0000000000000000070',
    '01JMENU0000000000000000080'
);

DELETE FROM menus WHERE id IN (
    '01JMENU0000000000000000001',
    '01JMENU0000000000000000010',
    '01JMENU0000000000000000020',
    '01JMENU0000000000000000030',
    '01JMENU0000000000000000040',
    '01JMENU0000000000000000050',
    '01JMENU0000000000000000060',
    '01JMENU0000000000000000070',
    '01JMENU0000000000000000080'
);
