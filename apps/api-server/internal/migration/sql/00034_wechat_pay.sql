-- +goose Up
-- 微信支付一期（直连商户 + JSAPI）：在现有现金支付骨架（00005）上扩展微信通道。
-- 1) 新增租户级支付配置表 tenant_pay_configs；
-- 2) payment_attempts 补通道字段（商户订单号、prepay_id、微信交易号、付款人 openid、本次金额、回调报文）；
-- 3) payment_intents / payment_transactions 的 channel 约束放开 wechat_jsapi；
-- 4) 小程序支付没有班次、收银员与建单员工：transactions.shift_id / cashier_user_id、intents.created_by 放开可空
--    （现金通道仍由服务层保证必填），attempt 状态机补 closed（关单终态）。

CREATE TABLE tenant_pay_configs (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    mode VARCHAR(16) NOT NULL DEFAULT 'direct' COMMENT 'direct, service_provider',
    wx_appid VARCHAR(32) NOT NULL DEFAULT '',
    wx_mchid VARCHAR(32) NOT NULL DEFAULT '',
    wx_sub_mchid VARCHAR(32) NOT NULL DEFAULT '' COMMENT '服务商模式特约商户号，一期预留',
    cert_serial_no VARCHAR(64) NOT NULL DEFAULT '' COMMENT '商户 API 证书序列号',
    api_v3_key_enc VARCHAR(512) NOT NULL DEFAULT '' COMMENT 'APIv3 密钥（加密存储）',
    private_key_path VARCHAR(255) NOT NULL DEFAULT '' COMMENT '商户私钥文件路径，私钥内容不入库',
    notify_base_url VARCHAR(255) NOT NULL DEFAULT '' COMMENT '支付回调基础域名（HTTPS）',
    status VARCHAR(16) NOT NULL DEFAULT 'enabled' COMMENT 'enabled, disabled',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_tenant_pay_configs_tenant (tenant_id),
    CONSTRAINT fk_tenant_pay_configs_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT chk_tenant_pay_configs_mode CHECK (mode IN ('direct', 'service_provider')),
    CONSTRAINT chk_tenant_pay_configs_status CHECK (status IN ('enabled', 'disabled'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE payment_attempts
    ADD COLUMN channel VARCHAR(16) NOT NULL DEFAULT 'cash' COMMENT 'cash, wechat_jsapi' AFTER payment_intent_id,
    ADD COLUMN out_trade_no VARCHAR(64) NULL COMMENT '商户订单号（通道侧），现金为空' AFTER channel,
    ADD COLUMN prepay_id VARCHAR(64) NOT NULL DEFAULT '' AFTER out_trade_no,
    ADD COLUMN external_transaction_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '微信交易号' AFTER prepay_id,
    ADD COLUMN payer_openid VARCHAR(64) NOT NULL DEFAULT '' AFTER external_transaction_id,
    ADD COLUMN amount_cents BIGINT NULL COMMENT '本次尝试金额（分），现金为空、取 intent 金额' AFTER payer_openid,
    ADD COLUMN notify_digest TEXT NULL COMMENT '最近一次支付回调解密报文（审计留存）' AFTER amount_cents,
    ADD UNIQUE KEY uk_payment_attempts_out_trade_no (tenant_id, out_trade_no),
    ADD CONSTRAINT chk_payment_attempts_channel CHECK (channel IN ('cash', 'wechat_jsapi'));

ALTER TABLE payment_attempts DROP CHECK chk_payment_attempts_status;
ALTER TABLE payment_attempts DROP CHECK chk_payment_attempts_finish;
ALTER TABLE payment_attempts
    ADD CONSTRAINT chk_payment_attempts_status CHECK (status IN ('processing', 'succeeded', 'failed', 'closed')),
    ADD CONSTRAINT chk_payment_attempts_finish CHECK ((status = 'processing' AND finished_at IS NULL) OR (status IN ('succeeded', 'failed', 'closed') AND finished_at IS NOT NULL));

ALTER TABLE payment_intents DROP CHECK chk_payment_intents_channel;
ALTER TABLE payment_intents
    MODIFY COLUMN channel VARCHAR(16) NOT NULL DEFAULT 'cash' COMMENT 'cash, wechat_jsapi',
    ADD CONSTRAINT chk_payment_intents_channel CHECK (channel IN ('cash', 'wechat_jsapi'));
ALTER TABLE payment_intents MODIFY COLUMN created_by CHAR(26) NULL;

ALTER TABLE payment_transactions DROP CHECK chk_payment_transactions_channel;
ALTER TABLE payment_transactions
    MODIFY COLUMN channel VARCHAR(16) NOT NULL DEFAULT 'cash' COMMENT 'cash, wechat_jsapi',
    ADD CONSTRAINT chk_payment_transactions_channel CHECK (channel IN ('cash', 'wechat_jsapi'));
ALTER TABLE payment_transactions MODIFY COLUMN shift_id CHAR(26) NULL;
ALTER TABLE payment_transactions MODIFY COLUMN cashier_user_id CHAR(26) NULL;

-- +goose Down
ALTER TABLE payment_transactions MODIFY COLUMN cashier_user_id CHAR(26) NOT NULL;
ALTER TABLE payment_transactions MODIFY COLUMN shift_id CHAR(26) NOT NULL;
ALTER TABLE payment_transactions DROP CHECK chk_payment_transactions_channel;
ALTER TABLE payment_transactions
    MODIFY COLUMN channel VARCHAR(16) NOT NULL DEFAULT 'cash' COMMENT 'phase 1 only: cash',
    ADD CONSTRAINT chk_payment_transactions_channel CHECK (channel = 'cash');

ALTER TABLE payment_intents MODIFY COLUMN created_by CHAR(26) NOT NULL;
ALTER TABLE payment_intents DROP CHECK chk_payment_intents_channel;
ALTER TABLE payment_intents
    MODIFY COLUMN channel VARCHAR(16) NOT NULL DEFAULT 'cash' COMMENT 'phase 1 only: cash',
    ADD CONSTRAINT chk_payment_intents_channel CHECK (channel = 'cash');

ALTER TABLE payment_attempts DROP CHECK chk_payment_attempts_finish;
ALTER TABLE payment_attempts DROP CHECK chk_payment_attempts_status;
ALTER TABLE payment_attempts
    ADD CONSTRAINT chk_payment_attempts_status CHECK (status IN ('processing', 'succeeded', 'failed')),
    ADD CONSTRAINT chk_payment_attempts_finish CHECK ((status = 'processing' AND finished_at IS NULL) OR (status IN ('succeeded', 'failed') AND finished_at IS NOT NULL));
ALTER TABLE payment_attempts DROP CHECK chk_payment_attempts_channel;
ALTER TABLE payment_attempts DROP KEY uk_payment_attempts_out_trade_no;
ALTER TABLE payment_attempts DROP COLUMN notify_digest;
ALTER TABLE payment_attempts DROP COLUMN amount_cents;
ALTER TABLE payment_attempts DROP COLUMN payer_openid;
ALTER TABLE payment_attempts DROP COLUMN external_transaction_id;
ALTER TABLE payment_attempts DROP COLUMN prepay_id;
ALTER TABLE payment_attempts DROP COLUMN out_trade_no;
ALTER TABLE payment_attempts DROP COLUMN channel;

DROP TABLE tenant_pay_configs;
