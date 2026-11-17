-- Nova POS 平台超级管理员导入脚本（MySQL 8.0.16+）
--
-- 前置条件：已由用户按发布流程执行 00008_platform_admin_identity.sql。
-- 本脚本只供管理员审核后手工执行；项目和助手都不会连接数据库或自动运行它。
-- 请使用“遇到首个错误即停止”的客户端执行，禁止使用 --force；失败后先 ROLLBACK，
-- 修正变量，再从文件开头完整执行。不要提交填入真实哈希的副本。
--
-- 生成密码哈希（zsh，密码不会进入命令历史）：
--   cd apps/api-server
--   read -s "NOVA_PASSWORD?请输入新密码: "; echo
--   printf '%s\n' "$NOVA_PASSWORD" | go run ./cmd/hash-password
--   unset NOVA_PASSWORD
--
-- 只修改下面 4 个 SET 语句右侧。管理员 ID 必须是新生成的 26 位大写 ULID。

SET @platform_admin_id = '01H00000000000000000000000';
SET @username = 'CHANGE_ME_PLATFORM_ADMIN';
SET @display_name = '平台超级管理员';
SET @password_hash = '$2a$12$CHANGE_ME_WITH_A_REAL_BCRYPT_HASH_00000000000000000000000';

DROP TEMPORARY TABLE IF EXISTS nova_platform_admin_assertion;
CREATE TEMPORARY TABLE nova_platform_admin_assertion (
    label VARCHAR(128) NOT NULL PRIMARY KEY,
    ok TINYINT NOT NULL,
    CONSTRAINT chk_nova_platform_admin_assertion CHECK (ok = 1)
) ENGINE=InnoDB;

START TRANSACTION;

SELECT check_item, passed
FROM (
    SELECT '平台管理员 ID 是 26 位大写 ULID' check_item,
           REGEXP_LIKE(@platform_admin_id, '^[0-9A-HJKMNP-TV-Z]{26}$', 'c')
           AND BINARY @platform_admin_id <> BINARY '01H00000000000000000000000' passed
    UNION ALL
    SELECT '用户名格式有效且已替换占位值',
           CHAR_LENGTH(@username) BETWEEN 1 AND 64
           AND @username REGEXP '^[A-Za-z0-9._-]+$'
           AND BINARY @username <> BINARY 'CHANGE_ME_PLATFORM_ADMIN'
    UNION ALL
    SELECT '显示名称格式有效', CHAR_LENGTH(TRIM(@display_name)) BETWEEN 1 AND 128
    UNION ALL
    SELECT '密码哈希为真实 bcrypt cost 12',
           OCTET_LENGTH(@password_hash) = 60
           AND @password_hash REGEXP '^\\$2[aby]\\$12\\$[./A-Za-z0-9]{53}$'
) checks;

INSERT INTO nova_platform_admin_assertion VALUES
    ('平台管理员 ID 是有效且非占位的 ULID',
        REGEXP_LIKE(@platform_admin_id, '^[0-9A-HJKMNP-TV-Z]{26}$', 'c')
        AND BINARY @platform_admin_id <> BINARY '01H00000000000000000000000'),
    ('用户名格式有效且已替换占位值',
        CHAR_LENGTH(@username) BETWEEN 1 AND 64
        AND @username REGEXP '^[A-Za-z0-9._-]+$'
        AND BINARY @username <> BINARY 'CHANGE_ME_PLATFORM_ADMIN'),
    ('显示名称有效', CHAR_LENGTH(TRIM(@display_name)) BETWEEN 1 AND 128),
    ('密码哈希为 bcrypt cost 12',
        OCTET_LENGTH(@password_hash) = 60
        AND @password_hash REGEXP '^\\$2[aby]\\$12\\$[./A-Za-z0-9]{53}$');

-- 默认只创建，绝不接管或覆盖已有平台账号。
SELECT check_item, passed
FROM (
    SELECT '平台管理员 ID 未被使用' check_item,
           (SELECT COUNT(*) FROM platform_admins WHERE BINARY id = BINARY @platform_admin_id) = 0 passed
    UNION ALL
    SELECT '平台用户名未被使用',
           (SELECT COUNT(*) FROM platform_admins WHERE BINARY username = BINARY @username) = 0
) checks;

INSERT INTO nova_platform_admin_assertion VALUES
    ('平台管理员 ID 未被使用',
        (SELECT COUNT(*) FROM platform_admins WHERE BINARY id = BINARY @platform_admin_id) = 0),
    ('平台用户名未被使用',
        (SELECT COUNT(*) FROM platform_admins WHERE BINARY username = BINARY @username) = 0);

INSERT INTO platform_admins (
    id, username, display_name, password_hash, status, token_version
) VALUES (
    @platform_admin_id, @username, TRIM(@display_name), @password_hash, 1, 1
);

INSERT INTO nova_platform_admin_assertion VALUES
    ('平台管理员创建成功', (
        SELECT COUNT(*)
        FROM platform_admins
        WHERE BINARY id = BINARY @platform_admin_id
          AND BINARY username = BINARY @username
          AND status = 1
          AND token_version = 1
    ) = 1);

COMMIT;

SELECT
    @platform_admin_id AS platform_admin_id,
    @username AS username,
    '平台超级管理员已创建；账号不绑定租户、租户角色或门店。密码哈希不会显示。' AS result;

DROP TEMPORARY TABLE nova_platform_admin_assertion;
