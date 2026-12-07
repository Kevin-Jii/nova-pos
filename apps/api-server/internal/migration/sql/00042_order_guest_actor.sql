-- +goose Up
-- 顾客扫码下单没有租户员工/平台管理员身份：放开订单创建链路三处 actor 约束，
-- 与 00036（微信渠道）、00041（顾客就餐会话）同一处理——各新增一条「两类 actor
-- 均为空」分支，表示顾客自助下单（订单来源另以 source = 'qr_order' 标记）。
-- 员工/平台两个分支的互斥规则保持不变。order_item_returns 不在下单链路上，
-- 其 returned_by 互斥约束保持不变。
ALTER TABLE orders DROP CHECK chk_orders_create_actor;
ALTER TABLE orders ADD CONSTRAINT chk_orders_create_actor CHECK (
    (created_by IS NOT NULL AND platform_created_by IS NULL)
    OR (created_by IS NULL AND platform_created_by IS NOT NULL)
    OR (created_by IS NULL AND platform_created_by IS NULL)
);

ALTER TABLE order_items DROP CHECK chk_order_items_create_actor;
ALTER TABLE order_items ADD CONSTRAINT chk_order_items_create_actor CHECK (
    (created_by IS NOT NULL AND platform_created_by IS NULL)
    OR (created_by IS NULL AND platform_created_by IS NOT NULL)
    OR (created_by IS NULL AND platform_created_by IS NULL)
);

ALTER TABLE order_events DROP CHECK chk_order_events_actor;
ALTER TABLE order_events ADD CONSTRAINT chk_order_events_actor CHECK (
    (actor_user_id IS NOT NULL AND platform_actor_id IS NULL)
    OR (actor_user_id IS NULL AND platform_actor_id IS NOT NULL)
    OR (actor_user_id IS NULL AND platform_actor_id IS NULL)
);

-- +goose Down
-- 已存在无 actor 的顾客订单时，恢复互斥约束会被存量数据拦下而失败，
-- 回滚前需先处理这类订单（与 00011 的回滚约束同一原则，不伪造 actor）。
ALTER TABLE order_events DROP CHECK chk_order_events_actor;
ALTER TABLE order_events ADD CONSTRAINT chk_order_events_actor CHECK (
    (actor_user_id IS NOT NULL AND platform_actor_id IS NULL)
    OR (actor_user_id IS NULL AND platform_actor_id IS NOT NULL)
);

ALTER TABLE order_items DROP CHECK chk_order_items_create_actor;
ALTER TABLE order_items ADD CONSTRAINT chk_order_items_create_actor CHECK (
    (created_by IS NOT NULL AND platform_created_by IS NULL)
    OR (created_by IS NULL AND platform_created_by IS NOT NULL)
);

ALTER TABLE orders DROP CHECK chk_orders_create_actor;
ALTER TABLE orders ADD CONSTRAINT chk_orders_create_actor CHECK (
    (created_by IS NOT NULL AND platform_created_by IS NULL)
    OR (created_by IS NULL AND platform_created_by IS NOT NULL)
);
