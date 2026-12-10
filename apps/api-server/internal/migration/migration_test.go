package migration

import (
	"context"
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// TestIdentityMigrationContainsRequiredTables 验证身份迁移脚本包含租户、用户、角色权限和审计等必要建表语句，并含 Down 回滚段。
func TestIdentityMigrationContainsRequiredTables(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00001_identity.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, table := range []string{
		"tenants", "stores", "users", "roles", "permissions", "menus",
		"user_roles", "role_permissions", "role_menus", "user_store_scopes", "audit_events",
	} {
		if !strings.Contains(sqlText, "CREATE TABLE "+table+" (") {
			t.Errorf("测试未通过：参数1=%s", table)
		}
	}
	if !strings.Contains(sqlText, "-- +goose Down") {
		t.Error("测试未通过")
	}
}

// TestCatalogMigrationContainsCompleteMenuSchema 验证商品目录迁移包含完整菜单表、金额字段、发布权限及版本/幂等唯一约束。
func TestCatalogMigrationContainsCompleteMenuSchema(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00003_catalog.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	tables := []string{
		"catalog_categories", "catalog_products", "catalog_skus",
		"catalog_spec_groups", "catalog_spec_values", "catalog_product_spec_groups", "catalog_sku_spec_values",
		"catalog_modifier_groups", "catalog_modifiers", "catalog_product_modifier_groups",
		"catalog_combos", "catalog_combo_groups", "catalog_combo_options",
		"store_sku_overrides", "store_menu_states", "store_menu_publications",
	}
	for _, table := range tables {
		if !strings.Contains(sqlText, "CREATE TABLE "+table+" (") {
			t.Errorf("测试未通过：参数1=%s", table)
		}
	}
	for _, moneyColumn := range []string{"price_amount BIGINT", "cost_amount BIGINT", "price_delta_amount BIGINT"} {
		if !strings.Contains(sqlText, moneyColumn) {
			t.Errorf("测试未通过：参数1=%s", moneyColumn)
		}
	}
	for _, required := range []string{
		"'catalog.read'", "'catalog.write'", "'catalog.publish'",
		"UNIQUE KEY uk_store_menu_publications_store_version (tenant_id, store_id, version)",
		"UNIQUE KEY uk_store_menu_publications_store_idempotency (tenant_id, store_id, idempotency_key)",
		"snapshot JSON NOT NULL", "snapshot_sha256 CHAR(64) NOT NULL",
		"FOREIGN KEY (tenant_id, store_id) REFERENCES stores (tenant_id, id)",
		"append-only by repository contract", "deny UPDATE/DELETE",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("测试未通过：参数1=%q", required)
		}
	}

	upAndDown := strings.Split(sqlText, "-- +goose Down")
	if len(upAndDown) != 2 {
		t.Fatal("测试未通过")
	}
	dropPattern := regexp.MustCompile(`DROP TABLE IF EXISTS ([a-z_]+);`)
	matches := dropPattern.FindAllStringSubmatch(upAndDown[1], -1)
	if len(matches) != len(tables) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%d", len(matches), len(tables))
	}
	for index, match := range matches {
		want := tables[len(tables)-1-index]
		if match[1] != want {
			t.Errorf("测试未通过：参数1=%d，参数2=%s，参数3=%s", index, match[1], want)
		}
	}
}

// TestDiningOrderingMigrationContainsRequiredInvariants 验证堂食下单迁移包含桌台会话与订单相关表，以及一桌一开台和金额等约束。
func TestDiningOrderingMigrationContainsRequiredInvariants(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00004_dining_ordering.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	tables := []string{
		"dining_areas", "dining_tables", "dining_sessions", "orders",
		"order_items", "order_item_returns", "order_events", "idempotency_requests",
	}
	for _, table := range tables {
		if !strings.Contains(sqlText, "CREATE TABLE "+table+" (") {
			t.Errorf("测试未通过：参数1=%s", table)
		}
	}
	for _, required := range []string{
		"UNIQUE KEY uk_store_menu_publications_tenant_store_id (tenant_id, store_id, id)",
		"active_table_id CHAR(26) GENERATED ALWAYS AS",
		"UNIQUE KEY uk_dining_sessions_one_open_per_table (tenant_id, store_id, active_table_id)",
		"FOREIGN KEY (tenant_id, store_id, menu_publication_id) REFERENCES store_menu_publications (tenant_id, store_id, id)",
		"FOREIGN KEY (tenant_id, store_id, order_id, order_item_id) REFERENCES order_items (tenant_id, store_id, order_id, id)",
		"CONSTRAINT chk_orders_session_type CHECK",
		"CONSTRAINT chk_orders_amounts CHECK",
		"CONSTRAINT chk_order_items_amounts CHECK",
		"UNIQUE KEY uk_idempotency_requests_tenant_operation_request (tenant_id, operation, request_id)",
		"'dining.session.open'", "'dining.session.close'", "'order.create'", "'order.return'",
		"Order events are append-only by repository contract", "deny UPDATE/DELETE",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("测试未通过：参数1=%q", required)
		}
	}

	upAndDown := strings.Split(sqlText, "-- +goose Down")
	if len(upAndDown) != 2 {
		t.Fatal("测试未通过")
	}
	dropPattern := regexp.MustCompile(`DROP TABLE IF EXISTS ([a-z_]+);`)
	matches := dropPattern.FindAllStringSubmatch(upAndDown[1], -1)
	if len(matches) != len(tables) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%d", len(matches), len(tables))
	}
	for index, match := range matches {
		want := tables[len(tables)-1-index]
		if match[1] != want {
			t.Errorf("测试未通过：参数1=%d，参数2=%s，参数3=%s", index, match[1], want)
		}
	}
}

