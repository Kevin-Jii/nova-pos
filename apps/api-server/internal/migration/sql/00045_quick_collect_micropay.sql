-- +goose Up
-- 快速收银（金额单 + 微信付款码收款）：
-- 1) orders.menu_publication_id 放开为可空：快速收银金额单没有菜品明细、
--    不引用菜单快照，外键在 NULL 时不校验；普通订单仍照常必填（应用层保证）。
-- 2) tenant_pay_configs 增加 wx_api_v2_key_enc：付款码支付走微信支付 v2 接口，
--    其签名密钥（APIv2 密钥）与 APIv3 密钥是两套，独立加密存储、只写不读。

ALTER TABLE orders MODIFY menu_publication_id CHAR(26) NULL COMMENT 'immutable menu snapshot used to price the order';
ALTER TABLE tenant_pay_configs ADD COLUMN wx_api_v2_key_enc VARCHAR(512) NOT NULL DEFAULT '' COMMENT 'APIv2 密钥（加密存储，付款码支付签名用）' AFTER api_v3_key_enc;

-- +goose Down
ALTER TABLE tenant_pay_configs DROP COLUMN wx_api_v2_key_enc;
ALTER TABLE orders MODIFY menu_publication_id CHAR(26) NOT NULL COMMENT 'immutable menu snapshot used to price the order';
