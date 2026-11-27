-- +goose Up
-- 菜单受众：platform 仅平台可见，tenant 仅租户可见，all 两边都可见。
ALTER TABLE menus
    ADD COLUMN audience VARCHAR(16) NOT NULL DEFAULT 'all' COMMENT 'platform, tenant, all' AFTER visible;

UPDATE menus SET audience = 'platform' WHERE code IN ('menu.restaurants');
UPDATE menus SET audience = 'tenant' WHERE code IN ('menu.pos', 'menu.tables', 'menu.catalog', 'menu.settings');
UPDATE menus SET audience = 'all' WHERE code IN ('menu.users', 'menu.roles', 'menu.shifts', 'menu.org');

-- 平台超级管理员使用的菜单定义管理页。
INSERT INTO menus (id, parent_id, code, name, route, icon, permission_code, menu_type, sort_order, visible, audience)
VALUES ('01JMENU0000000000000000090', NULL, 'menu.menus', '菜单', 'menus', 'panel-left', NULL, 'page', 8, 1, 'platform')
ON DUPLICATE KEY UPDATE
    name = VALUES(name),
    route = VALUES(route),
    icon = VALUES(icon),
    permission_code = VALUES(permission_code),
    menu_type = VALUES(menu_type),
    sort_order = VALUES(sort_order),
    visible = VALUES(visible),
    audience = VALUES(audience);

-- +goose Down
DELETE FROM role_menus WHERE menu_id = '01JMENU0000000000000000090';
DELETE FROM menus WHERE id = '01JMENU0000000000000000090';
ALTER TABLE menus DROP COLUMN audience;