// TestCashFinanceMigrationContainsRequiredInvariants 验证收银财务迁移包含班次、钱箱、支付与退款等必要表和约束。
func TestCashFinanceMigrationContainsRequiredInvariants(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00005_cash_finance.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	tables := []string{"cash_drawers", "shifts", "payment_intents", "payment_attempts", "payment_transactions", "refunds", "refund_transactions", "cash_movements"}
	for _, table := range tables {
		if !strings.Contains(sqlText, "CREATE TABLE "+table+" (") {
			t.Errorf("测试未通过：参数1=%s", table)
		}
	}
	for _, required := range []string{
		"active_drawer_id CHAR(26) GENERATED ALWAYS AS",
		"UNIQUE KEY uk_shifts_one_open_per_drawer (tenant_id, store_id, active_drawer_id)",
		"FOREIGN KEY (tenant_id, store_id, order_id, payment_transaction_id) REFERENCES payment_transactions",
		"FOREIGN KEY (tenant_id, store_id, payment_transaction_id, refund_id) REFERENCES refunds",
		"UNIQUE KEY uk_cash_movements_shift_sequence (tenant_id, store_id, shift_id, sequence_no)",
		"CONSTRAINT chk_payment_transactions_amounts CHECK",
		"CONSTRAINT chk_refunds_decision_fields CHECK",
		"'payment.cash.create'", "'refund.cash.create'", "'refund.approve'", "'shift.open'", "'audit.read'",
		"append-only", "deny UPDATE/DELETE", "cross-row sums",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("测试未通过：参数1=%q", required)
		}
	}
	upAndDown := strings.Split(sqlText, "-- +goose Down")
	if len(upAndDown) != 2 {
		t.Fatal("测试未通过")
	}
	dropPattern := regexp.MustCompile(`DROP TABLE IF EXISTS ([a-z_]+);`)
	matches := dropPattern.FindAllStringSubmatch(upAndDown[1], -1)
	if len(matches) != len(tables) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%d", len(matches), len(tables))
	}
	for index, match := range matches {
		want := tables[len(tables)-1-index]
		if match[1] != want {
			t.Errorf("测试未通过：参数1=%d，参数2=%s，参数3=%s", index, match[1], want)
		}
	}
}

// TestUserManagementMigrationContainsRequiredGrants 验证用户管理迁移写入所需的权限授权。
func TestUserManagementMigrationContainsRequiredGrants(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00006_user_management.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"'user.read'", "'user.create'", "'user.update'", "'user.disable'",
		"'user.password.reset'", "'user.role.assign'", "'user.store.assign'",
		"r.code = 'super_admin'", "r.built_in = 1", "r.data_scope = 'tenant'",
		"-- +goose Down", "DELETE rp FROM role_permissions", "DELETE FROM permissions",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("测试未通过：参数1=%q", required)
		}
	}
}

// TestRoleManagementMigrationContainsRequiredGrants 验证角色管理迁移写入所需的权限授权。
func TestRoleManagementMigrationContainsRequiredGrants(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00013_role_management.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"'role.read'", "'role.create'", "'role.update'", "'role.disable'",
		"'role.permission.assign'", "'role.member.assign'",
		"r.code = 'super_admin'", "r.built_in = 1", "r.data_scope = 'tenant'",
		"-- +goose Down", "DELETE rp FROM role_permissions", "DELETE FROM permissions",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("测试未通过：参数1=%q", required)
		}
	}
}

