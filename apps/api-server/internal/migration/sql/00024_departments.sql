-- +goose Up
-- 租户级组织部门：员工可归属部门。这不是后厨出品部门。
-- status：1 启用，0 停用。tenant 内 code 唯一，编码由应用层生成。

CREATE TABLE departments (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    parent_id CHAR(26) NULL,
    code VARCHAR(32) NOT NULL,
    name VARCHAR(128) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    status TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1 enabled, 0 disabled',
    remark VARCHAR(255) NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_departments_tenant_code (tenant_id, code),
    KEY idx_departments_tenant_parent (tenant_id, parent_id),
    KEY idx_departments_tenant_status (tenant_id, status),
    CONSTRAINT fk_departments_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_departments_parent FOREIGN KEY (parent_id) REFERENCES departments (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE users
    ADD COLUMN department_id CHAR(26) NULL AFTER status,
    ADD KEY idx_users_tenant_department (tenant_id, department_id),
    ADD CONSTRAINT fk_users_department FOREIGN KEY (department_id) REFERENCES departments (id);

INSERT INTO permissions (id, code, name, module, description) VALUES
    ('01JDEPT0000000000000000001', 'department.read', '查看部门', 'identity', '查看租户组织部门架构'),
    ('01JDEPT0000000000000000002', 'department.create', '新建部门', 'identity', '创建租户组织部门'),
    ('01JDEPT0000000000000000003', 'department.update', '编辑部门', 'identity', '编辑租户组织部门资料与上级'),
    ('01JDEPT0000000000000000004', 'department.disable', '启停部门', 'identity', '启用或停用租户组织部门');

INSERT INTO role_permissions (tenant_id, role_id, permission_id)
SELECT r.tenant_id, r.id, p.id
FROM roles r
JOIN permissions p ON p.code IN ('department.read', 'department.create', 'department.update', 'department.disable')
WHERE r.code IN ('super_admin', 'store_admin') AND r.built_in = 1 AND r.status = 1
ON DUPLICATE KEY UPDATE permission_id = VALUES(permission_id);

INSERT INTO menus (id, parent_id, code, name, route, icon, permission_code, menu_type, sort_order, visible, audience)
VALUES (
    '01JMENU0000000000000000045',
    '01JMENU0000000000000000001',
    'menu.departments',
    '部门',
    'departments',
    'network',
    'department.read',
    'page',
    55,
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

-- 已启用且已有 department.read 的角色回填部门菜单。
INSERT INTO role_menus (tenant_id, role_id, menu_id)
SELECT r.tenant_id, r.id, m.id
FROM roles r
JOIN menus m ON m.id = '01JMENU0000000000000000045' AND m.visible = 1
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
DELETE rm FROM role_menus rm WHERE rm.menu_id = '01JMENU0000000000000000045';
DELETE FROM menus WHERE id = '01JMENU0000000000000000045';

DELETE rp FROM role_permissions rp
JOIN permissions p ON p.id = rp.permission_id
WHERE p.code IN ('department.read', 'department.create', 'department.update', 'department.disable');

DELETE FROM permissions WHERE code IN (
    'department.read', 'department.create', 'department.update', 'department.disable'
);

ALTER TABLE users DROP FOREIGN KEY fk_users_department;
ALTER TABLE users DROP INDEX idx_users_tenant_department;
ALTER TABLE users DROP COLUMN department_id;

DROP TABLE departments;
