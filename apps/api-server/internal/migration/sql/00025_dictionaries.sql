-- +goose Up
-- 租户级数据字典：字典类型与字典项。status：1 启用，0 停用。
-- 类型编码在租户内唯一，项编码在同一类型内唯一。编码由调用方录入，创建后不可修改。

CREATE TABLE dictionary_types (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(128) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    status TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1 enabled, 0 disabled',
    remark VARCHAR(255) NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_dictionary_types_tenant_code (tenant_id, code),
    KEY idx_dictionary_types_tenant_status (tenant_id, status),
    CONSTRAINT fk_dictionary_types_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE dictionary_items (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    type_id CHAR(26) NOT NULL,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(128) NOT NULL,
    value VARCHAR(255) NULL,
    sort_order INT NOT NULL DEFAULT 0,
    status TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1 enabled, 0 disabled',
    remark VARCHAR(255) NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_dictionary_items_tenant_type_code (tenant_id, type_id, code),
    KEY idx_dictionary_items_tenant_type_status (tenant_id, type_id, status),
    CONSTRAINT fk_dictionary_items_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_dictionary_items_type FOREIGN KEY (type_id) REFERENCES dictionary_types (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO permissions (id, code, name, module, description) VALUES
    ('01JDICT0000000000000000001', 'dictionary.read', '查看数据字典', 'dictionary', '查看租户数据字典类型与字典项'),
    ('01JDICT0000000000000000002', 'dictionary.create', '新建数据字典', 'dictionary', '创建租户数据字典类型与字典项'),
    ('01JDICT0000000000000000003', 'dictionary.update', '编辑数据字典', 'dictionary', '编辑或删除租户数据字典类型与字典项'),
    ('01JDICT0000000000000000004', 'dictionary.disable', '启停数据字典', 'dictionary', '启用或停用租户数据字典类型与字典项');

INSERT INTO role_permissions (tenant_id, role_id, permission_id)
SELECT r.tenant_id, r.id, p.id
FROM roles r
JOIN permissions p ON p.code IN ('dictionary.read', 'dictionary.create', 'dictionary.update', 'dictionary.disable')
WHERE r.code IN ('super_admin', 'store_admin') AND r.built_in = 1 AND r.status = 1
ON DUPLICATE KEY UPDATE permission_id = VALUES(permission_id);

INSERT INTO menus (id, parent_id, code, name, route, icon, permission_code, menu_type, sort_order, visible, audience)
VALUES (
    '01JMENU0000000000000000046',
    '01JMENU0000000000000000001',
    'menu.dictionaries',
    '字典',
    'dictionaries',
    'scroll-text',
    'dictionary.read',
    'page',
    65,
    1,
    'all'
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

-- 已启用且已有 dictionary.read 的角色回填字典菜单。
INSERT INTO role_menus (tenant_id, role_id, menu_id)
SELECT r.tenant_id, r.id, m.id
FROM roles r
JOIN menus m ON m.id = '01JMENU0000000000000000046' AND m.visible = 1
JOIN role_permissions rp ON rp.tenant_id = r.tenant_id AND rp.role_id = r.id
JOIN permissions p ON p.id = rp.permission_id AND p.code = m.permission_code
WHERE r.status = 1
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

-- 补齐可见祖先目录，保证组织管理目录出现在侧栏。
INSERT INTO role_menus (tenant_id, role_id, menu_id)
SELECT DISTINCT rm.tenant_id, rm.role_id, parent.id
FROM role_menus rm
JOIN menus child ON child.id = rm.menu_id
JOIN menus parent ON parent.id = child.parent_id AND parent.visible = 1
ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id);

-- +goose Down
DELETE rm FROM role_menus rm WHERE rm.menu_id = '01JMENU0000000000000000046';
DELETE FROM menus WHERE id = '01JMENU0000000000000000046';

DELETE rp FROM role_permissions rp
JOIN permissions p ON p.id = rp.permission_id
WHERE p.code IN ('dictionary.read', 'dictionary.create', 'dictionary.update', 'dictionary.disable');

DELETE FROM permissions WHERE code IN (
    'dictionary.read', 'dictionary.create', 'dictionary.update', 'dictionary.disable'
);

DROP TABLE dictionary_items;
DROP TABLE dictionary_types;