// TestLoginUsernameLookupMigrationContainsRequiredIndex 验证登录用户名查找迁移包含必要索引。
func TestLoginUsernameLookupMigrationContainsRequiredIndex(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00007_login_username_lookup.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"CREATE INDEX idx_users_username_status ON users (username, status)",
		"-- +goose Down", "DROP INDEX idx_users_username_status ON users",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("测试未通过：参数1=%q", required)
		}
	}
}

// TestDiningPlatformActorMigrationKeepsActorsExclusive 验证堂食平台操作者迁移让平台管理员与门店操作者字段互斥。
func TestDiningPlatformActorMigrationKeepsActorsExclusive(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00010_dining_platform_actor.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"ADD COLUMN platform_opened_by CHAR(26) NULL",
		"ADD COLUMN platform_closed_by CHAR(26) NULL",
		"FOREIGN KEY (platform_opened_by) REFERENCES platform_admins (id)",
		"FOREIGN KEY (platform_closed_by) REFERENCES platform_admins (id)",
		"(opened_by IS NOT NULL AND platform_opened_by IS NULL)",
		"(opened_by IS NULL AND platform_opened_by IS NOT NULL)",
		"closed_by IS NOT NULL AND platform_closed_by IS NULL",
		"closed_by IS NULL AND platform_closed_by IS NOT NULL",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("平台堂食 actor 迁移缺少约束：%q", required)
		}
	}
}

// TestOrderPlatformActorMigrationKeepsActorsExclusive 验证订单平台操作者迁移让平台管理员与门店操作者字段互斥。
func TestOrderPlatformActorMigrationKeepsActorsExclusive(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00011_order_platform_actor.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"ADD COLUMN platform_created_by CHAR(26) NULL",
		"ADD COLUMN platform_actor_id CHAR(26) NULL",
		"ADD COLUMN platform_returned_by CHAR(26) NULL",
		"FOREIGN KEY (platform_created_by) REFERENCES platform_admins (id)",
		"FOREIGN KEY (platform_actor_id) REFERENCES platform_admins (id)",
		"FOREIGN KEY (platform_returned_by) REFERENCES platform_admins (id)",
		"created_by IS NOT NULL AND platform_created_by IS NULL",
		"actor_user_id IS NULL AND platform_actor_id IS NOT NULL",
		"returned_by IS NULL AND platform_returned_by IS NOT NULL",
		"MODIFY COLUMN request_id VARCHAR(128) NOT NULL DEFAULT ''",
		"-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("平台订单 actor 迁移缺少约束：%q", required)
		}
	}
	if strings.Count(sqlText, "ADD COLUMN platform_created_by CHAR(26) NULL") != 2 {
		t.Fatal("orders 与 order_items 必须分别保存平台创建者")
	}
}

// TestFinancePlatformActorMigrationKeepsActorsExclusive 验证财务平台操作者迁移让平台管理员与门店操作者字段互斥。
func TestFinancePlatformActorMigrationKeepsActorsExclusive(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00012_finance_platform_actor.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"ADD COLUMN platform_opened_by CHAR(26) NULL",
		"ADD COLUMN platform_closed_by CHAR(26) NULL",
		"ADD COLUMN platform_created_by CHAR(26) NULL",
		"ADD COLUMN platform_cashier_id CHAR(26) NULL",
		"ADD COLUMN platform_requested_by CHAR(26) NULL",
		"ADD COLUMN platform_approved_by CHAR(26) NULL",
		"ADD COLUMN platform_rejected_by CHAR(26) NULL",
		"ADD COLUMN platform_handled_by CHAR(26) NULL",
		"FOREIGN KEY (platform_actor_id) REFERENCES platform_admins (id)",
		"FOREIGN KEY (platform_opened_by) REFERENCES platform_admins (id)",
		"FOREIGN KEY (platform_closed_by) REFERENCES platform_admins (id)",
		"FOREIGN KEY (platform_created_by) REFERENCES platform_admins (id)",
		"FOREIGN KEY (platform_cashier_id) REFERENCES platform_admins (id)",
		"FOREIGN KEY (platform_requested_by) REFERENCES platform_admins (id)",
		"FOREIGN KEY (platform_approved_by) REFERENCES platform_admins (id)",
		"FOREIGN KEY (platform_rejected_by) REFERENCES platform_admins (id)",
		"FOREIGN KEY (platform_handled_by) REFERENCES platform_admins (id)",
		"CONSTRAINT chk_shifts_open_actor CHECK",
		"closed_by IS NULL AND platform_closed_by IS NOT NULL",
		"variance_amount = actual_cash_amount - expected_cash_amount",
		"CONSTRAINT chk_refunds_request_actor CHECK",
		"approved_by IS NULL AND platform_approved_by IS NOT NULL",
		"rejected_by IS NULL AND platform_rejected_by IS NOT NULL",
		"CONSTRAINT chk_payment_transactions_cashier_actor CHECK",
		"CONSTRAINT chk_cash_movements_actor CHECK",
		"-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("平台资金 actor 迁移缺少约束：%q", required)
		}
	}
	if strings.Count(sqlText, "ADD COLUMN platform_actor_id CHAR(26) NULL") != 2 {
		t.Fatal("域审计与现金流水必须分别保存平台 actor")
	}
	if !strings.Contains(strings.Split(sqlText, "-- +goose Down")[1], "MODIFY COLUMN actor_user_id CHAR(26) NULL") {
		t.Fatal("回滚必须恢复 audit_events 原有的可空 tenant actor")
	}
}

