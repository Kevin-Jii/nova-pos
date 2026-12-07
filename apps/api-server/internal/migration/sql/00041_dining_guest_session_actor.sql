-- +goose Up
-- 顾客扫码自助点餐没有租户员工/平台管理员身份：放开就餐会话的开台与关台
-- actor 约束，与 00036 微信渠道 actor 的处理一致——各新增一条「两类 actor
-- 均为空」分支，分别表示顾客自助开台与系统自动清台（微信支付结清后自动关台，
-- closed_by 留空即系统清台）。员工/平台两个分支的互斥规则保持不变；顾客会话
-- 以 opened_by 与 platform_opened_by 均为空识别，开台时 note 记「顾客扫码自助开台」。
ALTER TABLE dining_sessions DROP CHECK chk_dining_sessions_open_actor;
ALTER TABLE dining_sessions ADD CONSTRAINT chk_dining_sessions_open_actor CHECK (
    (opened_by IS NOT NULL AND platform_opened_by IS NULL)
    OR (opened_by IS NULL AND platform_opened_by IS NOT NULL)
    OR (opened_by IS NULL AND platform_opened_by IS NULL)
);

ALTER TABLE dining_sessions DROP CHECK chk_dining_sessions_close_fields;
ALTER TABLE dining_sessions ADD CONSTRAINT chk_dining_sessions_close_fields CHECK (
    (status = 'open' AND closed_at IS NULL AND closed_by IS NULL AND platform_closed_by IS NULL)
    OR (status IN ('closed', 'canceled') AND closed_at IS NOT NULL AND (
        (closed_by IS NOT NULL AND platform_closed_by IS NULL)
        OR (closed_by IS NULL AND platform_closed_by IS NOT NULL)
        OR (closed_by IS NULL AND platform_closed_by IS NULL)
    ))
);

-- +goose Down
-- 已存在无 actor 的顾客会话时，恢复互斥约束会被存量数据拦下而失败，
-- 回滚前需先处理这类会话（与 00010 的回滚约束同一原则，不伪造 actor）。
ALTER TABLE dining_sessions DROP CHECK chk_dining_sessions_close_fields;
ALTER TABLE dining_sessions ADD CONSTRAINT chk_dining_sessions_close_fields CHECK (
    (status = 'open' AND closed_at IS NULL AND closed_by IS NULL AND platform_closed_by IS NULL)
    OR (status IN ('closed', 'canceled') AND closed_at IS NOT NULL AND (
        (closed_by IS NOT NULL AND platform_closed_by IS NULL)
        OR (closed_by IS NULL AND platform_closed_by IS NOT NULL)
    ))
);

ALTER TABLE dining_sessions DROP CHECK chk_dining_sessions_open_actor;
ALTER TABLE dining_sessions ADD CONSTRAINT chk_dining_sessions_open_actor CHECK (
    (opened_by IS NOT NULL AND platform_opened_by IS NULL)
    OR (opened_by IS NULL AND platform_opened_by IS NOT NULL)
);
