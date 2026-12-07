-- +goose Up
-- 验收点 7：桌码独立启停、扫码统计。qr_status 与桌台 status 分开，
-- 停用桌码只让扫码解析失效，不影响桌台本身的开台/营业状态。
ALTER TABLE dining_tables
    ADD COLUMN qr_status TINYINT NOT NULL DEFAULT 1 COMMENT '桌码状态：1 启用，2 停用' AFTER qr_token,
    ADD COLUMN qr_scan_count BIGINT NOT NULL DEFAULT 0 COMMENT '累计扫码解析次数' AFTER qr_status,
    ADD COLUMN qr_last_scanned_at DATETIME(3) NULL COMMENT '最近一次扫码解析时间' AFTER qr_scan_count,
    ADD CONSTRAINT chk_dining_tables_qr_status CHECK (qr_status IN (1, 2)),
    ADD CONSTRAINT chk_dining_tables_qr_scan_count CHECK (qr_scan_count >= 0);

-- +goose Down
ALTER TABLE dining_tables
    DROP CONSTRAINT chk_dining_tables_qr_scan_count,
    DROP CONSTRAINT chk_dining_tables_qr_status,
    DROP COLUMN qr_last_scanned_at,
    DROP COLUMN qr_scan_count,
    DROP COLUMN qr_status;