// TestCatalogPlatformPublisherMigrationKeepsActorsExclusive 验证目录发布平台操作者迁移让平台管理员与门店操作者字段互斥。
func TestCatalogPlatformPublisherMigrationKeepsActorsExclusive(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00009_catalog_platform_publisher.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"MODIFY COLUMN published_by CHAR(26) NULL",
		"ADD COLUMN platform_published_by CHAR(26) NULL",
		"FOREIGN KEY (tenant_id, published_by) REFERENCES users (tenant_id, id)",
		"FOREIGN KEY (platform_published_by) REFERENCES platform_admins (id)",
		"(published_by IS NOT NULL AND platform_published_by IS NULL)",
		"(published_by IS NULL AND platform_published_by IS NOT NULL)",
		"-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("平台发布者迁移缺少约束：%q", required)
		}
	}
}

// TestPlatformAdminMigrationContainsIndependentIdentityAndAudit 验证平台管理员迁移包含独立的身份与审计表结构。
func TestPlatformAdminMigrationContainsIndependentIdentityAndAudit(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00008_platform_admin_identity.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"CREATE TABLE platform_admins (",
		"CREATE TABLE platform_auth_sessions (",
		"CREATE TABLE platform_audit_events (",
		"platform_admin_id CHAR(26) NOT NULL",
		"target_tenant_id CHAR(26) NULL",
		"FOREIGN KEY (platform_admin_id) REFERENCES platform_admins (id)",
		"FOREIGN KEY (target_tenant_id) REFERENCES tenants (id)",
		"DROP TABLE IF EXISTS platform_audit_events",
		"DROP TABLE IF EXISTS platform_auth_sessions",
		"DROP TABLE IF EXISTS platform_admins",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("测试未通过：参数1=%q", required)
		}
	}
	if strings.Contains(sqlText, "platform_admins (\n    id CHAR(26) NOT NULL,\n    tenant_id") {
		t.Fatal("平台管理员不得绑定租户")
	}
}

