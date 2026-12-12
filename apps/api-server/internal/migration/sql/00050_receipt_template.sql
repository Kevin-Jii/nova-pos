-- +goose Up
-- 结账小票模板：门店级模板 JSON（编辑器元素数组），为空时用默认版式。
ALTER TABLE store_print_settings ADD COLUMN receipt_template TEXT NULL;

-- +goose Down
ALTER TABLE store_print_settings DROP COLUMN receipt_template;
