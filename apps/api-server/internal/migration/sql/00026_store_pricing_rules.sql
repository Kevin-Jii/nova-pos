-- +goose Up
ALTER TABLE stores
    ADD COLUMN service_charge_rate_basis_points INT NOT NULL DEFAULT 0 COMMENT '服务费费率：万分比，0 表示不收' AFTER business_hours_end,
    ADD COLUMN packaging_fee_amount BIGINT NOT NULL DEFAULT 0 COMMENT '打包费固定金额（分），0 表示不收' AFTER service_charge_rate_basis_points,
    ADD COLUMN rounding_mode VARCHAR(16) NOT NULL DEFAULT 'none' COMMENT '抹零规则：none, round_down_to_yuan' AFTER packaging_fee_amount,
    ADD COLUMN refund_approval_required TINYINT(1) NOT NULL DEFAULT 1 COMMENT '现金退款是否需要审批：1 需要，0 不需要' AFTER rounding_mode,
    ADD CONSTRAINT chk_stores_rounding_mode CHECK (rounding_mode IN ('none', 'round_down_to_yuan')),
    ADD CONSTRAINT chk_stores_service_charge_rate CHECK (service_charge_rate_basis_points >= 0 AND service_charge_rate_basis_points <= 10000),
    ADD CONSTRAINT chk_stores_packaging_fee CHECK (packaging_fee_amount >= 0);

ALTER TABLE orders
    ADD COLUMN packaging_fee_amount BIGINT NOT NULL DEFAULT 0 COMMENT '打包费（分），按下单时的门店规则写入' AFTER service_charge_amount,
    DROP CHECK chk_orders_amounts,
    ADD CONSTRAINT chk_orders_amounts CHECK (
        subtotal_amount >= 0 AND discount_amount >= 0 AND service_charge_amount >= 0
        AND packaging_fee_amount >= 0
        AND tax_amount >= 0 AND total_amount >= 0
        AND total_amount = subtotal_amount - discount_amount + service_charge_amount + packaging_fee_amount + tax_amount + rounding_amount
    );

-- +goose Down
ALTER TABLE orders
    DROP CHECK chk_orders_amounts,
    DROP COLUMN packaging_fee_amount,
    ADD CONSTRAINT chk_orders_amounts CHECK (
        subtotal_amount >= 0 AND discount_amount >= 0 AND service_charge_amount >= 0
        AND tax_amount >= 0 AND total_amount >= 0
        AND total_amount = subtotal_amount - discount_amount + service_charge_amount + tax_amount + rounding_amount
    );

ALTER TABLE stores
    DROP CHECK chk_stores_packaging_fee,
    DROP CHECK chk_stores_service_charge_rate,
    DROP CHECK chk_stores_rounding_mode,
    DROP COLUMN refund_approval_required,
    DROP COLUMN rounding_mode,
    DROP COLUMN packaging_fee_amount,
    DROP COLUMN service_charge_rate_basis_points;
