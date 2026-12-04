-- +goose Up
-- 收银桌面历史订单页。复用 order.read，不新增权限。
-- 受众为 tenant：平台管理员不查看门店订单。
INSERT INTO menus (id, parent_id, code, name, route, icon, permission_code, menu_type, sort_order, visible, audience)
VALUES (
    '01JMENU0000000000000000100',
    NULL,
    'menu.orders',
    '历史订单',
    'orders',
    'scroll-text',
    'order.read',
    'page',
    15,
    1,
    'tenant'
)
ON DUPLICATE KEY UPDATE
    parent_id = VALUES(parent_id),
    name = VALUES(name),
    route = VALUES(route),
    icon = VALUES(icon),
    permission_code = VALUES(permission_code),
    menu_type = VALUES(menu_type),
    sort_order = VALUES(sort_order),
    visible = VALUES(visible),
    audience = VALUES(audience);

-- 已启用且已有 order.read 的角色回填历史订单菜单。
INSERT INTO role_menus (tenant_id, role_id, menu_id)
SELECT r.tenant_id, r.id, m.id
FROM roles r
JOIN menus m ON m.id = '01JMENU0000000000000000100' AND m.visible = 1
JOIN role_permissions rp ON rp.tenant_id = r.tenant_id AND rp.role_id = r.id
JOIN permissions p ON p.id = rp.permission_id AND p.code = m.permission_code
WHERE r.status = 1
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

-- +goose Down
DELETE rm FROM role_menus rm WHERE rm.menu_id = '01JMENU0000000000000000100';
DELETE FROM menus WHERE id = '01JMENU0000000000000000100';
