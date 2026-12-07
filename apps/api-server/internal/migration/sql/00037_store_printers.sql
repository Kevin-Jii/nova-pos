-- +goose Up
-- 门店打印机配置：打印机档案（芯烨云 SN + 用途 + 份数）与门店级自动打印开关；
-- 新增 printer.read / printer.manage 权限并授予内置门店管理员与超级管理员；
-- 新增桌面菜单「打印机」（route=printers），按 00022 的方式按权限回填 role_menus。
CREATE TABLE store_printers (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    sn VARCHAR(64) NOT NULL,
    name VARCHAR(128) NOT NULL,
    purpose VARCHAR(16) NOT NULL DEFAULT 'receipt',
    copies INT NOT NULL DEFAULT 1,
    status TINYINT NOT NULL DEFAULT 1,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_store_printers_tenant_sn (tenant_id, sn),
    KEY idx_store_printers_store (tenant_id, store_id),
    CONSTRAINT chk_store_printers_purpose CHECK (purpose IN ('receipt', 'kitchen', 'label')),
    CONSTRAINT chk_store_printers_copies CHECK (copies >= 1 AND copies <= 9),
    CONSTRAINT chk_store_printers_status CHECK (status IN (1, 2))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE store_print_settings (
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    auto_print_kitchen TINYINT NOT NULL DEFAULT 0,
    auto_print_receipt TINYINT NOT NULL DEFAULT 0,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (tenant_id, store_id),
    CONSTRAINT chk_store_print_settings_flags CHECK (auto_print_kitchen IN (0, 1) AND auto_print_receipt IN (0, 1))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO permissions (id, code, name, module, description) VALUES
    ('01JPRN00000000000000000001', 'printer.read', '查看打印机配置', 'printer', '查看门店打印机与打印设置'),
    ('01JPRN00000000000000000002', 'printer.manage', '管理打印机配置', 'printer', '维护门店打印机与打印设置');

INSERT INTO role_permissions (tenant_id, role_id, permission_id)
SELECT r.tenant_id, r.id, p.id
FROM roles r
JOIN permissions p ON p.code IN ('printer.read', 'printer.manage')
WHERE r.code IN ('store_admin', 'super_admin') AND r.built_in = 1 AND r.status = 1
ON DUPLICATE KEY UPDATE permission_id = VALUES(permission_id);

INSERT INTO menus (id, parent_id, code, name, route, icon, permission_code, menu_type, sort_order, visible, audience)
VALUES ('01JMENU0000000000000000110', NULL, 'menu.printers', '打印机', 'printers', 'printer', 'printer.read', 'page', 85, 1, 'tenant')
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

INSERT INTO role_menus (tenant_id, role_id, menu_id)
SELECT r.tenant_id, r.id, m.id
FROM roles r
JOIN menus m ON m.id = '01JMENU0000000000000000110'
JOIN role_permissions rp ON rp.tenant_id = r.tenant_id AND rp.role_id = r.id
JOIN permissions p ON p.id = rp.permission_id AND p.code = m.permission_code
WHERE r.status = 1
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

-- +goose Down
DELETE rm FROM role_menus rm WHERE rm.menu_id = '01JMENU0000000000000000110';
DELETE FROM menus WHERE id = '01JMENU0000000000000000110';
DELETE rp FROM role_permissions rp
JOIN permissions p ON p.id = rp.permission_id
WHERE p.code IN ('printer.read', 'printer.manage');
DELETE FROM permissions WHERE code IN ('printer.read', 'printer.manage');
DROP TABLE store_print_settings;
DROP TABLE store_printers;
