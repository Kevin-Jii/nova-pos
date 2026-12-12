-- +goose Up
-- 桌面端版本发布：平台超管上传更新包到文件服务（RustFS），版本号后端自动生成，
-- 说明支持 Markdown。最新一条即桌面端在线更新的目标版本。
CREATE TABLE IF NOT EXISTS app_releases (
    id VARCHAR(26) NOT NULL,
    version VARCHAR(32) NOT NULL,
    object_name VARCHAR(512) NOT NULL,
    download_url VARCHAR(1024) NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    file_size BIGINT NOT NULL DEFAULT 0,
    release_notes TEXT NULL,
    created_by VARCHAR(64) NOT NULL DEFAULT '',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_app_releases_version (version),
    KEY idx_app_releases_created (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 平台端菜单「版本发布」（audience=platform，route=app-releases）。
INSERT INTO menus (id, parent_id, code, name, route, icon, permission_code, menu_type, sort_order, visible, audience)
VALUES ('01JMENU0000000000000000140', NULL, 'menu.app_releases', '版本发布', 'app-releases', 'package', NULL, 'page', 90, 1, 'platform')
ON DUPLICATE KEY UPDATE
    parent_id = VALUES(parent_id),
    code = VALUES(code),
    name = VALUES(name),
    route = VALUES(route),
    icon = VALUES(icon),
    permission_code = VALUES(permission_code),
    menu_type = VALUES(menu_type),
    sort_order = VALUES(sort_order),
    visible = VALUES(visible),
    audience = VALUES(audience);

-- +goose Down
DELETE FROM menus WHERE id = '01JMENU0000000000000000140';
DROP TABLE IF EXISTS app_releases;
