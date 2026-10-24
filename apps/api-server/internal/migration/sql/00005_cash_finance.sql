-- +goose Up
INSERT INTO permissions (id, code, name, module, description) VALUES
    ('01JFIN00000000000000000001', 'shift.read', '查看班次', 'shift', '查看门店班次与钱箱流水'),
    ('01JFIN00000000000000000002', 'shift.open', '开班', 'shift', '打开收银班次并登记备用金'),
    ('01JFIN00000000000000000003', 'shift.close', '交接关班', 'shift', '盘点并关闭收银班次'),
    ('01JFIN00000000000000000004', 'cash.manage', '管理现金流水', 'shift', '登记现金收入、支出与缴款'),
    ('01JFIN00000000000000000005', 'payment.cash.create', '现金收款', 'payment', '登记订单现金收款'),
    ('01JFIN00000000000000000006', 'payment.read', '查看支付', 'payment', '查看支付意图、尝试与交易'),
    ('01JFIN00000000000000000007', 'refund.cash.create', '现金退款', 'refund', '申请并执行现金退款'),
    ('01JFIN00000000000000000008', 'refund.approve', '审批退款', 'refund', '审批或拒绝退款申请'),
    ('01JFIN00000000000000000009', 'audit.read', '查看操作审计', 'audit', '查看门店敏感操作审计');

ALTER TABLE audit_events
    DROP FOREIGN KEY fk_audit_store,
    DROP FOREIGN KEY fk_audit_actor,
    MODIFY request_id VARCHAR(128) NOT NULL,
    ADD CONSTRAINT fk_audit_store_scoped FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    ADD CONSTRAINT fk_audit_actor_scoped FOREIGN KEY (tenant_id, actor_user_id) REFERENCES users (tenant_id, id);