// TestEmbeddedMigrationSequence 验证嵌入的迁移文件按编号顺序排列且可被完整枚举。
func TestEmbeddedMigrationSequence(t *testing.T) {
	entries, err := fs.Glob(Files, "sql/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"sql/00001_identity.sql", "sql/00002_auth_sessions.sql", "sql/00003_catalog.sql", "sql/00004_dining_ordering.sql", "sql/00005_cash_finance.sql", "sql/00006_user_management.sql", "sql/00007_login_username_lookup.sql", "sql/00008_platform_admin_identity.sql", "sql/00009_catalog_platform_publisher.sql", "sql/00010_dining_platform_actor.sql", "sql/00011_order_platform_actor.sql", "sql/00012_finance_platform_actor.sql", "sql/00013_role_management.sql", "sql/00014_cashier_role.sql", "sql/00015_store_admin_role.sql", "sql/00016_store_settings.sql", "sql/00017_default_cash_drawer.sql", "sql/00018_shift_cash_manage.sql", "sql/00019_dining_service_mode.sql", "sql/00020_dining_table_qr.sql", "sql/00021_catalog_manage_grants.sql", "sql/00022_desktop_menu_seeds.sql", "sql/00023_menu_audience_and_catalog.sql", "sql/00024_departments.sql", "sql/00025_dictionaries.sql", "sql/00026_store_pricing_rules.sql", "sql/00027_order_history_source.sql", "sql/00028_order_history_menu.sql", "sql/00029_catalog_units_combo_items_stock.sql", "sql/00030_catalog_unit_master_data.sql", "sql/00031_catalog_stock_default_refill.sql", "sql/00032_sku_unit.sql", "sql/00033_dining_table_qr_management.sql", "sql/00034_wechat_pay.sql", "sql/00035_pay_config_permission.sql", "sql/00036_wechat_actor_checks.sql", "sql/00037_store_printers.sql", "sql/00038_printer_permission_delegates.sql", "sql/00039_printer_menu_audience_fix.sql", "sql/00040_pay_config_menu.sql", "sql/00041_dining_guest_session_actor.sql", "sql/00042_order_guest_actor.sql", "sql/00043_pay_config_public_key.sql", "sql/00044_order_refunds.sql", "sql/00045_quick_collect_micropay.sql", "sql/00046_order_acceptance.sql", "sql/00047_audit_log_menu.sql", "sql/00048_api_idempotency_keys.sql"}
	if strings.Join(entries, ",") != strings.Join(want, ",") {
		t.Fatalf("测试未通过：参数1=%v，参数2=%v", entries, want)
	}
}

// TestCatalogPlatformPublisherMigrationDoesNotReuseDroppedFKName 验证目录平台发布迁移不会复用已删除的外键名。
func TestCatalogPlatformPublisherMigrationDoesNotReuseDroppedFKName(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00009_catalog_platform_publisher.sql")
	if err != nil {
		t.Fatal(err)
	}
	up := strings.Split(string(content), "-- +goose Down")[0]
	if strings.Contains(up, "ADD CONSTRAINT fk_store_menu_publications_publisher ") {
		t.Fatal("同一条 ALTER 中不得重新添加刚删除的同名外键，MySQL 会报重复约束")
	}
	if !strings.Contains(up, "ADD CONSTRAINT fk_store_menu_publications_tenant_publisher ") {
		t.Fatal("租户发布者外键应使用新的约束名，避免与 DROP 的旧名冲突")
	}
}

// TestBuiltInCashierRoleMigrationSeedsPOSGrantsWithoutUserAdmin 验证内置收银员角色迁移授予 POS 权限，但不包含用户管理权限。
func TestBuiltInCashierRoleMigrationSeedsPOSGrantsWithoutUserAdmin(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00014_cashier_role.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"'cashier'", "'收银员'", "'assigned_stores'",
		"'catalog.read'", "'order.create'", "'order.confirm'",
		"'payment.cash.create'", "'shift.open'", "'shift.read'",
		"'dining.read'", "'dining.session.open'",
		"-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("内置收银员角色迁移缺少：%q", required)
		}
	}
	for _, forbidden := range []string{"'user.create'", "'user.read'", "'role.read'", "'catalog.write'", "'catalog.publish'"} {
		if strings.Contains(sqlText, forbidden) {
			t.Errorf("收银员角色不得授予管理权限：%q", forbidden)
		}
	}
}

// TestBuiltInStoreAdminRoleMigrationSeedsPOSGrantsWithoutAdmin 验证内置店长角色迁移授予 POS 权限，但不包含平台管理权限。
func TestBuiltInStoreAdminRoleMigrationSeedsPOSGrantsWithoutAdmin(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00015_store_admin_role.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"'store_admin'", "'门店管理员'", "'assigned_stores'",
		"'catalog.read'", "'order.create'", "'order.confirm'",
		"'payment.cash.create'", "'shift.open'", "'shift.read'",
		"'dining.read'", "'dining.session.open'",
		"-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("内置门店管理员角色迁移缺少：%q", required)
		}
	}
	for _, forbidden := range []string{"'user.create'", "'user.read'", "'role.read'", "'role.create'", "'role.permission.assign'", "'catalog.write'", "'catalog.publish'"} {
		if strings.Contains(sqlText, forbidden) {
			t.Errorf("门店管理员角色默认不得授予管理权限：%q", forbidden)
		}
	}
}

// TestDiningServiceModeMigrationAllowsPackedTableOrders 验证用餐服务方式迁移允许打包等桌台订单模式。
func TestDiningServiceModeMigrationAllowsPackedTableOrders(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00019_dining_service_mode.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"service_mode VARCHAR(16) NOT NULL DEFAULT 'dine_in'",
		"chk_dining_sessions_service_mode",
		"order_type = 'takeaway' AND fulfillment_type = 'takeaway'",
		"'dining.manage'", "'store_admin'",
		"DROP COLUMN service_mode",
		"-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("桌台模式迁移缺少：%q", required)
		}
	}
}

// TestShiftCashManageMigrationGrantsBuiltInRoles 验证班次现金管理迁移为内置角色授予相应权限。
func TestShiftCashManageMigrationGrantsBuiltInRoles(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00018_shift_cash_manage.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"'cash.manage'", "'cashier'", "'store_admin'", "'super_admin'",
		"-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("班次现金流水权限迁移缺少：%q", required)
		}
	}
}

