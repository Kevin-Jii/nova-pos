-- +goose Up
-- 微信渠道支付没有租户员工/平台管理员身份：放开三处 actor 一致性约束，
-- 允许渠道行两类 actor 均为空（渠道本身即行为主体）。现金通道的约束保持不变：
-- payment_intents / payment_transactions 按 channel 区分，渠道行必须两类 actor 均空、
-- 非渠道行仍必须恰有一类 actor；audit_events 仅支付渠道的两类系统动作允许无 actor。
ALTER TABLE payment_intents DROP CHECK chk_payment_intents_create_actor;
ALTER TABLE payment_intents ADD CONSTRAINT chk_payment_intents_create_actor CHECK (
    (channel = 'wechat_jsapi' AND created_by IS NULL AND platform_created_by IS NULL)
    OR (created_by IS NOT NULL AND platform_created_by IS NULL)
    OR (created_by IS NULL AND platform_created_by IS NOT NULL)
);

ALTER TABLE payment_transactions DROP CHECK chk_payment_transactions_cashier_actor;
ALTER TABLE payment_transactions ADD CONSTRAINT chk_payment_transactions_cashier_actor CHECK (
    (channel = 'wechat_jsapi' AND cashier_user_id IS NULL AND platform_cashier_id IS NULL)
    OR (cashier_user_id IS NOT NULL AND platform_cashier_id IS NULL)
    OR (cashier_user_id IS NULL AND platform_cashier_id IS NOT NULL)
);

ALTER TABLE audit_events DROP CHECK chk_audit_events_actor;
ALTER TABLE audit_events ADD CONSTRAINT chk_audit_events_actor CHECK (
    (actor_user_id IS NOT NULL AND platform_actor_id IS NULL)
    OR (actor_user_id IS NULL AND platform_actor_id IS NOT NULL)
    OR (actor_user_id IS NULL AND platform_actor_id IS NULL AND action IN ('payment.wechat.succeeded', 'payment.wechat.anomaly'))
);

-- +goose Down
ALTER TABLE audit_events DROP CHECK chk_audit_events_actor;
ALTER TABLE audit_events ADD CONSTRAINT chk_audit_events_actor CHECK (
    (actor_user_id IS NOT NULL AND platform_actor_id IS NULL)
    OR (actor_user_id IS NULL AND platform_actor_id IS NOT NULL)
);

ALTER TABLE payment_transactions DROP CHECK chk_payment_transactions_cashier_actor;
ALTER TABLE payment_transactions ADD CONSTRAINT chk_payment_transactions_cashier_actor CHECK (
    (cashier_user_id IS NOT NULL AND platform_cashier_id IS NULL)
    OR (cashier_user_id IS NULL AND platform_cashier_id IS NOT NULL)
);

ALTER TABLE payment_intents DROP CHECK chk_payment_intents_create_actor;
ALTER TABLE payment_intents ADD CONSTRAINT chk_payment_intents_create_actor CHECK (
    (created_by IS NOT NULL AND platform_created_by IS NULL)
    OR (created_by IS NULL AND platform_created_by IS NOT NULL)
);
