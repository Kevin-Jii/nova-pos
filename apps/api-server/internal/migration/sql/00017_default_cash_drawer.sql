-- +goose Up
-- +goose StatementBegin
INSERT INTO cash_drawers (id, tenant_id, store_id, code, name, device_id, is_default, status)
SELECT CONCAT('DRW', UPPER(SUBSTRING(REPLACE(UUID(), '-', ''), 1, 23))), s.tenant_id, s.id, 'D01', '默认钱箱', '', 1, 1
FROM stores s
WHERE NOT EXISTS (
    SELECT 1 FROM cash_drawers d WHERE d.tenant_id = s.tenant_id AND d.store_id = s.id
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM cash_drawers
WHERE code = 'D01'
  AND name = '默认钱箱'
  AND is_default = 1
  AND id LIKE 'DRW%'
  AND NOT EXISTS (
    SELECT 1 FROM shifts sh
    WHERE sh.tenant_id = cash_drawers.tenant_id
      AND sh.store_id = cash_drawers.store_id
      AND sh.drawer_id = cash_drawers.id
  );
-- +goose StatementEnd
