-- +goose Up
CREATE TABLE platform_admins (
    id CHAR(26) NOT NULL,
    username VARCHAR(64) NOT NULL,
    display_name VARCHAR(128) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    status TINYINT UNSIGNED NOT NULL DEFAULT 1,
    token_version INT UNSIGNED NOT NULL DEFAULT 1,
    last_login_at DATETIME(3) NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_platform_admins_username (username),
    CONSTRAINT chk_platform_admins_status CHECK (status IN (1, 2)),
    CONSTRAINT chk_platform_admins_token_version CHECK (token_version >= 1)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE platform_auth_sessions (
    id CHAR(26) NOT NULL,
    platform_admin_id CHAR(26) NOT NULL,
    refresh_token_hash CHAR(64) NOT NULL,
    token_version INT UNSIGNED NOT NULL,
    device_id VARCHAR(128) NOT NULL DEFAULT '',
    user_agent VARCHAR(255) NOT NULL DEFAULT '',
    ip_address VARCHAR(64) NOT NULL DEFAULT '',
    expires_at DATETIME(3) NOT NULL,
    last_used_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    revoked_at DATETIME(3) NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_platform_auth_sessions_refresh_hash (refresh_token_hash),
    KEY idx_platform_auth_sessions_admin_active (platform_admin_id, revoked_at, expires_at),
    CONSTRAINT fk_platform_auth_sessions_admin FOREIGN KEY (platform_admin_id) REFERENCES platform_admins (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 平台操作单独审计，不伪装成任一租户用户。target_tenant_id 仅描述受影响租户；
-- 平台身份始终由 platform_admin_id 指向独立账号。
CREATE TABLE platform_audit_events (
    id CHAR(26) NOT NULL,
    platform_admin_id CHAR(26) NOT NULL,
    target_tenant_id CHAR(26) NULL,
    action VARCHAR(128) NOT NULL,
    resource_type VARCHAR(64) NOT NULL,
    resource_id VARCHAR(64) NOT NULL DEFAULT '',
    request_id VARCHAR(64) NOT NULL DEFAULT '',
    details JSON NOT NULL,
    ip_address VARCHAR(64) NOT NULL DEFAULT '',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_platform_audit_admin_time (platform_admin_id, created_at),
    KEY idx_platform_audit_tenant_time (target_tenant_id, created_at),
    CONSTRAINT fk_platform_audit_admin FOREIGN KEY (platform_admin_id) REFERENCES platform_admins (id),
    CONSTRAINT fk_platform_audit_target_tenant FOREIGN KEY (target_tenant_id) REFERENCES tenants (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE IF EXISTS platform_audit_events;
DROP TABLE IF EXISTS platform_auth_sessions;
DROP TABLE IF EXISTS platform_admins;
