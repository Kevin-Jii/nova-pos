-- +goose Up
-- 订单域所有人工操作明确保存租户用户或平台管理员身份，严禁平台身份冒充租户用户。
ALTER TABLE platform_audit_events
    MODIFY COLUMN request_id VARCHAR(128) NOT NULL DEFAULT '';

ALTER TABLE orders
    DROP FOREIGN KEY fk_orders_created_by,
    MODIFY COLUMN created_by CHAR(26) NULL,
    ADD COLUMN platform_created_by CHAR(26) NULL AFTER created_by,
    ADD KEY idx_orders_platform_created_by (platform_created_by),
    ADD CONSTRAINT fk_orders_tenant_created_by FOREIGN KEY (tenant_id, created_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_orders_platform_created_by FOREIGN KEY (platform_created_by) REFERENCES platform_admins (id),
    ADD CONSTRAINT chk_orders_create_actor CHECK (
        (created_by IS NOT NULL AND platform_created_by IS NULL)
        OR (created_by IS NULL AND platform_created_by IS NOT NULL)
    );

ALTER TABLE order_items
    DROP FOREIGN KEY fk_order_items_created_by,
    MODIFY COLUMN created_by CHAR(26) NULL,
    ADD COLUMN platform_created_by CHAR(26) NULL AFTER created_by,
    ADD KEY idx_order_items_platform_created_by (platform_created_by),
    ADD CONSTRAINT fk_order_items_tenant_created_by FOREIGN KEY (tenant_id, created_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_order_items_platform_created_by FOREIGN KEY (platform_created_by) REFERENCES platform_admins (id),
    ADD CONSTRAINT chk_order_items_create_actor CHECK (
        (created_by IS NOT NULL AND platform_created_by IS NULL)
        OR (created_by IS NULL AND platform_created_by IS NOT NULL)
    );

ALTER TABLE order_events
    DROP FOREIGN KEY fk_order_events_actor,
    ADD COLUMN platform_actor_id CHAR(26) NULL AFTER actor_user_id,
    ADD KEY idx_order_events_platform_actor (platform_actor_id),
    ADD CONSTRAINT fk_order_events_tenant_actor FOREIGN KEY (tenant_id, actor_user_id) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_order_events_platform_actor FOREIGN KEY (platform_actor_id) REFERENCES platform_admins (id),
    ADD CONSTRAINT chk_order_events_actor CHECK (
        (actor_user_id IS NOT NULL AND platform_actor_id IS NULL)
        OR (actor_user_id IS NULL AND platform_actor_id IS NOT NULL)
    );

ALTER TABLE order_item_returns
    DROP FOREIGN KEY fk_order_item_returns_returned_by,
    MODIFY COLUMN returned_by CHAR(26) NULL,
    ADD COLUMN platform_returned_by CHAR(26) NULL AFTER returned_by,
    ADD KEY idx_order_item_returns_platform_returned_by (platform_returned_by),
    ADD CONSTRAINT fk_order_item_returns_tenant_returned_by FOREIGN KEY (tenant_id, returned_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_order_item_returns_platform_returned_by FOREIGN KEY (platform_returned_by) REFERENCES platform_admins (id),
    ADD CONSTRAINT chk_order_item_returns_actor CHECK (
        (returned_by IS NOT NULL AND platform_returned_by IS NULL)
        OR (returned_by IS NULL AND platform_returned_by IS NOT NULL)
    );

-- +goose Down
-- 任一平台 actor 仍存在时恢复 NOT NULL 会安全失败，禁止回滚时丢失或伪造身份。
ALTER TABLE order_item_returns
    DROP CHECK chk_order_item_returns_actor,
    DROP FOREIGN KEY fk_order_item_returns_platform_returned_by,
    DROP FOREIGN KEY fk_order_item_returns_tenant_returned_by,
    DROP INDEX idx_order_item_returns_platform_returned_by,
    DROP COLUMN platform_returned_by,
    MODIFY COLUMN returned_by CHAR(26) NOT NULL,
    ADD CONSTRAINT fk_order_item_returns_returned_by FOREIGN KEY (tenant_id, returned_by) REFERENCES users (tenant_id, id);

ALTER TABLE order_events
    DROP CHECK chk_order_events_actor,
    DROP FOREIGN KEY fk_order_events_platform_actor,
    DROP FOREIGN KEY fk_order_events_tenant_actor,
    DROP INDEX idx_order_events_platform_actor,
    DROP COLUMN platform_actor_id,
    ADD CONSTRAINT fk_order_events_actor FOREIGN KEY (tenant_id, actor_user_id) REFERENCES users (tenant_id, id);

ALTER TABLE order_items
    DROP CHECK chk_order_items_create_actor,
    DROP FOREIGN KEY fk_order_items_platform_created_by,
    DROP FOREIGN KEY fk_order_items_tenant_created_by,
    DROP INDEX idx_order_items_platform_created_by,
    DROP COLUMN platform_created_by,
    MODIFY COLUMN created_by CHAR(26) NOT NULL,
    ADD CONSTRAINT fk_order_items_created_by FOREIGN KEY (tenant_id, created_by) REFERENCES users (tenant_id, id);

ALTER TABLE orders
    DROP CHECK chk_orders_create_actor,
    DROP FOREIGN KEY fk_orders_platform_created_by,
    DROP FOREIGN KEY fk_orders_tenant_created_by,
    DROP INDEX idx_orders_platform_created_by,
    DROP COLUMN platform_created_by,
    MODIFY COLUMN created_by CHAR(26) NOT NULL,
    ADD CONSTRAINT fk_orders_created_by FOREIGN KEY (tenant_id, created_by) REFERENCES users (tenant_id, id);

ALTER TABLE platform_audit_events
    MODIFY COLUMN request_id VARCHAR(64) NOT NULL DEFAULT '';
