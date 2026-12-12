-- +goose Up
-- 按打印机的小票模板：一台打印机可有多套模板，is_default 的一套用于实际打印。
CREATE TABLE IF NOT EXISTS printer_templates (
    id VARCHAR(26) NOT NULL,
    tenant_id VARCHAR(26) NOT NULL,
    store_id VARCHAR(26) NOT NULL,
    printer_id VARCHAR(26) NOT NULL,
    name VARCHAR(128) NOT NULL,
    content TEXT NULL,
    is_default TINYINT NOT NULL DEFAULT 0,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_printer_templates_printer (tenant_id, store_id, printer_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- +goose Down
DROP TABLE IF EXISTS printer_templates;
