-- +goose Up
-- 开台与关台操作分别保存租户用户或平台管理员，两个身份分支严格互斥。
ALTER TABLE dining_sessions
    DROP FOREIGN KEY fk_dining_sessions_opened_by,
    DROP FOREIGN KEY fk_dining_sessions_closed_by,
    MODIFY COLUMN opened_by CHAR(26) NULL,
    ADD COLUMN platform_opened_by CHAR(26) NULL AFTER opened_by,
    ADD COLUMN platform_closed_by CHAR(26) NULL AFTER closed_by,
    ADD KEY idx_dining_sessions_platform_opened_by (platform_opened_by),
    ADD KEY idx_dining_sessions_platform_closed_by (platform_closed_by),
    ADD CONSTRAINT fk_dining_sessions_tenant_opened_by FOREIGN KEY (tenant_id, opened_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_dining_sessions_tenant_closed_by FOREIGN KEY (tenant_id, closed_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_dining_sessions_platform_opened_by FOREIGN KEY (platform_opened_by) REFERENCES platform_admins (id),
    ADD CONSTRAINT fk_dining_sessions_platform_closed_by FOREIGN KEY (platform_closed_by) REFERENCES platform_admins (id),
    ADD CONSTRAINT chk_dining_sessions_open_actor CHECK (
        (opened_by IS NOT NULL AND platform_opened_by IS NULL)
        OR (opened_by IS NULL AND platform_opened_by IS NOT NULL)
    ),
    DROP CHECK chk_dining_sessions_close_fields,
    ADD CONSTRAINT chk_dining_sessions_close_fields CHECK (
        (status = 'open' AND closed_at IS NULL AND closed_by IS NULL AND platform_closed_by IS NULL)
        OR (status IN ('closed', 'canceled') AND closed_at IS NOT NULL AND (
            (closed_by IS NOT NULL AND platform_closed_by IS NULL)
            OR (closed_by IS NULL AND platform_closed_by IS NOT NULL)
        ))
    );

-- +goose Down
-- 存在平台 actor 的记录时恢复 NOT NULL 会安全失败，禁止回滚时伪造租户用户。
ALTER TABLE dining_sessions
    DROP CHECK chk_dining_sessions_close_fields,
    DROP CHECK chk_dining_sessions_open_actor,
    DROP FOREIGN KEY fk_dining_sessions_platform_closed_by,
    DROP FOREIGN KEY fk_dining_sessions_platform_opened_by,
    DROP FOREIGN KEY fk_dining_sessions_tenant_closed_by,
    DROP FOREIGN KEY fk_dining_sessions_tenant_opened_by,
    DROP INDEX idx_dining_sessions_platform_closed_by,
    DROP INDEX idx_dining_sessions_platform_opened_by,
    DROP COLUMN platform_closed_by,
    DROP COLUMN platform_opened_by,
    MODIFY COLUMN opened_by CHAR(26) NOT NULL,
    ADD CONSTRAINT fk_dining_sessions_opened_by FOREIGN KEY (tenant_id, opened_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_dining_sessions_closed_by FOREIGN KEY (tenant_id, closed_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT chk_dining_sessions_close_fields CHECK (
        (status = 'open' AND closed_at IS NULL AND closed_by IS NULL)
        OR (status IN ('closed', 'canceled') AND closed_at IS NOT NULL AND closed_by IS NOT NULL)
    );