// TestStoreSettingsMigrationAddsHoursDefaultDrawerAndPermissions 验证门店设置迁移补充营业时段、默认钱箱和相关权限。
func TestStoreSettingsMigrationAddsHoursDefaultDrawerAndPermissions(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00016_store_settings.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"business_hours_start", "business_hours_end", "is_default",
		"'store.read'", "'store.update'", "'store.disable'",
		"'cash_drawer.create'", "'cash_drawer.update'", "'cash_drawer.disable'",
		"-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("门店设置迁移缺少：%q", required)
		}
	}
}

// TestDefaultCashDrawerMigrationBackfillsStoresWithoutDrawers 验证默认钱箱迁移会为尚无钱箱的门店补建记录。
func TestDefaultCashDrawerMigrationBackfillsStoresWithoutDrawers(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00017_default_cash_drawer.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{"默认钱箱", "'D01'", "is_default", "FROM stores s", "-- +goose Down"} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("默认钱箱迁移缺少：%q", required)
		}
	}
}

// TestCatalogManageGrantsMigrationSeedsStoreAdminAndSuperAdmin 验证目录管理授权迁移为店长和超级管理员写入权限。
func TestCatalogManageGrantsMigrationSeedsStoreAdminAndSuperAdmin(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00021_catalog_manage_grants.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"'catalog.write'", "'catalog.publish'", "'store_admin'", "'super_admin'",
		"-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("商品管理权限迁移缺少：%q", required)
		}
	}
	if strings.Contains(sqlText, "'cashier'") {
		t.Error("收银员角色不得被授予 catalog.write 或 catalog.publish")
	}
}

// TestDesktopMenuSeedsMigrationBackfillsRoleMenus 验证桌面菜单种子迁移会回填角色菜单关系。
func TestDesktopMenuSeedsMigrationBackfillsRoleMenus(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00022_desktop_menu_seeds.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"'menu.pos'", "'menu.tables'", "'menu.catalog'", "'menu.users'", "'menu.roles'",
		"'menu.shifts'", "'menu.settings'", "'menu.restaurants'", "'menu.org'",
		"'order.read'", "'dining.read'", "'catalog.read'", "'user.read'", "'role.read'",
		"'shift.read'", "'store.read'",
		"menu_type", "INSERT INTO role_menus", "JOIN permissions p", "-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("桌面菜单迁移缺少：%q", required)
		}
	}
	if strings.Contains(sqlText, "'restaurant.read'") {
		t.Error("餐厅菜单不得绑定不存在的 restaurant.read 权限码")
	}
	if strings.Contains(sqlText, ", type,") || strings.Contains(sqlText, "type = VALUES(type)") {
		t.Error("menus 表字段是 menu_type，迁移不得使用 type 列名")
	}
}

// TestMenuAudienceMigrationSeedsPlatformCatalog 验证菜单受众迁移写入平台目录相关种子数据。
func TestMenuAudienceMigrationSeedsPlatformCatalog(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00023_menu_audience_and_catalog.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"ADD COLUMN audience", "'platform'", "'tenant'", "'all'",
		"'menu.menus'", "'menus'", "'menu.restaurants'", "'menu.pos'",
		"-- +goose Down", "DROP COLUMN audience",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("菜单受众迁移缺少：%q", required)
		}
	}
}

// TestDepartmentMigrationSeedsOrgDepartmentsAndGrants 验证部门迁移创建部门表、用户部门字段及相应权限菜单，且不误用 type 列名。
func TestDepartmentMigrationSeedsOrgDepartmentsAndGrants(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00024_departments.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"CREATE TABLE departments", "parent_id", "uk_departments_tenant_code",
		"ADD COLUMN department_id", "fk_users_department",
		"'department.read'", "'department.create'", "'department.update'", "'department.disable'",
		"'super_admin'", "'store_admin'",
		"'menu.departments'", "'departments'", "menu_type", "'all'",
		"INSERT INTO role_menus", "JOIN permissions p", "-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("部门迁移缺少：%q", required)
		}
	}
	if strings.Contains(sqlText, ", type,") || strings.Contains(sqlText, "type = VALUES(type)") {
		t.Error("menus 表字段是 menu_type，迁移不得使用 type 列名")
	}
}

