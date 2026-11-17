-- +goose Up
-- 开台时记录堂食或打包。打包订单可以绑定该就餐会话；快餐订单仍然不能绑定桌台。
ALTER TABLE dining_sessions
    ADD COLUMN service_mode VARCHAR(16) NOT NULL DEFAULT 'dine_in' AFTER guest_count,
    ADD CONSTRAINT chk_dining_sessions_service_mode CHECK (service_mode IN ('dine_in', 'takeaway'));

ALTER TABLE orders DROP CHECK chk_orders_session_type;
ALTER TABLE orders ADD CONSTRAINT chk_orders_session_type CHECK (
    (order_type = 'dine_in' AND fulfillment_type = 'dine_in' AND dining_session_id IS NOT NULL)
    OR (order_type = 'takeaway' AND fulfillment_type = 'takeaway')
    OR (order_type = 'quick_sale' AND fulfillment_type = 'takeaway' AND dining_session_id IS NULL)
);

INSERT INTO role_permissions (tenant_id, role_id, permission_id)
SELECT r.tenant_id, r.id, p.id
FROM roles r
JOIN permissions p ON p.code = 'dining.manage'
WHERE r.code = 'store_admin' AND r.built_in = 1 AND r.status = 1
ON DUPLICATE KEY UPDATE permission_id = VALUES(permission_id);

-- +goose Down
-- 若已有绑定桌台的打包订单，恢复旧约束会失败，避免把这些订单改成无桌台。
DELETE rp FROM role_permissions rp
JOIN roles r ON r.tenant_id = rp.tenant_id AND r.id = rp.role_id
JOIN permissions p ON p.id = rp.permission_id
WHERE r.code = 'store_admin' AND r.built_in = 1 AND p.code = 'dining.manage';

ALTER TABLE orders DROP CHECK chk_orders_session_type;
ALTER TABLE orders ADD CONSTRAINT chk_orders_session_type CHECK (
    (order_type = 'dine_in' AND fulfillment_type = 'dine_in' AND dining_session_id IS NOT NULL)
    OR (order_type IN ('takeaway', 'quick_sale') AND fulfillment_type = 'takeaway' AND dining_session_id IS NULL)
);

ALTER TABLE dining_sessions
    DROP CHECK chk_dining_sessions_service_mode,
    DROP COLUMN service_mode;
