-- +goose Up
-- 租户支付配置新增微信支付公钥验签字段：新商户在商户平台只能申请微信支付公钥、
-- 没有可下载的平台证书，客户端需改用公钥模式验签（公钥ID + 服务器本地公钥文件路径）。
ALTER TABLE tenant_pay_configs
    ADD COLUMN wx_pay_public_key_id varchar(64) NOT NULL DEFAULT '' COMMENT '微信支付公钥ID（PUB_KEY_ID_ 开头）',
    ADD COLUMN wx_pay_public_key_path varchar(255) NOT NULL DEFAULT '' COMMENT '微信支付公钥文件路径（服务器本地文件，内容不入库）';

-- +goose Down
ALTER TABLE tenant_pay_configs
    DROP COLUMN wx_pay_public_key_path,
    DROP COLUMN wx_pay_public_key_id;
