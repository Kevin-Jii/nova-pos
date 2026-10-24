-- +goose Up
-- Composite tenant/object keys prevent a tenant-scoped child row from pointing
-- at an object owned by another tenant. The identity tables keep their original
-- primary keys; these redundant unique keys make the composite FKs legal in MySQL.
ALTER TABLE stores ADD UNIQUE KEY uk_stores_tenant_id (tenant_id, id);
ALTER TABLE users ADD UNIQUE KEY uk_users_tenant_id (tenant_id, id);

INSERT INTO permissions (id, code, name, module, description) VALUES
    ('01JCATA10GREAD000000000000', 'catalog.read', '查看菜单', 'catalog', '查看分类、商品、SKU 与门店菜单'),
    ('01JCATA10GWRT0000000000000', 'catalog.write', '维护菜单', 'catalog', '维护分类、商品、SKU 与门店覆盖'),
    ('01JCATA10GR1S0000000000000', 'catalog.publish', '发布菜单', 'catalog', '发布门店不可变菜单版本');

CREATE TABLE catalog_categories (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    parent_id CHAR(26) NULL,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(128) NOT NULL,
    description VARCHAR(500) NOT NULL DEFAULT '',
    sort_order INT NOT NULL DEFAULT 0,
    status TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1 active, 2 disabled',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_catalog_categories_tenant_id (tenant_id, id),
    UNIQUE KEY uk_catalog_categories_tenant_code (tenant_id, code),
    KEY idx_catalog_categories_tenant_parent_sort (tenant_id, parent_id, sort_order),
    KEY idx_catalog_categories_tenant_status (tenant_id, status),
    CONSTRAINT fk_catalog_categories_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_catalog_categories_parent FOREIGN KEY (tenant_id, parent_id) REFERENCES catalog_categories (tenant_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE catalog_products (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    category_id CHAR(26) NOT NULL,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(128) NOT NULL,
    description VARCHAR(1000) NOT NULL DEFAULT '',
    image_url VARCHAR(500) NOT NULL DEFAULT '',
    product_type VARCHAR(16) NOT NULL DEFAULT 'standard' COMMENT 'standard, combo',
    sort_order INT NOT NULL DEFAULT 0,
    status TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1 active, 2 disabled',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_catalog_products_tenant_id (tenant_id, id),
    UNIQUE KEY uk_catalog_products_tenant_code (tenant_id, code),
    KEY idx_catalog_products_tenant_category_sort (tenant_id, category_id, sort_order),
    KEY idx_catalog_products_tenant_status (tenant_id, status),
    CONSTRAINT fk_catalog_products_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_catalog_products_category FOREIGN KEY (tenant_id, category_id) REFERENCES catalog_categories (tenant_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE catalog_skus (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    product_id CHAR(26) NOT NULL,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(128) NOT NULL,
    barcode VARCHAR(64) NULL,
    price_amount BIGINT NOT NULL COMMENT 'minimum currency unit',
    cost_amount BIGINT NULL COMMENT 'minimum currency unit',
    is_default TINYINT(1) NOT NULL DEFAULT 0,
    sort_order INT NOT NULL DEFAULT 0,
    status TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1 active, 2 disabled',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_catalog_skus_tenant_id (tenant_id, id),
    UNIQUE KEY uk_catalog_skus_tenant_code (tenant_id, code),
    UNIQUE KEY uk_catalog_skus_tenant_barcode (tenant_id, barcode),
    KEY idx_catalog_skus_tenant_product_sort (tenant_id, product_id, sort_order),
    KEY idx_catalog_skus_tenant_status (tenant_id, status),
    CONSTRAINT fk_catalog_skus_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_catalog_skus_product FOREIGN KEY (tenant_id, product_id) REFERENCES catalog_products (tenant_id, id),
    CONSTRAINT chk_catalog_skus_price_nonnegative CHECK (price_amount >= 0),
    CONSTRAINT chk_catalog_skus_cost_nonnegative CHECK (cost_amount IS NULL OR cost_amount >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE catalog_spec_groups (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(128) NOT NULL,
    selection_mode VARCHAR(16) NOT NULL DEFAULT 'single' COMMENT 'single, multiple',
    min_select SMALLINT UNSIGNED NOT NULL DEFAULT 1,
    max_select SMALLINT UNSIGNED NOT NULL DEFAULT 1,
    sort_order INT NOT NULL DEFAULT 0,
    status TINYINT UNSIGNED NOT NULL DEFAULT 1,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_catalog_spec_groups_tenant_id (tenant_id, id),
    UNIQUE KEY uk_catalog_spec_groups_tenant_code (tenant_id, code),
    KEY idx_catalog_spec_groups_tenant_status (tenant_id, status),
    CONSTRAINT fk_catalog_spec_groups_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT chk_catalog_spec_groups_range CHECK (max_select >= min_select)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE catalog_spec_values (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    spec_group_id CHAR(26) NOT NULL,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(128) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    status TINYINT UNSIGNED NOT NULL DEFAULT 1,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_catalog_spec_values_tenant_id (tenant_id, id),
    UNIQUE KEY uk_catalog_spec_values_group_code (tenant_id, spec_group_id, code),
    KEY idx_catalog_spec_values_group_sort (tenant_id, spec_group_id, sort_order),
    CONSTRAINT fk_catalog_spec_values_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_catalog_spec_values_group FOREIGN KEY (tenant_id, spec_group_id) REFERENCES catalog_spec_groups (tenant_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE catalog_product_spec_groups (
    tenant_id CHAR(26) NOT NULL,
    product_id CHAR(26) NOT NULL,
    spec_group_id CHAR(26) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (tenant_id, product_id, spec_group_id),
    KEY idx_catalog_product_specs_group (tenant_id, spec_group_id),
    CONSTRAINT fk_catalog_product_specs_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_catalog_product_specs_product FOREIGN KEY (tenant_id, product_id) REFERENCES catalog_products (tenant_id, id),
    CONSTRAINT fk_catalog_product_specs_group FOREIGN KEY (tenant_id, spec_group_id) REFERENCES catalog_spec_groups (tenant_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE catalog_sku_spec_values (
    tenant_id CHAR(26) NOT NULL,
    sku_id CHAR(26) NOT NULL,
    spec_value_id CHAR(26) NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (tenant_id, sku_id, spec_value_id),
    KEY idx_catalog_sku_specs_value (tenant_id, spec_value_id),
    CONSTRAINT fk_catalog_sku_specs_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_catalog_sku_specs_sku FOREIGN KEY (tenant_id, sku_id) REFERENCES catalog_skus (tenant_id, id),
    CONSTRAINT fk_catalog_sku_specs_value FOREIGN KEY (tenant_id, spec_value_id) REFERENCES catalog_spec_values (tenant_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE catalog_modifier_groups (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(128) NOT NULL,
    min_select SMALLINT UNSIGNED NOT NULL DEFAULT 0,
    max_select SMALLINT UNSIGNED NOT NULL DEFAULT 1,
    allow_repeat TINYINT(1) NOT NULL DEFAULT 0,
    sort_order INT NOT NULL DEFAULT 0,
    status TINYINT UNSIGNED NOT NULL DEFAULT 1,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_catalog_modifier_groups_tenant_id (tenant_id, id),
    UNIQUE KEY uk_catalog_modifier_groups_tenant_code (tenant_id, code),
    KEY idx_catalog_modifier_groups_tenant_status (tenant_id, status),
    CONSTRAINT fk_catalog_modifier_groups_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT chk_catalog_modifier_groups_range CHECK (max_select >= min_select)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE catalog_modifiers (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    modifier_group_id CHAR(26) NOT NULL,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(128) NOT NULL,
    price_amount BIGINT NOT NULL DEFAULT 0 COMMENT 'minimum currency unit',
    sort_order INT NOT NULL DEFAULT 0,
    status TINYINT UNSIGNED NOT NULL DEFAULT 1,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_catalog_modifiers_tenant_id (tenant_id, id),
    UNIQUE KEY uk_catalog_modifiers_group_code (tenant_id, modifier_group_id, code),
    KEY idx_catalog_modifiers_group_sort (tenant_id, modifier_group_id, sort_order),
    CONSTRAINT fk_catalog_modifiers_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_catalog_modifiers_group FOREIGN KEY (tenant_id, modifier_group_id) REFERENCES catalog_modifier_groups (tenant_id, id),
    CONSTRAINT chk_catalog_modifiers_price_nonnegative CHECK (price_amount >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE catalog_product_modifier_groups (
    tenant_id CHAR(26) NOT NULL,
    product_id CHAR(26) NOT NULL,
    modifier_group_id CHAR(26) NOT NULL,
    min_select SMALLINT UNSIGNED NULL COMMENT 'NULL uses group default',
    max_select SMALLINT UNSIGNED NULL COMMENT 'NULL uses group default',
    sort_order INT NOT NULL DEFAULT 0,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (tenant_id, product_id, modifier_group_id),
    KEY idx_catalog_product_modifiers_group (tenant_id, modifier_group_id),
    CONSTRAINT fk_catalog_product_modifiers_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_catalog_product_modifiers_product FOREIGN KEY (tenant_id, product_id) REFERENCES catalog_products (tenant_id, id),
    CONSTRAINT fk_catalog_product_modifiers_group FOREIGN KEY (tenant_id, modifier_group_id) REFERENCES catalog_modifier_groups (tenant_id, id),
    CONSTRAINT chk_catalog_product_modifiers_range CHECK (max_select IS NULL OR min_select IS NULL OR max_select >= min_select)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE catalog_combos (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    product_id CHAR(26) NOT NULL COMMENT 'sellable product whose product_type is combo',
    code VARCHAR(64) NOT NULL,
    name VARCHAR(128) NOT NULL,
    status TINYINT UNSIGNED NOT NULL DEFAULT 1,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_catalog_combos_tenant_id (tenant_id, id),
    UNIQUE KEY uk_catalog_combos_tenant_product (tenant_id, product_id),
    UNIQUE KEY uk_catalog_combos_tenant_code (tenant_id, code),
    KEY idx_catalog_combos_tenant_status (tenant_id, status),
    CONSTRAINT fk_catalog_combos_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_catalog_combos_product FOREIGN KEY (tenant_id, product_id) REFERENCES catalog_products (tenant_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE catalog_combo_groups (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    combo_id CHAR(26) NOT NULL,
    name VARCHAR(128) NOT NULL,
    min_select SMALLINT UNSIGNED NOT NULL DEFAULT 1,
    max_select SMALLINT UNSIGNED NOT NULL DEFAULT 1,
    sort_order INT NOT NULL DEFAULT 0,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_catalog_combo_groups_tenant_id (tenant_id, id),
    KEY idx_catalog_combo_groups_combo_sort (tenant_id, combo_id, sort_order),
    CONSTRAINT fk_catalog_combo_groups_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_catalog_combo_groups_combo FOREIGN KEY (tenant_id, combo_id) REFERENCES catalog_combos (tenant_id, id),
    CONSTRAINT chk_catalog_combo_groups_range CHECK (max_select >= min_select)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE catalog_combo_options (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    combo_group_id CHAR(26) NOT NULL,
    sku_id CHAR(26) NOT NULL,
    price_delta_amount BIGINT NOT NULL DEFAULT 0 COMMENT 'minimum currency unit; may be negative',
    is_default TINYINT(1) NOT NULL DEFAULT 0,
    sort_order INT NOT NULL DEFAULT 0,
    status TINYINT UNSIGNED NOT NULL DEFAULT 1,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_catalog_combo_options_tenant_id (tenant_id, id),
    UNIQUE KEY uk_catalog_combo_options_group_sku (tenant_id, combo_group_id, sku_id),
    KEY idx_catalog_combo_options_group_sort (tenant_id, combo_group_id, sort_order),
    KEY idx_catalog_combo_options_sku (tenant_id, sku_id),
    CONSTRAINT fk_catalog_combo_options_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_catalog_combo_options_group FOREIGN KEY (tenant_id, combo_group_id) REFERENCES catalog_combo_groups (tenant_id, id),
    CONSTRAINT fk_catalog_combo_options_sku FOREIGN KEY (tenant_id, sku_id) REFERENCES catalog_skus (tenant_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE store_sku_overrides (
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    sku_id CHAR(26) NOT NULL,
    price_amount BIGINT NULL COMMENT 'minimum currency unit; NULL uses catalog SKU price',
    is_available TINYINT(1) NULL COMMENT 'NULL uses catalog SKU status',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (tenant_id, store_id, sku_id),
    KEY idx_store_sku_overrides_sku (tenant_id, sku_id),
    CONSTRAINT fk_store_sku_overrides_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_store_sku_overrides_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT fk_store_sku_overrides_sku FOREIGN KEY (tenant_id, sku_id) REFERENCES catalog_skus (tenant_id, id),
    CONSTRAINT chk_store_sku_overrides_price_nonnegative CHECK (price_amount IS NULL OR price_amount >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- One row per store is locked with SELECT ... FOR UPDATE while publishing. It
-- serializes version assignment without making the immutable release rows mutable.
CREATE TABLE store_menu_states (
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    current_version BIGINT UNSIGNED NOT NULL DEFAULT 0,
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (tenant_id, store_id),
    CONSTRAINT fk_store_menu_states_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_store_menu_states_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE store_menu_publications (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    version BIGINT UNSIGNED NOT NULL,
    idempotency_key VARCHAR(128) NOT NULL,
    snapshot JSON NOT NULL,
    snapshot_sha256 CHAR(64) NOT NULL,
    published_by CHAR(26) NOT NULL,
    published_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_store_menu_publications_tenant_id (tenant_id, id),
    UNIQUE KEY uk_store_menu_publications_store_version (tenant_id, store_id, version),
    UNIQUE KEY uk_store_menu_publications_store_idempotency (tenant_id, store_id, idempotency_key),
    KEY idx_store_menu_publications_store_published (tenant_id, store_id, published_at),
    KEY idx_store_menu_publications_publisher (tenant_id, published_by),
    CONSTRAINT fk_store_menu_publications_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_store_menu_publications_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT fk_store_menu_publications_publisher FOREIGN KEY (tenant_id, published_by) REFERENCES users (tenant_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Release snapshots are append-only by repository contract: the application
-- exposes Insert/Read operations only, and corrections create a new version.
-- Production grants should likewise deny UPDATE/DELETE on this table. Avoiding
-- triggers keeps migrations compatible with least-privilege MySQL accounts when
-- binary logging is enabled.

-- +goose Down
DROP TABLE IF EXISTS store_menu_publications;
DROP TABLE IF EXISTS store_menu_states;
DROP TABLE IF EXISTS store_sku_overrides;
DROP TABLE IF EXISTS catalog_combo_options;
DROP TABLE IF EXISTS catalog_combo_groups;
DROP TABLE IF EXISTS catalog_combos;
DROP TABLE IF EXISTS catalog_product_modifier_groups;
DROP TABLE IF EXISTS catalog_modifiers;
DROP TABLE IF EXISTS catalog_modifier_groups;
DROP TABLE IF EXISTS catalog_sku_spec_values;
DROP TABLE IF EXISTS catalog_product_spec_groups;
DROP TABLE IF EXISTS catalog_spec_values;
DROP TABLE IF EXISTS catalog_spec_groups;
DROP TABLE IF EXISTS catalog_skus;
DROP TABLE IF EXISTS catalog_products;
DROP TABLE IF EXISTS catalog_categories;
DELETE FROM role_permissions WHERE permission_id IN (
    '01JCATA10GREAD000000000000',
    '01JCATA10GWRT0000000000000',
    '01JCATA10GR1S0000000000000'
);
DELETE FROM permissions WHERE id IN (
    '01JCATA10GREAD000000000000',
    '01JCATA10GWRT0000000000000',
    '01JCATA10GR1S0000000000000'
);
ALTER TABLE users DROP INDEX uk_users_tenant_id;
ALTER TABLE stores DROP INDEX uk_stores_tenant_id;
