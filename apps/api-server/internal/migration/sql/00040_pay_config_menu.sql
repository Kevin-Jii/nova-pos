-- +goose Up
-- 新增「支付配置」菜单（租户端，route=pay-config），可见性由 payment.config.manage 权限控制，
-- 并回填给已持有该权限的角色（store_admin / super_admin 已在 00035 获授）。
INSERT INTO menus (id, parent_id, code, name, route, icon, permission_code, menu_type, sort_order, visible, audience)
VALUES ('01JMENU0000000000000000120', NULL, 'menu.pay_config', '支付配置', 'pay-config', 'wallet', 'payment.config.manage', 'page', 86, 1, 'tenant')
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
JOIN menus m ON m.id = '01JMENU0000000000000000120'
JOIN role_permissions rp ON rp.tenant_id = r.tenant_id AND rp.role_id = r.id
JOIN permissions p ON p.id = rp.permission_id AND p.code = m.permission_code
WHERE r.status = 1
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

-- +goose Down
DELETE rm FROM role_menus rm WHERE rm.menu_id = '01JMENU0000000000000000120';
DELETE FROM menus WHERE id = '01JMENU0000000000000000120';