// TestDictionaryMigrationSeedsTypesItemsAndGrants 验证数据字典迁移创建类型与字典项表，并写入权限菜单。
func TestDictionaryMigrationSeedsTypesItemsAndGrants(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00025_dictionaries.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"CREATE TABLE dictionary_types", "CREATE TABLE dictionary_items",
		"uk_dictionary_types_tenant_code", "uk_dictionary_items_tenant_type_code",
		"'dictionary.read'", "'dictionary.create'", "'dictionary.update'", "'dictionary.disable'",
		"'super_admin'", "'store_admin'",
		"'menu.dictionaries'", "'dictionaries'", "menu_type", "'all'",
		"INSERT INTO role_menus", "JOIN permissions p", "-- +goose Down",
		"DROP TABLE dictionary_items", "DROP TABLE dictionary_types",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("数据字典迁移缺少：%q", required)
		}
	}
	if strings.Contains(sqlText, ", type,") || strings.Contains(sqlText, "type = VALUES(type)") {
		t.Error("menus 表字段是 menu_type，迁移不得使用 type 列名")
	}
}

// TestStorePricingRulesMigrationAddsFeeColumnsAndOrderFormula 验证计价规则迁移写入门店费用字段，并把打包费纳入原订单金额公式。
func TestStorePricingRulesMigrationAddsFeeColumnsAndOrderFormula(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00026_store_pricing_rules.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"service_charge_rate_basis_points", "packaging_fee_amount", "rounding_mode", "refund_approval_required",
		"chk_stores_rounding_mode", "chk_stores_service_charge_rate", "chk_stores_packaging_fee",
		"ALTER TABLE orders", "packaging_fee_amount",
		"total_amount = subtotal_amount - discount_amount + service_charge_amount + packaging_fee_amount + tax_amount + rounding_amount",
		"-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("计价规则迁移缺少：%q", required)
		}
	}
}

// TestOrderHistoryMenuMigrationSeedsTenantPage 验证历史订单菜单复用 order.read，并且只给租户。
func TestOrderHistoryMenuMigrationSeedsTenantPage(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00028_order_history_menu.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"'menu.orders'", "'历史订单'", "'orders'", "'scroll-text'", "'order.read'",
		"'tenant'", "menu_type", "INSERT INTO role_menus", "JOIN permissions p", "-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("历史订单菜单迁移缺少：%q", required)
		}
	}
	if strings.Contains(sqlText, "INSERT INTO permissions") {
		t.Error("历史订单页不得新增权限")
	}
	if strings.Contains(sqlText, ", type,") || strings.Contains(sqlText, "type = VALUES(type)") {
		t.Error("menus 表字段是 menu_type，迁移不得使用 type 列名")
	}
}

// TestCatalogUnitsComboItemsStockMigration 验证商品重构迁移包含单位、套餐独立价、固定打包明细与门店库存。
func TestCatalogUnitsComboItemsStockMigration(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00029_catalog_units_combo_items_stock.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"ALTER TABLE catalog_products", "unit_name",
		"ALTER TABLE catalog_combos", "price_amount", "chk_catalog_combos_price_nonnegative",
		"CREATE TABLE catalog_combo_items", "uk_catalog_combo_items_combo_sku", "chk_catalog_combo_items_quantity",
		"CREATE TABLE catalog_sku_stocks", "uk_catalog_sku_stocks_store_sku", "track_stock", "stock_qty", "warn_qty",
		"CREATE TABLE catalog_stock_movements", "movement_type", "before_qty", "after_qty",
		"is_default = 1", "-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("商品重构迁移缺少：%q", required)
		}
	}
	if strings.Contains(sqlText, "INSERT INTO permissions") {
		t.Error("商品重构迁移不得新增权限，库存维护复用 catalog.write")
	}
}

func TestCatalogUnitMasterDataMigration(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00030_catalog_unit_master_data.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"CREATE TABLE catalog_units", "uk_catalog_units_tenant_name",
		"ALTER TABLE catalog_products", "unit_id",
		"ALTER TABLE catalog_skus", "quantity_value",
		"INSERT INTO catalog_units", "-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("单位主数据迁移缺少：%q", required)
		}
	}
	if strings.Contains(sqlText, "INSERT INTO permissions") {
		t.Error("单位主数据迁移不得新增权限，单位维护复用 catalog.write")
	}
}

func TestWechatPayMigration(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00034_wechat_pay.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"CREATE TABLE tenant_pay_configs", "uk_tenant_pay_configs_tenant", "api_v3_key_enc", "private_key_path",
		"ALTER TABLE payment_attempts", "out_trade_no", "uk_payment_attempts_out_trade_no", "prepay_id", "external_transaction_id", "payer_openid", "amount_cents", "notify_digest",
		"'closed'", "wechat_jsapi",
		"ALTER TABLE payment_intents", "ALTER TABLE payment_transactions",
		"-- +goose Down", "DROP TABLE tenant_pay_configs",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("微信支付迁移缺少：%q", required)
		}
	}
	if strings.Contains(sqlText, "INSERT INTO permissions") {
		t.Error("微信支付迁移不得新增权限，支付配置维护权限在接口层单独定义")
	}
}

