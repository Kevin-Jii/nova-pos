-- +goose Up
-- 修复打印机菜单与平台菜单撞号：00037 给打印机菜单用的 ID 与 00023 的平台菜单
-- menu.menus 相同（同为 01JMENU0000000000000000090），且其 ON DUPLICATE KEY UPDATE
-- 未包含 code / audience 两列，迁移执行后该行实际是「code=menu.menus、
-- audience=platform、其余字段为打印机菜单」，导致打印机菜单被租户端权限树按
-- audience IN ('tenant','all') 过滤掉（侧边栏按 role_menus 展示，所以看得见却分配不了）。
-- 本迁移把打印机菜单拆到独立 ID，并把原行恢复为 00023 的平台菜单定义；
-- 已按撞号行授予的 role_menus 中，持有 printer.read 的角色改指新菜单行。
-- 对全新安装（00037 已修正）本迁移为无副作用的等值更新。
INSERT INTO menus (id, parent_id, code, name, route, icon, permission_code, menu_type, sort_order, visible, audience)
VALUES ('01JMENU0000000000000000110', NULL, 'menu.printers', '打印机', 'printers', 'printer', 'printer.read', 'page', 85, 1, 'tenant')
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

UPDATE menus SET
    parent_id = NULL,
    code = 'menu.menus',
    name = '菜单',
    route = 'menus',
    icon = 'panel-left',
    permission_code = NULL,
    menu_type = 'page',
    sort_order = 8,
    visible = 1,
    audience = 'platform'
WHERE id = '01JMENU0000000000000000090';

INSERT INTO role_menus (tenant_id, role_id, menu_id)
SELECT rm.tenant_id, rm.role_id, '01JMENU0000000000000000110'
FROM role_menus rm
JOIN role_permissions rp ON rp.tenant_id = rm.tenant_id AND rp.role_id = rm.role_id
JOIN permissions p ON p.id = rp.permission_id AND p.code = 'printer.read'
WHERE rm.menu_id = '01JMENU0000000000000000090'
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

DELETE rm FROM role_menus rm
JOIN role_permissions rp ON rp.tenant_id = rm.tenant_id AND rp.role_id = rm.role_id
JOIN permissions p ON p.id = rp.permission_id AND p.code = 'printer.read'
WHERE rm.menu_id = '01JMENU0000000000000000090';

-- +goose Down
DELETE rm FROM role_menus rm WHERE rm.menu_id = '01JMENU0000000000000000110';
DELETE FROM menus WHERE id = '01JMENU0000000000000000110';