CREATE TABLE cash_drawers (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    code VARCHAR(64) NOT NULL,
    name VARCHAR(128) NOT NULL,
    device_id VARCHAR(128) NOT NULL DEFAULT '',
    status TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1 active, 2 disabled',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_cash_drawers_tenant_store_id (tenant_id, store_id, id),
    UNIQUE KEY uk_cash_drawers_store_code (tenant_id, store_id, code),
    KEY idx_cash_drawers_store_status (tenant_id, store_id, status, code),
    CONSTRAINT fk_cash_drawers_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_cash_drawers_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT chk_cash_drawers_status CHECK (status IN (1, 2))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE shifts (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    drawer_id CHAR(26) NOT NULL,
    shift_no VARCHAR(64) NOT NULL,
    status VARCHAR(16) NOT NULL DEFAULT 'open' COMMENT 'open, closed',
    active_drawer_id CHAR(26) GENERATED ALWAYS AS (CASE WHEN status = 'open' THEN drawer_id ELSE NULL END) STORED,
    opened_by CHAR(26) NOT NULL,
    opened_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    opening_float_amount BIGINT NOT NULL DEFAULT 0,
    closed_by CHAR(26) NULL,
    closed_at DATETIME(3) NULL,
    expected_cash_amount BIGINT NULL,
    actual_cash_amount BIGINT NULL,
    variance_amount BIGINT NULL,
    note VARCHAR(500) NOT NULL DEFAULT '',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_shifts_tenant_store_id (tenant_id, store_id, id),
    UNIQUE KEY uk_shifts_store_no (tenant_id, store_id, shift_no),
    UNIQUE KEY uk_shifts_one_open_per_drawer (tenant_id, store_id, active_drawer_id),
    KEY idx_shifts_store_status_opened (tenant_id, store_id, status, opened_at),
    CONSTRAINT fk_shifts_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_shifts_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT fk_shifts_drawer FOREIGN KEY (tenant_id, store_id, drawer_id) REFERENCES cash_drawers (tenant_id, store_id, id),
    CONSTRAINT fk_shifts_opened_by FOREIGN KEY (tenant_id, opened_by) REFERENCES users (tenant_id, id),
    CONSTRAINT fk_shifts_closed_by FOREIGN KEY (tenant_id, closed_by) REFERENCES users (tenant_id, id),
    CONSTRAINT chk_shifts_status CHECK (status IN ('open', 'closed')),
    CONSTRAINT chk_shifts_opening_float CHECK (opening_float_amount >= 0),
    CONSTRAINT chk_shifts_close_fields CHECK (
        (status = 'open' AND closed_by IS NULL AND closed_at IS NULL AND expected_cash_amount IS NULL AND actual_cash_amount IS NULL AND variance_amount IS NULL)
        OR (status = 'closed' AND closed_by IS NOT NULL AND closed_at IS NOT NULL AND expected_cash_amount IS NOT NULL AND actual_cash_amount IS NOT NULL AND variance_amount = actual_cash_amount - expected_cash_amount)
    )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE payment_intents (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    order_id CHAR(26) NOT NULL,
    channel VARCHAR(16) NOT NULL DEFAULT 'cash' COMMENT 'phase 1 only: cash',
    requested_amount BIGINT NOT NULL,
    status VARCHAR(16) NOT NULL DEFAULT 'pending' COMMENT 'pending, succeeded, canceled',
    created_by CHAR(26) NOT NULL,
    succeeded_at DATETIME(3) NULL,
    canceled_at DATETIME(3) NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_payment_intents_tenant_store_id (tenant_id, store_id, id),
    KEY idx_payment_intents_order_created (tenant_id, store_id, order_id, created_at),
    KEY idx_payment_intents_store_status (tenant_id, store_id, status, created_at),
    CONSTRAINT fk_payment_intents_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_payment_intents_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT fk_payment_intents_order FOREIGN KEY (tenant_id, store_id, order_id) REFERENCES orders (tenant_id, store_id, id),
    CONSTRAINT fk_payment_intents_created_by FOREIGN KEY (tenant_id, created_by) REFERENCES users (tenant_id, id),
    CONSTRAINT chk_payment_intents_channel CHECK (channel = 'cash'),
    CONSTRAINT chk_payment_intents_amount CHECK (requested_amount > 0),
    CONSTRAINT chk_payment_intents_status CHECK (status IN ('pending', 'succeeded', 'canceled')),
    CONSTRAINT chk_payment_intents_terminal_time CHECK (
        (status = 'pending' AND succeeded_at IS NULL AND canceled_at IS NULL)
        OR (status = 'succeeded' AND succeeded_at IS NOT NULL AND canceled_at IS NULL)
        OR (status = 'canceled' AND succeeded_at IS NULL AND canceled_at IS NOT NULL)
    )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE payment_attempts (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    payment_intent_id CHAR(26) NOT NULL,
    attempt_no INT UNSIGNED NOT NULL,
    status VARCHAR(16) NOT NULL COMMENT 'processing, succeeded, failed',
    failure_reason VARCHAR(500) NOT NULL DEFAULT '',
    started_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    finished_at DATETIME(3) NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_payment_attempts_tenant_store_id (tenant_id, store_id, id),
    UNIQUE KEY uk_payment_attempts_intent_no (tenant_id, store_id, payment_intent_id, attempt_no),
    UNIQUE KEY uk_payment_attempts_intent_id (tenant_id, store_id, payment_intent_id, id),
    CONSTRAINT fk_payment_attempts_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_payment_attempts_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT fk_payment_attempts_intent FOREIGN KEY (tenant_id, store_id, payment_intent_id) REFERENCES payment_intents (tenant_id, store_id, id),
    CONSTRAINT chk_payment_attempts_no CHECK (attempt_no > 0),
    CONSTRAINT chk_payment_attempts_status CHECK (status IN ('processing', 'succeeded', 'failed')),
    CONSTRAINT chk_payment_attempts_finish CHECK ((status = 'processing' AND finished_at IS NULL) OR (status IN ('succeeded', 'failed') AND finished_at IS NOT NULL))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE payment_transactions (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    order_id CHAR(26) NOT NULL,
    payment_intent_id CHAR(26) NOT NULL,
    payment_attempt_id CHAR(26) NOT NULL,
    shift_id CHAR(26) NOT NULL,
    transaction_no VARCHAR(64) NOT NULL,
    channel VARCHAR(16) NOT NULL DEFAULT 'cash' COMMENT 'phase 1 only: cash',
    amount BIGINT NOT NULL,
    received_amount BIGINT NOT NULL,
    change_amount BIGINT NOT NULL,
    status VARCHAR(16) NOT NULL DEFAULT 'succeeded' COMMENT 'succeeded, voided',
    cashier_user_id CHAR(26) NOT NULL,
    paid_at DATETIME(3) NOT NULL,
    voided_at DATETIME(3) NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_payment_transactions_tenant_store_id (tenant_id, store_id, id),
    UNIQUE KEY uk_payment_transactions_store_no (tenant_id, store_id, transaction_no),
    UNIQUE KEY uk_payment_transactions_attempt (tenant_id, store_id, payment_attempt_id),
    UNIQUE KEY uk_payment_transactions_order_id (tenant_id, store_id, order_id, id),
    KEY idx_payment_transactions_order_paid (tenant_id, store_id, order_id, paid_at),
    KEY idx_payment_transactions_shift_paid (tenant_id, store_id, shift_id, paid_at),
    CONSTRAINT fk_payment_transactions_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_payment_transactions_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT fk_payment_transactions_order FOREIGN KEY (tenant_id, store_id, order_id) REFERENCES orders (tenant_id, store_id, id),
    CONSTRAINT fk_payment_transactions_intent FOREIGN KEY (tenant_id, store_id, payment_intent_id) REFERENCES payment_intents (tenant_id, store_id, id),
    CONSTRAINT fk_payment_transactions_attempt FOREIGN KEY (tenant_id, store_id, payment_intent_id, payment_attempt_id) REFERENCES payment_attempts (tenant_id, store_id, payment_intent_id, id),
    CONSTRAINT fk_payment_transactions_shift FOREIGN KEY (tenant_id, store_id, shift_id) REFERENCES shifts (tenant_id, store_id, id),
    CONSTRAINT fk_payment_transactions_cashier FOREIGN KEY (tenant_id, cashier_user_id) REFERENCES users (tenant_id, id),
    CONSTRAINT chk_payment_transactions_channel CHECK (channel = 'cash'),
    CONSTRAINT chk_payment_transactions_amounts CHECK (amount > 0 AND received_amount >= amount AND change_amount = received_amount - amount),
    CONSTRAINT chk_payment_transactions_status CHECK (status IN ('succeeded', 'voided')),
    CONSTRAINT chk_payment_transactions_void_time CHECK ((status = 'succeeded' AND voided_at IS NULL) OR (status = 'voided' AND voided_at IS NOT NULL))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE refunds (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    order_id CHAR(26) NOT NULL,
    payment_transaction_id CHAR(26) NOT NULL,
    refund_no VARCHAR(64) NOT NULL,
    requested_amount BIGINT NOT NULL,
    reason VARCHAR(500) NOT NULL,
    status VARCHAR(16) NOT NULL DEFAULT 'pending' COMMENT 'pending, approved, rejected, completed',
    requested_by CHAR(26) NOT NULL,
    requested_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    approved_by CHAR(26) NULL,
    approved_at DATETIME(3) NULL,
    rejected_by CHAR(26) NULL,
    rejected_at DATETIME(3) NULL,
    rejection_reason VARCHAR(500) NOT NULL DEFAULT '',
    completed_at DATETIME(3) NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_refunds_tenant_store_id (tenant_id, store_id, id),
    UNIQUE KEY uk_refunds_store_no (tenant_id, store_id, refund_no),
    UNIQUE KEY uk_refunds_payment_id (tenant_id, store_id, payment_transaction_id, id),
    KEY idx_refunds_payment_created (tenant_id, store_id, payment_transaction_id, created_at),
    KEY idx_refunds_store_status (tenant_id, store_id, status, created_at),
    CONSTRAINT fk_refunds_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_refunds_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT fk_refunds_payment_order FOREIGN KEY (tenant_id, store_id, order_id, payment_transaction_id) REFERENCES payment_transactions (tenant_id, store_id, order_id, id),
    CONSTRAINT fk_refunds_requested_by FOREIGN KEY (tenant_id, requested_by) REFERENCES users (tenant_id, id),
    CONSTRAINT fk_refunds_approved_by FOREIGN KEY (tenant_id, approved_by) REFERENCES users (tenant_id, id),
    CONSTRAINT fk_refunds_rejected_by FOREIGN KEY (tenant_id, rejected_by) REFERENCES users (tenant_id, id),
    CONSTRAINT chk_refunds_amount CHECK (requested_amount > 0),
    CONSTRAINT chk_refunds_reason CHECK (CHAR_LENGTH(reason) > 0),
    CONSTRAINT chk_refunds_status CHECK (status IN ('pending', 'approved', 'rejected', 'completed')),
    CONSTRAINT chk_refunds_decision_fields CHECK (
        (status = 'pending' AND approved_by IS NULL AND approved_at IS NULL AND rejected_by IS NULL AND rejected_at IS NULL AND completed_at IS NULL)
        OR (status = 'approved' AND approved_by IS NOT NULL AND approved_at IS NOT NULL AND rejected_by IS NULL AND rejected_at IS NULL AND completed_at IS NULL)
        OR (status = 'rejected' AND approved_by IS NULL AND approved_at IS NULL AND rejected_by IS NOT NULL AND rejected_at IS NOT NULL AND CHAR_LENGTH(rejection_reason) > 0 AND completed_at IS NULL)
        OR (status = 'completed' AND approved_by IS NOT NULL AND approved_at IS NOT NULL AND rejected_by IS NULL AND rejected_at IS NULL AND completed_at IS NOT NULL)
    )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE refund_transactions (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    refund_id CHAR(26) NOT NULL,
    payment_transaction_id CHAR(26) NOT NULL,
    shift_id CHAR(26) NOT NULL,
    transaction_no VARCHAR(64) NOT NULL,
    channel VARCHAR(16) NOT NULL DEFAULT 'cash' COMMENT 'phase 1 only: cash',
    amount BIGINT NOT NULL,
    status VARCHAR(16) NOT NULL DEFAULT 'succeeded' COMMENT 'succeeded, failed',
    handled_by CHAR(26) NOT NULL,
    processed_at DATETIME(3) NOT NULL,
    failure_reason VARCHAR(500) NOT NULL DEFAULT '',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_refund_transactions_tenant_store_id (tenant_id, store_id, id),
    UNIQUE KEY uk_refund_transactions_store_no (tenant_id, store_id, transaction_no),
    UNIQUE KEY uk_refund_transactions_refund (tenant_id, store_id, refund_id),
    KEY idx_refund_transactions_payment (tenant_id, store_id, payment_transaction_id, processed_at),
    KEY idx_refund_transactions_shift (tenant_id, store_id, shift_id, processed_at),
    CONSTRAINT fk_refund_transactions_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_refund_transactions_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT fk_refund_transactions_refund_payment FOREIGN KEY (tenant_id, store_id, payment_transaction_id, refund_id) REFERENCES refunds (tenant_id, store_id, payment_transaction_id, id),
    CONSTRAINT fk_refund_transactions_shift FOREIGN KEY (tenant_id, store_id, shift_id) REFERENCES shifts (tenant_id, store_id, id),
    CONSTRAINT fk_refund_transactions_handler FOREIGN KEY (tenant_id, handled_by) REFERENCES users (tenant_id, id),
    CONSTRAINT chk_refund_transactions_channel CHECK (channel = 'cash'),
    CONSTRAINT chk_refund_transactions_amount CHECK (amount > 0),
    CONSTRAINT chk_refund_transactions_status CHECK (status IN ('succeeded', 'failed')),
    CONSTRAINT chk_refund_transactions_failure CHECK ((status = 'succeeded' AND failure_reason = '') OR (status = 'failed' AND CHAR_LENGTH(failure_reason) > 0))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE cash_movements (
    id CHAR(26) NOT NULL,
    tenant_id CHAR(26) NOT NULL,
    store_id CHAR(26) NOT NULL,
    shift_id CHAR(26) NOT NULL,
    sequence_no BIGINT UNSIGNED NOT NULL,
    movement_type VARCHAR(24) NOT NULL COMMENT 'opening_float, cash_sale, cash_refund, cash_in, cash_out, cash_drop, closing_adjustment',
    amount BIGINT NOT NULL COMMENT 'signed minimum currency units; positive adds cash, negative removes cash',
    payment_transaction_id CHAR(26) NULL,
    refund_transaction_id CHAR(26) NULL,
    reason VARCHAR(500) NOT NULL DEFAULT '',
    actor_user_id CHAR(26) NOT NULL,
    request_id VARCHAR(128) NOT NULL,
    occurred_at DATETIME(3) NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_cash_movements_tenant_store_id (tenant_id, store_id, id),
    UNIQUE KEY uk_cash_movements_shift_sequence (tenant_id, store_id, shift_id, sequence_no),
    UNIQUE KEY uk_cash_movements_payment (tenant_id, store_id, payment_transaction_id),
    UNIQUE KEY uk_cash_movements_refund (tenant_id, store_id, refund_transaction_id),
    KEY idx_cash_movements_shift_occurred (tenant_id, store_id, shift_id, occurred_at),
    KEY idx_cash_movements_request (tenant_id, request_id),
    CONSTRAINT fk_cash_movements_tenant FOREIGN KEY (tenant_id) REFERENCES tenants (id),
    CONSTRAINT fk_cash_movements_store FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id),
    CONSTRAINT fk_cash_movements_shift FOREIGN KEY (tenant_id, store_id, shift_id) REFERENCES shifts (tenant_id, store_id, id),
    CONSTRAINT fk_cash_movements_payment FOREIGN KEY (tenant_id, store_id, payment_transaction_id) REFERENCES payment_transactions (tenant_id, store_id, id),
    CONSTRAINT fk_cash_movements_refund FOREIGN KEY (tenant_id, store_id, refund_transaction_id) REFERENCES refund_transactions (tenant_id, store_id, id),
    CONSTRAINT fk_cash_movements_actor FOREIGN KEY (tenant_id, actor_user_id) REFERENCES users (tenant_id, id),
    CONSTRAINT chk_cash_movements_sequence CHECK (sequence_no > 0),
    CONSTRAINT chk_cash_movements_type CHECK (movement_type IN ('opening_float', 'cash_sale', 'cash_refund', 'cash_in', 'cash_out', 'cash_drop', 'closing_adjustment')),
    CONSTRAINT chk_cash_movements_amount CHECK (amount <> 0),
    CONSTRAINT chk_cash_movements_reference CHECK (
        (movement_type = 'cash_sale' AND amount > 0 AND payment_transaction_id IS NOT NULL AND refund_transaction_id IS NULL)
        OR (movement_type = 'cash_refund' AND amount < 0 AND payment_transaction_id IS NULL AND refund_transaction_id IS NOT NULL)
        OR (movement_type NOT IN ('cash_sale', 'cash_refund') AND payment_transaction_id IS NULL AND refund_transaction_id IS NULL)
    )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Payment/refund transactions, cash movements and audit events are append-only
-- by repository contract. Production grants must deny UPDATE/DELETE on these
-- fact tables. Services enforce paid/refunded cumulative amount limits while
-- locking order/payment rows; a CHECK constraint cannot enforce cross-row sums.

-- +goose Down
DROP TABLE IF EXISTS cash_movements;
DROP TABLE IF EXISTS refund_transactions;
DROP TABLE IF EXISTS refunds;
DROP TABLE IF EXISTS payment_transactions;
DROP TABLE IF EXISTS payment_attempts;
DROP TABLE IF EXISTS payment_intents;
DROP TABLE IF EXISTS shifts;
DROP TABLE IF EXISTS cash_drawers;
ALTER TABLE audit_events
    DROP FOREIGN KEY fk_audit_store_scoped,
    DROP FOREIGN KEY fk_audit_actor_scoped,
    MODIFY request_id VARCHAR(64) NOT NULL,
    ADD CONSTRAINT fk_audit_store FOREIGN KEY (store_id) REFERENCES stores (id),
    ADD CONSTRAINT fk_audit_actor FOREIGN KEY (actor_user_id) REFERENCES users (id);
DELETE FROM role_permissions WHERE permission_id IN (
    '01JFIN00000000000000000001', '01JFIN00000000000000000002', '01JFIN00000000000000000003',
    '01JFIN00000000000000000004', '01JFIN00000000000000000005', '01JFIN00000000000000000006',
    '01JFIN00000000000000000007', '01JFIN00000000000000000008', '01JFIN00000000000000000009'
);
DELETE FROM permissions WHERE id IN (
    '01JFIN00000000000000000001', '01JFIN00000000000000000002', '01JFIN00000000000000000003',
    '01JFIN00000000000000000004', '01JFIN00000000000000000005', '01JFIN00000000000000000006',
    '01JFIN00000000000000000007', '01JFIN00000000000000000008', '01JFIN00000000000000000009'
);
