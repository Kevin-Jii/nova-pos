package migration

import (
	"context"
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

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
			t.Errorf("missing table %s", table)
		}
	}
	if !strings.Contains(sqlText, "-- +goose Down") {
		t.Error("migration has no rollback section")
	}
}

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
			t.Errorf("missing catalog table %s", table)
		}
	}
	for _, moneyColumn := range []string{"price_amount BIGINT", "cost_amount BIGINT", "price_delta_amount BIGINT"} {
		if !strings.Contains(sqlText, moneyColumn) {
			t.Errorf("money column must use BIGINT: %s", moneyColumn)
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
			t.Errorf("missing catalog invariant %q", required)
		}
	}

	upAndDown := strings.Split(sqlText, "-- +goose Down")
	if len(upAndDown) != 2 {
		t.Fatal("catalog migration must have one down section")
	}
	dropPattern := regexp.MustCompile(`DROP TABLE IF EXISTS ([a-z_]+);`)
	matches := dropPattern.FindAllStringSubmatch(upAndDown[1], -1)
	if len(matches) != len(tables) {
		t.Fatalf("down section drops %d catalog tables, want %d", len(matches), len(tables))
	}
	for index, match := range matches {
		want := tables[len(tables)-1-index]
		if match[1] != want {
			t.Errorf("down drop %d = %s, want dependency-reverse %s", index, match[1], want)
		}
	}
}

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
			t.Errorf("missing dining/ordering table %s", table)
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
			t.Errorf("missing dining/ordering invariant %q", required)
		}
	}

	upAndDown := strings.Split(sqlText, "-- +goose Down")
	if len(upAndDown) != 2 {
		t.Fatal("dining/ordering migration must have one down section")
	}
	dropPattern := regexp.MustCompile(`DROP TABLE IF EXISTS ([a-z_]+);`)
	matches := dropPattern.FindAllStringSubmatch(upAndDown[1], -1)
	if len(matches) != len(tables) {
		t.Fatalf("down section drops %d dining/ordering tables, want %d", len(matches), len(tables))
	}
	for index, match := range matches {
		want := tables[len(tables)-1-index]
		if match[1] != want {
			t.Errorf("down drop %d = %s, want dependency-reverse %s", index, match[1], want)
		}
	}
}

func TestCashFinanceMigrationContainsRequiredInvariants(t *testing.T) {
	content, err := fs.ReadFile(Files, "sql/00005_cash_finance.sql")
	if err != nil {
		t.Fatal(err)
	}
	sqlText := string(content)
	tables := []string{"cash_drawers", "shifts", "payment_intents", "payment_attempts", "payment_transactions", "refunds", "refund_transactions", "cash_movements"}
	for _, table := range tables {
		if !strings.Contains(sqlText, "CREATE TABLE "+table+" (") {
			t.Errorf("missing cash finance table %s", table)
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
			t.Errorf("missing cash finance invariant %q", required)
		}
	}
	upAndDown := strings.Split(sqlText, "-- +goose Down")
	if len(upAndDown) != 2 {
		t.Fatal("cash finance migration must have one down section")
	}
	dropPattern := regexp.MustCompile(`DROP TABLE IF EXISTS ([a-z_]+);`)
	matches := dropPattern.FindAllStringSubmatch(upAndDown[1], -1)
	if len(matches) != len(tables) {
		t.Fatalf("down section drops %d cash finance tables, want %d", len(matches), len(tables))
	}
	for index, match := range matches {
		want := tables[len(tables)-1-index]
		if match[1] != want {
			t.Errorf("down drop %d = %s, want dependency-reverse %s", index, match[1], want)
		}
	}
}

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
			t.Errorf("missing user management migration invariant %q", required)
		}
	}
}

func TestEmbeddedMigrationSequence(t *testing.T) {
	entries, err := fs.Glob(Files, "sql/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"sql/00001_identity.sql", "sql/00002_auth_sessions.sql", "sql/00003_catalog.sql", "sql/00004_dining_ordering.sql", "sql/00005_cash_finance.sql", "sql/00006_user_management.sql"}
	if strings.Join(entries, ",") != strings.Join(want, ",") {
		t.Fatalf("embedded migrations = %v, want %v", entries, want)
	}
}

func TestOpenRequiresDSN(t *testing.T) {
	if _, err := Open(context.Background(), ""); err == nil {
		t.Fatal("empty DSN must be rejected")
	}
}

func TestRunRejectsUnknownCommand(t *testing.T) {
	if err := Run(context.Background(), nil, "drop-everything"); err == nil {
		t.Fatal("unknown command must be rejected")
	}
}
