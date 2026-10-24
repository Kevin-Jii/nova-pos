-- +goose Up
-- Dining and ordering rows are scoped by both tenant and store. Redundant unique
-- keys make every cross-table tenant/store foreign key enforceable by MySQL.
ALTER TABLE store_menu_publications
    ADD UNIQUE KEY uk_store_menu_publications_tenant_store_id (tenant_id, store_id, id);

INSERT INTO permissions (id, code, name, module, description) VALUES
    ('01JDINE10GREAD000000000000', 'dining.read', '查看桌台', 'dining', '查看区域、桌台与就餐会话'),
    ('01JDINE10GMANAGE0000000000', 'dining.manage', '维护桌台', 'dining', '维护区域与桌台配置'),
    ('01JDINE10GOPEN000000000000', 'dining.session.open', '开台', 'dining', '开启堂食就餐会话'),
    ('01JDINE10GCLOSE00000000000', 'dining.session.close', '关台', 'dining', '关闭堂食就餐会话'),
    ('01JORDER0GREAD000000000000', 'order.read', '查看订单', 'order', '查看门店订单'),
    ('01JORDER0GCREATE0000000000', 'order.create', '创建订单', 'order', '创建堂食、外带或快餐订单'),
    ('01JORDER0GMODIFY0000000000', 'order.modify', '修改订单', 'order', '修改订单及追加菜品'),
    ('01JORDER0GCONFIRM000000000', 'order.confirm', '确认订单', 'order', '确认订单并进入制作流程'),
    ('01JORDER0GRETURN0000000000', 'order.return', '退菜', 'order', '登记订单退菜事实'),
    ('01JORDER0GCANCEL0000000000', 'order.cancel', '取消订单', 'order', '取消订单'),
    ('01JORDER0GCOMPLT0000000000', 'order.complete', '完成订单', 'order', '完成订单');

