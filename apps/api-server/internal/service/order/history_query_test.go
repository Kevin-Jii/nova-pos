package order

import (
	"strings"
	"testing"
	"time"
)

// TestBuildOrderListQueryScopesTenantStoreAndBindsFilters 验证列表 SQL 的订单、收款和退款都按租户门店限定，筛选值只作为参数。
func TestBuildOrderListQueryScopesTenantStoreAndBindsFilters(t *testing.T) {
	held := false
	from := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	to := from.Add(24 * time.Hour)
	countSQL, listSQL, countArgs, listArgs := buildOrderListQuery("tenant-a", "store-a", ListOrdersQuery{
		OrderNoPrefix: "O' OR 1=1 --", CreatedFrom: &from, CreatedToExclusive: &to,
		Status: "draft", PaymentStatus: "paid", CashierID: "cashier-1", TableID: "table-1",
		Source: "pos", Incomplete: true, Held: &held, Page: 2, PageSize: 10,
	})
	for _, sql := range []string{countSQL, listSQL} {
		if strings.Contains(sql, "O' OR 1=1") || strings.Contains(sql, "tenant-a") || strings.Contains(sql, "cashier-1") {
			t.Fatalf("筛选值被拼进 SQL：%s", sql)
		}
		if !strings.Contains(sql, "o.tenant_id=?") || !strings.Contains(sql, "o.store_id=?") || !strings.Contains(sql, "payment_transactions") || !strings.Contains(sql, "refunds") {
			t.Fatalf("缺少租户门店条件：%s", sql)
		}
	}
	wantPrefix := []any{"tenant-a", "store-a", "tenant-a", "store-a", "tenant-a", "store-a"}
	if len(countArgs) < len(wantPrefix) {
		t.Fatalf("参数过短：%#v", countArgs)
	}
	for i, want := range wantPrefix {
		if countArgs[i] != want {
			t.Fatalf("范围参数[%d]=%v", i, countArgs[i])
		}
	}
	if countArgs[6] != `O' OR 1=1 --%` || listArgs[len(listArgs)-2] != 10 || listArgs[len(listArgs)-1] != 10 {
		t.Fatalf("绑定参数=%#v 列表=%#v", countArgs, listArgs)
	}
	if !strings.Contains(listSQL, "o.status IN ('draft','confirmed','preparing','ready')") || !strings.Contains(listSQL, "o.held=0") || !strings.Contains(paymentStatusSQL, "'refunded'") {
		t.Fatalf("固定筛选缺失：%s", listSQL)
	}
	_, otherSQL, otherArgs, _ := buildOrderListQuery("tenant-b", "store-b", ListOrdersQuery{Page: 1, PageSize: 20})
	if otherArgs[0] != "tenant-b" || otherArgs[4] != "tenant-b" || otherArgs[5] != "store-b" || strings.Contains(otherSQL, "tenant-a") {
		t.Fatalf("其他门店范围=%#v", otherArgs)
	}
}
