-- +goose Up
-- 每张桌台对应一张可撤销的桌码。已有桌台在升级时补发 token。
ALTER TABLE dining_tables
    ADD COLUMN qr_token CHAR(32) NULL AFTER status;

UPDATE dining_tables
SET qr_token = REPLACE(UUID(), '-', '')
WHERE qr_token IS NULL;

ALTER TABLE dining_tables
    MODIFY COLUMN qr_token CHAR(32) NOT NULL,
    ADD UNIQUE KEY uk_dining_tables_qr_token (qr_token);

-- +goose Down
ALTER TABLE dining_tables
    DROP INDEX uk_dining_tables_qr_token,
    DROP COLUMN qr_token;
