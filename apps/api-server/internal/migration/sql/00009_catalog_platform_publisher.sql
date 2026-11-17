-- +goose Up
-- 菜单发布者必须是租户用户或平台管理员之一，不能同时存在，也不能都为空。
-- 保留租户用户复合外键，同时为平台发布者建立独立外键，禁止平台身份伪装租户用户。
ALTER TABLE store_menu_publications
    DROP FOREIGN KEY fk_store_menu_publications_publisher,
    MODIFY COLUMN published_by CHAR(26) NULL,
    ADD COLUMN platform_published_by CHAR(26) NULL AFTER published_by,
    ADD KEY idx_store_menu_publications_platform_publisher (platform_published_by),
    ADD CONSTRAINT fk_store_menu_publications_tenant_publisher FOREIGN KEY (tenant_id, published_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_store_menu_publications_platform_publisher FOREIGN KEY (platform_published_by) REFERENCES platform_admins (id),
    ADD CONSTRAINT chk_store_menu_publications_publisher CHECK (
        (published_by IS NOT NULL AND platform_published_by IS NULL)
        OR (published_by IS NULL AND platform_published_by IS NOT NULL)
    );

-- +goose Down
-- 若存在平台发布记录，恢复 NOT NULL 会安全失败，避免回滚时静默丢失发布者身份。
ALTER TABLE store_menu_publications
    DROP CHECK chk_store_menu_publications_publisher,
    DROP FOREIGN KEY fk_store_menu_publications_platform_publisher,
    DROP FOREIGN KEY fk_store_menu_publications_tenant_publisher,
    DROP INDEX idx_store_menu_publications_platform_publisher,
    DROP COLUMN platform_published_by,
    MODIFY COLUMN published_by CHAR(26) NOT NULL,
    ADD CONSTRAINT fk_store_menu_publications_publisher FOREIGN KEY (tenant_id, published_by) REFERENCES users (tenant_id, id);
