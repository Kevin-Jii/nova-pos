-- +goose Up
-- 资金域所有人工操作明确保存租户用户或平台管理员身份，严禁平台身份冒充租户用户。
ALTER TABLE audit_events
    DROP FOREIGN KEY fk_audit_actor_scoped,
    MODIFY COLUMN actor_user_id CHAR(26) NULL,
    ADD COLUMN platform_actor_id CHAR(26) NULL AFTER actor_user_id,
    ADD KEY idx_audit_events_platform_actor (platform_actor_id),
    ADD CONSTRAINT fk_audit_tenant_actor_scoped FOREIGN KEY (tenant_id, actor_user_id) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_audit_platform_actor FOREIGN KEY (platform_actor_id) REFERENCES platform_admins (id),
    ADD CONSTRAINT chk_audit_events_actor CHECK (
        (actor_user_id IS NOT NULL AND platform_actor_id IS NULL)
        OR (actor_user_id IS NULL AND platform_actor_id IS NOT NULL)
    );

ALTER TABLE shifts
    DROP CHECK chk_shifts_close_fields,
    DROP FOREIGN KEY fk_shifts_opened_by,
    DROP FOREIGN KEY fk_shifts_closed_by,
    MODIFY COLUMN opened_by CHAR(26) NULL,
    ADD COLUMN platform_opened_by CHAR(26) NULL AFTER opened_by,
    ADD COLUMN platform_closed_by CHAR(26) NULL AFTER closed_by,
    ADD KEY idx_shifts_platform_opened_by (platform_opened_by),
    ADD KEY idx_shifts_platform_closed_by (platform_closed_by),
    ADD CONSTRAINT fk_shifts_tenant_opened_by FOREIGN KEY (tenant_id, opened_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_shifts_tenant_closed_by FOREIGN KEY (tenant_id, closed_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_shifts_platform_opened_by FOREIGN KEY (platform_opened_by) REFERENCES platform_admins (id),
    ADD CONSTRAINT fk_shifts_platform_closed_by FOREIGN KEY (platform_closed_by) REFERENCES platform_admins (id),
    ADD CONSTRAINT chk_shifts_open_actor CHECK (
        (opened_by IS NOT NULL AND platform_opened_by IS NULL)
        OR (opened_by IS NULL AND platform_opened_by IS NOT NULL)
    ),
    ADD CONSTRAINT chk_shifts_close_fields CHECK (
        (status = 'open' AND closed_by IS NULL AND platform_closed_by IS NULL AND closed_at IS NULL AND expected_cash_amount IS NULL AND actual_cash_amount IS NULL AND variance_amount IS NULL)
        OR (status = 'closed' AND closed_at IS NOT NULL AND expected_cash_amount IS NOT NULL AND actual_cash_amount IS NOT NULL AND variance_amount = actual_cash_amount - expected_cash_amount AND (
            (closed_by IS NOT NULL AND platform_closed_by IS NULL)
            OR (closed_by IS NULL AND platform_closed_by IS NOT NULL)
        ))
    );

ALTER TABLE payment_intents
    DROP FOREIGN KEY fk_payment_intents_created_by,
    MODIFY COLUMN created_by CHAR(26) NULL,
    ADD COLUMN platform_created_by CHAR(26) NULL AFTER created_by,
    ADD KEY idx_payment_intents_platform_created_by (platform_created_by),
    ADD CONSTRAINT fk_payment_intents_tenant_created_by FOREIGN KEY (tenant_id, created_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_payment_intents_platform_created_by FOREIGN KEY (platform_created_by) REFERENCES platform_admins (id),
    ADD CONSTRAINT chk_payment_intents_create_actor CHECK (
        (created_by IS NOT NULL AND platform_created_by IS NULL)
        OR (created_by IS NULL AND platform_created_by IS NOT NULL)
    );

ALTER TABLE payment_transactions
    DROP FOREIGN KEY fk_payment_transactions_cashier,
    MODIFY COLUMN cashier_user_id CHAR(26) NULL,
    ADD COLUMN platform_cashier_id CHAR(26) NULL AFTER cashier_user_id,
    ADD KEY idx_payment_transactions_platform_cashier (platform_cashier_id),
    ADD CONSTRAINT fk_payment_transactions_tenant_cashier FOREIGN KEY (tenant_id, cashier_user_id) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_payment_transactions_platform_cashier FOREIGN KEY (platform_cashier_id) REFERENCES platform_admins (id),
    ADD CONSTRAINT chk_payment_transactions_cashier_actor CHECK (
        (cashier_user_id IS NOT NULL AND platform_cashier_id IS NULL)
        OR (cashier_user_id IS NULL AND platform_cashier_id IS NOT NULL)
    );

ALTER TABLE refunds
    DROP CHECK chk_refunds_decision_fields,
    DROP FOREIGN KEY fk_refunds_requested_by,
    DROP FOREIGN KEY fk_refunds_approved_by,
    DROP FOREIGN KEY fk_refunds_rejected_by,
    MODIFY COLUMN requested_by CHAR(26) NULL,
    ADD COLUMN platform_requested_by CHAR(26) NULL AFTER requested_by,
    ADD COLUMN platform_approved_by CHAR(26) NULL AFTER approved_by,
    ADD COLUMN platform_rejected_by CHAR(26) NULL AFTER rejected_by,
    ADD KEY idx_refunds_platform_requested_by (platform_requested_by),
    ADD KEY idx_refunds_platform_approved_by (platform_approved_by),
    ADD KEY idx_refunds_platform_rejected_by (platform_rejected_by),
    ADD CONSTRAINT fk_refunds_tenant_requested_by FOREIGN KEY (tenant_id, requested_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_refunds_tenant_approved_by FOREIGN KEY (tenant_id, approved_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_refunds_tenant_rejected_by FOREIGN KEY (tenant_id, rejected_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_refunds_platform_requested_by FOREIGN KEY (platform_requested_by) REFERENCES platform_admins (id),
    ADD CONSTRAINT fk_refunds_platform_approved_by FOREIGN KEY (platform_approved_by) REFERENCES platform_admins (id),
    ADD CONSTRAINT fk_refunds_platform_rejected_by FOREIGN KEY (platform_rejected_by) REFERENCES platform_admins (id),
    ADD CONSTRAINT chk_refunds_request_actor CHECK (
        (requested_by IS NOT NULL AND platform_requested_by IS NULL)
        OR (requested_by IS NULL AND platform_requested_by IS NOT NULL)
    ),
    ADD CONSTRAINT chk_refunds_decision_fields CHECK (
        (status = 'pending' AND approved_by IS NULL AND platform_approved_by IS NULL AND approved_at IS NULL AND rejected_by IS NULL AND platform_rejected_by IS NULL AND rejected_at IS NULL AND completed_at IS NULL)
        OR (status = 'approved' AND approved_at IS NOT NULL AND rejected_by IS NULL AND platform_rejected_by IS NULL AND rejected_at IS NULL AND completed_at IS NULL AND ((approved_by IS NOT NULL AND platform_approved_by IS NULL) OR (approved_by IS NULL AND platform_approved_by IS NOT NULL)))
        OR (status = 'rejected' AND approved_by IS NULL AND platform_approved_by IS NULL AND approved_at IS NULL AND rejected_at IS NOT NULL AND CHAR_LENGTH(rejection_reason) > 0 AND completed_at IS NULL AND ((rejected_by IS NOT NULL AND platform_rejected_by IS NULL) OR (rejected_by IS NULL AND platform_rejected_by IS NOT NULL)))
        OR (status = 'completed' AND approved_at IS NOT NULL AND rejected_by IS NULL AND platform_rejected_by IS NULL AND rejected_at IS NULL AND completed_at IS NOT NULL AND ((approved_by IS NOT NULL AND platform_approved_by IS NULL) OR (approved_by IS NULL AND platform_approved_by IS NOT NULL)))
    );

ALTER TABLE refund_transactions
    DROP FOREIGN KEY fk_refund_transactions_handler,
    MODIFY COLUMN handled_by CHAR(26) NULL,
    ADD COLUMN platform_handled_by CHAR(26) NULL AFTER handled_by,
    ADD KEY idx_refund_transactions_platform_handler (platform_handled_by),
    ADD CONSTRAINT fk_refund_transactions_tenant_handler FOREIGN KEY (tenant_id, handled_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_refund_transactions_platform_handler FOREIGN KEY (platform_handled_by) REFERENCES platform_admins (id),
    ADD CONSTRAINT chk_refund_transactions_handler_actor CHECK (
        (handled_by IS NOT NULL AND platform_handled_by IS NULL)
        OR (handled_by IS NULL AND platform_handled_by IS NOT NULL)
    );

ALTER TABLE cash_movements
    DROP FOREIGN KEY fk_cash_movements_actor,
    MODIFY COLUMN actor_user_id CHAR(26) NULL,
    ADD COLUMN platform_actor_id CHAR(26) NULL AFTER actor_user_id,
    ADD KEY idx_cash_movements_platform_actor (platform_actor_id),
    ADD CONSTRAINT fk_cash_movements_tenant_actor FOREIGN KEY (tenant_id, actor_user_id) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_cash_movements_platform_actor FOREIGN KEY (platform_actor_id) REFERENCES platform_admins (id),
    ADD CONSTRAINT chk_cash_movements_actor CHECK (
        (actor_user_id IS NOT NULL AND platform_actor_id IS NULL)
        OR (actor_user_id IS NULL AND platform_actor_id IS NOT NULL)
    );

-- +goose Down
-- 任一平台 actor 仍存在时恢复 NOT NULL 会安全失败，禁止回滚时丢失或伪造身份。
ALTER TABLE cash_movements
    DROP CHECK chk_cash_movements_actor,
    DROP FOREIGN KEY fk_cash_movements_platform_actor,
    DROP FOREIGN KEY fk_cash_movements_tenant_actor,
    DROP INDEX idx_cash_movements_platform_actor,
    DROP COLUMN platform_actor_id,
    MODIFY COLUMN actor_user_id CHAR(26) NOT NULL,
    ADD CONSTRAINT fk_cash_movements_actor FOREIGN KEY (tenant_id, actor_user_id) REFERENCES users (tenant_id, id);

ALTER TABLE refund_transactions
    DROP CHECK chk_refund_transactions_handler_actor,
    DROP FOREIGN KEY fk_refund_transactions_platform_handler,
    DROP FOREIGN KEY fk_refund_transactions_tenant_handler,
    DROP INDEX idx_refund_transactions_platform_handler,
    DROP COLUMN platform_handled_by,
    MODIFY COLUMN handled_by CHAR(26) NOT NULL,
    ADD CONSTRAINT fk_refund_transactions_handler FOREIGN KEY (tenant_id, handled_by) REFERENCES users (tenant_id, id);

ALTER TABLE refunds
    DROP CHECK chk_refunds_decision_fields,
    DROP CHECK chk_refunds_request_actor,
    DROP FOREIGN KEY fk_refunds_platform_rejected_by,
    DROP FOREIGN KEY fk_refunds_platform_approved_by,
    DROP FOREIGN KEY fk_refunds_platform_requested_by,
    DROP FOREIGN KEY fk_refunds_tenant_rejected_by,
    DROP FOREIGN KEY fk_refunds_tenant_approved_by,
    DROP FOREIGN KEY fk_refunds_tenant_requested_by,
    DROP INDEX idx_refunds_platform_rejected_by,
    DROP INDEX idx_refunds_platform_approved_by,
    DROP INDEX idx_refunds_platform_requested_by,
    DROP COLUMN platform_rejected_by,
    DROP COLUMN platform_approved_by,
    DROP COLUMN platform_requested_by,
    MODIFY COLUMN requested_by CHAR(26) NOT NULL,
    ADD CONSTRAINT fk_refunds_requested_by FOREIGN KEY (tenant_id, requested_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_refunds_approved_by FOREIGN KEY (tenant_id, approved_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_refunds_rejected_by FOREIGN KEY (tenant_id, rejected_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT chk_refunds_decision_fields CHECK (
        (status = 'pending' AND approved_by IS NULL AND approved_at IS NULL AND rejected_by IS NULL AND rejected_at IS NULL AND completed_at IS NULL)
        OR (status = 'approved' AND approved_by IS NOT NULL AND approved_at IS NOT NULL AND rejected_by IS NULL AND rejected_at IS NULL AND completed_at IS NULL)
        OR (status = 'rejected' AND approved_by IS NULL AND approved_at IS NULL AND rejected_by IS NOT NULL AND rejected_at IS NOT NULL AND CHAR_LENGTH(rejection_reason) > 0 AND completed_at IS NULL)
        OR (status = 'completed' AND approved_by IS NOT NULL AND approved_at IS NOT NULL AND rejected_by IS NULL AND rejected_at IS NULL AND completed_at IS NOT NULL)
    );

ALTER TABLE payment_transactions
    DROP CHECK chk_payment_transactions_cashier_actor,
    DROP FOREIGN KEY fk_payment_transactions_platform_cashier,
    DROP FOREIGN KEY fk_payment_transactions_tenant_cashier,
    DROP INDEX idx_payment_transactions_platform_cashier,
    DROP COLUMN platform_cashier_id,
    MODIFY COLUMN cashier_user_id CHAR(26) NOT NULL,
    ADD CONSTRAINT fk_payment_transactions_cashier FOREIGN KEY (tenant_id, cashier_user_id) REFERENCES users (tenant_id, id);

ALTER TABLE payment_intents
    DROP CHECK chk_payment_intents_create_actor,
    DROP FOREIGN KEY fk_payment_intents_platform_created_by,
    DROP FOREIGN KEY fk_payment_intents_tenant_created_by,
    DROP INDEX idx_payment_intents_platform_created_by,
    DROP COLUMN platform_created_by,
    MODIFY COLUMN created_by CHAR(26) NOT NULL,
    ADD CONSTRAINT fk_payment_intents_created_by FOREIGN KEY (tenant_id, created_by) REFERENCES users (tenant_id, id);

ALTER TABLE shifts
    DROP CHECK chk_shifts_close_fields,
    DROP CHECK chk_shifts_open_actor,
    DROP FOREIGN KEY fk_shifts_platform_closed_by,
    DROP FOREIGN KEY fk_shifts_platform_opened_by,
    DROP FOREIGN KEY fk_shifts_tenant_closed_by,
    DROP FOREIGN KEY fk_shifts_tenant_opened_by,
    DROP INDEX idx_shifts_platform_closed_by,
    DROP INDEX idx_shifts_platform_opened_by,
    DROP COLUMN platform_closed_by,
    DROP COLUMN platform_opened_by,
    MODIFY COLUMN opened_by CHAR(26) NOT NULL,
    ADD CONSTRAINT fk_shifts_opened_by FOREIGN KEY (tenant_id, opened_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT fk_shifts_closed_by FOREIGN KEY (tenant_id, closed_by) REFERENCES users (tenant_id, id),
    ADD CONSTRAINT chk_shifts_close_fields CHECK (
        (status = 'open' AND closed_by IS NULL AND closed_at IS NULL AND expected_cash_amount IS NULL AND actual_cash_amount IS NULL AND variance_amount IS NULL)
        OR (status = 'closed' AND closed_by IS NOT NULL AND closed_at IS NOT NULL AND expected_cash_amount IS NOT NULL AND actual_cash_amount IS NOT NULL AND variance_amount = actual_cash_amount - expected_cash_amount)
    );

ALTER TABLE audit_events
    DROP CHECK chk_audit_events_actor,
    DROP FOREIGN KEY fk_audit_platform_actor,
    DROP FOREIGN KEY fk_audit_tenant_actor_scoped,
    DROP INDEX idx_audit_events_platform_actor,
    DROP COLUMN platform_actor_id,
    MODIFY COLUMN actor_user_id CHAR(26) NULL,
    ADD CONSTRAINT fk_audit_actor_scoped FOREIGN KEY (tenant_id, actor_user_id) REFERENCES users (tenant_id, id);
