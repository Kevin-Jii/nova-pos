-- +goose Up
-- 全接口防重复提交：幂等键记录表。写请求带 Idempotency-Key 时，
-- 中间件先占位（processing），完成后存响应（done）；同键重试直接重放原响应，
-- 处理中重复请求返回 409。scope_hash 绑定方法+路径+键（不绑令牌，令牌轮换后重试仍命中）。
CREATE TABLE IF NOT EXISTS api_idempotency_keys (
    scope_hash      CHAR(64)     NOT NULL COMMENT 'sha256(方法|路径|幂等键)',
    request_hash    CHAR(64)     NOT NULL COMMENT 'sha256(请求体)',
    status          TINYINT      NOT NULL DEFAULT 0 COMMENT '0处理中 1已完成',
    response_status INT          NOT NULL DEFAULT 0,
    response_body   MEDIUMTEXT   NULL,
    created_at      DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    expires_at      DATETIME(3)  NOT NULL,
    PRIMARY KEY (scope_hash),
    KEY idx_api_idempotency_expires (expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='接口幂等键（防重复提交）';

-- +goose Down
DROP TABLE IF EXISTS api_idempotency_keys;