func TestDiningTableQRManagementMigration(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00033_dining_table_qr_management.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"ALTER TABLE dining_tables", "qr_status", "qr_scan_count", "qr_last_scanned_at",
		"chk_dining_tables_qr_status", "chk_dining_tables_qr_scan_count",
		"-- +goose Down", "DROP COLUMN qr_status",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("桌码管理迁移缺少：%q", required)
		}
	}
}

func TestPayConfigPermissionMigration(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00035_pay_config_permission.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"INSERT INTO permissions", "payment.config.manage",
		"INSERT INTO role_permissions", "store_admin", "super_admin",
		"-- +goose Down", "DELETE FROM permissions",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("支付配置权限迁移缺少：%q", required)
		}
	}
}

func TestWechatActorChecksMigration(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00036_wechat_actor_checks.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"chk_payment_intents_create_actor", "chk_payment_transactions_cashier_actor", "chk_audit_events_actor",
		"channel = 'wechat_jsapi'", "payment.wechat.succeeded", "payment.wechat.anomaly",
		"-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("微信渠道 actor 约束迁移缺少：%q", required)
		}
	}
}

func TestDiningGuestSessionActorMigration(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00041_dining_guest_session_actor.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"chk_dining_sessions_open_actor", "chk_dining_sessions_close_fields",
		"opened_by IS NULL AND platform_opened_by IS NULL",
		"closed_by IS NULL AND platform_closed_by IS NULL",
		"-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("顾客会话 actor 约束迁移缺少：%q", required)
		}
	}
}

func TestOrderGuestActorMigration(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00042_order_guest_actor.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"chk_orders_create_actor", "chk_order_items_create_actor", "chk_order_events_actor",
		"created_by IS NULL AND platform_created_by IS NULL",
		"actor_user_id IS NULL AND platform_actor_id IS NULL",
		"-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("顾客订单 actor 约束迁移缺少：%q", required)
		}
	}
}

func TestStorePrintersMigration(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00037_store_printers.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"store_printers", "store_print_settings", "uk_store_printers_tenant_sn",
		"'receipt', 'kitchen', 'label'", "printer.read", "printer.manage",
		"menu.printers", "'printers'", "-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("门店打印机迁移缺少：%q", required)
		}
	}
}

func TestOrderRefundsMigration(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00044_order_refunds.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"CREATE TABLE refund_items (", "CREATE TABLE payment_refunds (",
		"uk_payment_refunds_out_refund_no", "'processing'", "-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("订单退款迁移缺少：%q", required)
		}
	}
}

func TestQuickCollectMicropayMigration(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00045_quick_collect_micropay.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"menu_publication_id CHAR(26) NULL", "wx_api_v2_key_enc", "-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("快速收银迁移缺少：%q", required)
		}
	}
}

func TestPayConfigPublicKeyMigration(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00043_pay_config_public_key.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"tenant_pay_configs", "wx_pay_public_key_id", "wx_pay_public_key_path", "-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("支付配置公钥迁移缺少：%q", required)
		}
	}
}

func TestPayConfigMenuMigration(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00040_pay_config_menu.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"01JMENU0000000000000000120", "menu.pay_config", "支付配置", "'pay-config'", "'wallet'",
		"payment.config.manage", "'tenant'", "role_menus", "-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("支付配置菜单迁移缺少：%q", required)
		}
	}
}

func TestPrinterMenuAudienceFixMigration(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00039_printer_menu_audience_fix.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"01JMENU0000000000000000110", "menu.printers", "'tenant'",
		"01JMENU0000000000000000090", "menu.menus", "'platform'",
		"role_menus", "-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("打印机菜单受众修复迁移缺少：%q", required)
		}
	}
}

func TestPrinterPermissionDelegatesMigration(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00038_printer_permission_delegates.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	for _, required := range []string{
		"role.permission.assign", "printer.read", "printer.manage",
		"role_permissions", "role_menus", "-- +goose Down",
	} {
		if !strings.Contains(sqlText, required) {
			t.Errorf("打印机权限补授迁移缺少：%q", required)
		}
	}
}

// TestOpenRequiresDSN 验证 Open 在 DSN 为空时返回错误。
func TestOpenRequiresDSN(t *testing.T) {
	if _, err := Open(context.Background(), ""); err == nil {
		t.Fatal("测试未通过")
	}
}

// TestRunRejectsUnknownCommand 验证 Run 拒绝未知的迁移命令。
func TestRunRejectsUnknownCommand(t *testing.T) {
	if err := Run(context.Background(), nil, "drop-everything"); err == nil {
		t.Fatal("测试未通过")
	}
}