CREATE TABLE dining_areas (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(128) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    status TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1 active, 2 disabled',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_dining_areas_tenant_store_id (tenant_id, store_id, id),
    UNIQUE KEY uk_dining_areas_store_code (tenant_id, store_id, code),
    KEY idx_dining_areas_store_status_sort (tenant_id, store_id, status, sort_order),
    CONSTRAINT fk_dining_areas_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_dining_areas_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT chk_dining_areas_status CHECK (status IN (1, 2))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE dining_tables (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    area_id CHAR(26) NOT NULL,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(128) NOT NULL,
    capacity SMALLINT UNSIGNED NOT NULL DEFAULT 1,
    sort_order INT NOT NULL DEFAULT 0,
    status TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1 active, 2 disabled; occupancy is derived from dining_sessions',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_dining_tables_tenant_store_id (tenant_id, store_id, id),
    UNIQUE KEY uk_dining_tables_store_code (tenant_id, store_id, code),
    KEY idx_dining_tables_area_status_sort (tenant_id, store_id, area_id, status, sort_order),
    CONSTRAINT fk_dining_tables_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_dining_tables_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT fk_dining_tables_area FOREIGN KEY (tenant_id, store_id, area_id) REFERENCES dining_areas (tenant_id, store_id, id),
    CONSTRAINT chk_dining_tables_capacity CHECK (capacity > 0),
    CONSTRAINT chk_dining_tables_status CHECK (status IN (1, 2))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE dining_sessions (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    table_id CHAR(26) NOT NULL,
    guest_count SMALLINT UNSIGNED NOT NULL DEFAULT 1,
    status VARCHAR(16) NOT NULL DEFAULT 'open' COMMENT 'open, closed, canceled',
    active_table_id CHAR(26) GENERATED ALWAYS AS (CASE WHEN status = 'open' THEN table_id ELSE NULL END) STORED,
    opened_by CHAR(26) NOT NULL,
    opened_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    closed_by CHAR(26) NULL,
    closed_at DATETIME(3) NULL,
    note VARCHAR(500) NOT NULL DEFAULT '',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_dining_sessions_tenant_store_id (tenant_id, store_id, id),
    UNIQUE KEY uk_dining_sessions_one_open_per_table (tenant_id, store_id, active_table_id),
    KEY idx_dining_sessions_table_opened (tenant_id, store_id, table_id, opened_at),
    KEY idx_dining_sessions_status_opened (tenant_id, store_id, status, opened_at),
    CONSTRAINT fk_dining_sessions_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_dining_sessions_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT fk_dining_sessions_table FOREIGN KEY (tenant_id, store_id, table_id) REFERENCES dining_tables (tenant_id, store_id, id),
    CONSTRAINT fk_dining_sessions_opened_by FOREIGN KEY (tenant_id, opened_by) REFERENCES users (tenant_id, id),
    CONSTRAINT fk_dining_sessions_closed_by FOREIGN KEY (tenant_id, closed_by) REFERENCES users (tenant_id, id),
    CONSTRAINT chk_dining_sessions_guest_count CHECK (guest_count > 0),
    CONSTRAINT chk_dining_sessions_status CHECK (status IN ('open', 'closed', 'canceled')),
    CONSTRAINT chk_dining_sessions_close_fields CHECK (
        (status = 'open' AND closed_at IS NULL AND closed_by IS NULL)
        OR (status IN ('closed', 'canceled') AND closed_at IS NOT NULL AND closed_by IS NOT NULL)
    )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE orders (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    order_no VARCHAR(64) NOT NULL,
    order_type VARCHAR(16) NOT NULL COMMENT 'dine_in, takeaway, quick_sale',
    fulfillment_type VARCHAR(16) NOT NULL COMMENT 'dine_in, takeaway',
    dining_session_id CHAR(26) NULL,
    menu_publication_id CHAR(26) NOT NULL COMMENT 'immutable menu snapshot used to price the order',
    status VARCHAR(16) NOT NULL DEFAULT 'draft' COMMENT 'draft, confirmed, preparing, ready, completed, canceled',
    held TINYINT(1) NOT NULL DEFAULT 0 COMMENT 'parked/held marker, independent from lifecycle status',
    guest_count SMALLINT UNSIGNED NOT NULL DEFAULT 1,
    subtotal_amount BIGINT NOT NULL DEFAULT 0,
    discount_amount BIGINT NOT NULL DEFAULT 0,
    service_charge_amount BIGINT NOT NULL DEFAULT 0,
    tax_amount BIGINT NOT NULL DEFAULT 0,
    rounding_amount BIGINT NOT NULL DEFAULT 0 COMMENT 'minimum currency unit; may be negative',
    total_amount BIGINT NOT NULL DEFAULT 0,
    note VARCHAR(1000) NOT NULL DEFAULT '',
    created_by CHAR(26) NOT NULL,
    confirmed_at DATETIME(3) NULL,
    completed_at DATETIME(3) NULL,
    canceled_at DATETIME(3) NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_orders_tenant_store_id (tenant_id, store_id, id),
    UNIQUE KEY uk_orders_store_order_no (tenant_id, store_id, order_no),
    KEY idx_orders_session_created (tenant_id, store_id, dining_session_id, created_at),
    KEY idx_orders_store_status_created (tenant_id, store_id, status, created_at),
    KEY idx_orders_menu_publication (tenant_id, store_id, menu_publication_id),
    CONSTRAINT fk_orders_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_orders_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT fk_orders_session FOREIGN KEY (tenant_id, store_id, dining_session_id) REFERENCES dining_sessions (tenant_id, store_id, id),
    CONSTRAINT fk_orders_menu_publication FOREIGN KEY (tenant_id, store_id, menu_publication_id) REFERENCES store_menu_publications (tenant_id, store_id, id),
    CONSTRAINT fk_orders_created_by FOREIGN KEY (tenant_id, created_by) REFERENCES users (tenant_id, id),
    CONSTRAINT chk_orders_type CHECK (order_type IN ('dine_in', 'takeaway', 'quick_sale')),
    CONSTRAINT chk_orders_fulfillment CHECK (fulfillment_type IN ('dine_in', 'takeaway')),
    CONSTRAINT chk_orders_session_type CHECK (
        (order_type = 'dine_in' AND fulfillment_type = 'dine_in' AND dining_session_id IS NOT NULL)
        OR (order_type IN ('takeaway', 'quick_sale') AND fulfillment_type = 'takeaway' AND dining_session_id IS NULL)
    ),
    CONSTRAINT chk_orders_status CHECK (status IN ('draft', 'confirmed', 'preparing', 'ready', 'completed', 'canceled')),
    CONSTRAINT chk_orders_held CHECK (held IN (0, 1)),
    CONSTRAINT chk_orders_guest_count CHECK (guest_count > 0),
    CONSTRAINT chk_orders_amounts CHECK (
        subtotal_amount >= 0 AND discount_amount >= 0 AND service_charge_amount >= 0
        AND tax_amount >= 0 AND total_amount >= 0
        AND total_amount = subtotal_amount - discount_amount + service_charge_amount + tax_amount + rounding_amount
    )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE order_items (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    order_id CHAR(26) NOT NULL,
    batch_no INT UNSIGNED NOT NULL DEFAULT 1 COMMENT 'incremented when dishes are added later',
    line_no INT UNSIGNED NOT NULL,
    sku_id CHAR(26) NULL COMMENT 'catalog trace only; snapshots remain authoritative',
    product_code VARCHAR(64) NOT NULL,
    product_name VARCHAR(128) NOT NULL,
    sku_code VARCHAR(64) NOT NULL,
    sku_name VARCHAR(128) NOT NULL,
    spec_snapshot JSON NOT NULL,
    modifier_snapshot JSON NOT NULL,
    combo_snapshot JSON NOT NULL,
    quantity INT UNSIGNED NOT NULL,
    unit_price_amount BIGINT NOT NULL,
    modifier_amount BIGINT NOT NULL DEFAULT 0,
    combo_delta_amount BIGINT NOT NULL DEFAULT 0 COMMENT 'minimum currency unit; may be negative',
    discount_amount BIGINT NOT NULL DEFAULT 0,
    total_amount BIGINT NOT NULL,
    status VARCHAR(24) NOT NULL DEFAULT 'active' COMMENT 'active, partially_returned, returned, canceled',
    note VARCHAR(500) NOT NULL DEFAULT '',
    created_by CHAR(26) NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_order_items_tenant_store_order_id (tenant_id, store_id, order_id, id),
    UNIQUE KEY uk_order_items_order_line (tenant_id, store_id, order_id, line_no),
    KEY idx_order_items_order_batch (tenant_id, store_id, order_id, batch_no, line_no),
    KEY idx_order_items_sku (tenant_id, sku_id),
    CONSTRAINT fk_order_items_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_order_items_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT fk_order_items_order FOREIGN KEY (tenant_id, store_id, order_id) REFERENCES orders (tenant_id, store_id, id),
    CONSTRAINT fk_order_items_sku FOREIGN KEY (tenant_id, sku_id) REFERENCES catalog_skus (tenant_id, id),
    CONSTRAINT fk_order_items_created_by FOREIGN KEY (tenant_id, created_by) REFERENCES users (tenant_id, id),
    CONSTRAINT chk_order_items_batch_line CHECK (batch_no > 0 AND line_no > 0),
    CONSTRAINT chk_order_items_quantity CHECK (quantity > 0),
    CONSTRAINT chk_order_items_status CHECK (status IN ('active', 'partially_returned', 'returned', 'canceled')),
    CONSTRAINT chk_order_items_amounts CHECK (
        unit_price_amount >= 0 AND modifier_amount >= 0 AND discount_amount >= 0 AND total_amount >= 0
        AND total_amount = (unit_price_amount * quantity) + modifier_amount + combo_delta_amount - discount_amount
    )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE order_item_returns (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    order_id CHAR(26) NOT NULL,
    order_item_id CHAR(26) NOT NULL,
    quantity INT UNSIGNED NOT NULL,
    return_amount BIGINT NOT NULL COMMENT 'minimum currency unit; a dish return fact, not a payment refund',
    reason VARCHAR(500) NOT NULL,
    returned_by CHAR(26) NOT NULL,
    returned_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_order_item_returns_tenant_store_id (tenant_id, store_id, id),
    KEY idx_order_item_returns_item_time (tenant_id, store_id, order_id, order_item_id, returned_at),
    CONSTRAINT fk_order_item_returns_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_order_item_returns_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT fk_order_item_returns_order FOREIGN KEY (tenant_id, store_id, order_id) REFERENCES orders (tenant_id, store_id, id),
    CONSTRAINT fk_order_item_returns_item FOREIGN KEY (tenant_id, store_id, order_id, order_item_id) REFERENCES order_items (tenant_id, store_id, order_id, id),
    CONSTRAINT fk_order_item_returns_returned_by FOREIGN KEY (tenant_id, returned_by) REFERENCES users (tenant_id, id),
    CONSTRAINT chk_order_item_returns_quantity CHECK (quantity > 0),
    CONSTRAINT chk_order_item_returns_amount CHECK (return_amount >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE order_events (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    order_id CHAR(26) NOT NULL,
    sequence_no BIGINT UNSIGNED NOT NULL,
    event_type VARCHAR(64) NOT NULL,
    from_status VARCHAR(16) NULL,
    to_status VARCHAR(16) NULL,
    actor_user_id CHAR(26) NULL,
    request_id VARCHAR(128) NOT NULL,
    payload JSON NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_order_events_tenant_store_id (tenant_id, store_id, id),
    UNIQUE KEY uk_order_events_order_sequence (tenant_id, store_id, order_id, sequence_no),
    KEY idx_order_events_order_created (tenant_id, store_id, order_id, created_at),
    KEY idx_order_events_request (tenant_id, request_id),
    CONSTRAINT fk_order_events_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_order_events_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT fk_order_events_order FOREIGN KEY (tenant_id, store_id, order_id) REFERENCES orders (tenant_id, store_id, id),
    CONSTRAINT fk_order_events_actor FOREIGN KEY (tenant_id, actor_user_id) REFERENCES users (tenant_id, id),
    CONSTRAINT chk_order_events_sequence CHECK (sequence_no > 0),
    CONSTRAINT chk_order_events_statuses CHECK (
        (from_status IS NULL OR from_status IN ('draft', 'confirmed', 'preparing', 'ready', 'completed', 'canceled'))
        AND (to_status IS NULL OR to_status IN ('draft', 'confirmed', 'preparing', 'ready', 'completed', 'canceled'))
    )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Order events are append-only by repository contract. The application exposes
-- Insert/Read operations only and production grants must deny UPDATE/DELETE.
-- State transitions and cumulative returned quantity are checked transactionally
-- by the service while locking the order and item rows; no privileged triggers.

CREATE TABLE idempotency_requests (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NULL,
    operation VARCHAR(64) NOT NULL,
    request_id VARCHAR(128) NOT NULL,
    request_sha256 CHAR(64) NOT NULL,
    status VARCHAR(16) NOT NULL DEFAULT 'processing' COMMENT 'processing, completed, failed',
    lease_owner VARCHAR(128) NULL,
    lease_expires_at DATETIME(3) NULL,
    resource_type VARCHAR(64) NULL,
    resource_id VARCHAR(64) NULL,
    response_code INT NULL,
    response_body JSON NULL,
    expires_at DATETIME(3) NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_idempotency_requests_tenant_operation_request (tenant_id, operation, request_id),
    KEY idx_idempotency_requests_lease (status, lease_expires_at),
    KEY idx_idempotency_requests_expiry (expires_at),
    KEY idx_idempotency_requests_store (tenant_id, store_id, created_at),
    CONSTRAINT fk_idempotency_requests_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_idempotency_requests_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT chk_idempotency_requests_status CHECK (status IN ('processing', 'completed', 'failed')),
    CONSTRAINT chk_idempotency_requests_result CHECK (
        (status = 'processing' AND lease_owner IS NOT NULL AND lease_expires_at IS NOT NULL AND response_code IS NULL)
        OR (status IN ('completed', 'failed') AND response_code IS NOT NULL)
    )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE IF EXISTS idempotency_requests;
DROP TABLE IF EXISTS order_events;
DROP TABLE IF EXISTS order_item_returns;
DROP TABLE IF EXISTS order_items;
DROP TABLE IF EXISTS orders;
DROP TABLE IF EXISTS dining_sessions;
DROP TABLE IF EXISTS dining_tables;
DROP TABLE IF EXISTS dining_areas;
DELETE FROM role_permissions WHERE permission_id IN (
    '01JDINE10GREAD000000000000',
    '01JDINE10GMANAGE0000000000',
    '01JDINE10GOPEN000000000000',
    '01JDINE10GCLOSE00000000000',
    '01JORDER0GREAD000000000000',
    '01JORDER0GCREATE0000000000',
    '01JORDER0GMODIFY0000000000',
    '01JORDER0GCONFIRM000000000',
    '01JORDER0GRETURN0000000000',
    '01JORDER0GCANCEL0000000000',
    '01JORDER0GCOMPLT0000000000'
);
DELETE FROM permissions WHERE id IN (
    '01JDINE10GREAD000000000000',
    '01JDINE10GMANAGE0000000000',
    '01JDINE10GOPEN000000000000',
    '01JDINE10GCLOSE00000000000',
    '01JORDER0GREAD000000000000',
    '01JORDER0GCREATE0000000000',
    '01JORDER0GMODIFY0000000000',
    '01JORDER0GCONFIRM000000000',
    '01JORDER0GRETURN0000000000',
    '01JORDER0GCANCEL0000000000',
    '01JORDER0GCOMPLT0000000000'
);
ALTER TABLE store_menu_publications DROP INDEX uk_store_menu_publications_tenant_store_id;
