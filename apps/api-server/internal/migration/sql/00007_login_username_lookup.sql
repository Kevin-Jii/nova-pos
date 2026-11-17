-- +goose Up
-- 登录不再接收客户端租户代码，需要按用户名查找服务端候选账号。
-- 原 uk_users_tenant_username 以 tenant_id 为首列，不能有效支持此查询。
CREATE INDEX idx_users_username_status ON users (username, status);

-- +goose Down
DROP INDEX idx_users_username_status ON users;
