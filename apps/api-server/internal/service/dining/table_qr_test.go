package dining

import (
	"context"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

// TestTableQRStatusResetAndResolve 验证桌码启停、重置与公开解析：
// 停用后解析失败、重置后旧 token 失效且统计清零、新 token 解析累计扫码次数。
func TestTableQRStatusResetAndResolve(t *testing.T) {
	s, _, repo := newTestService(t)
	ctx := context.Background()
	repo.tables = []model.DiningTable{{ID: "table-1", TenantID: "tenant-1", StoreID: "store-1", Name: "A03", Status: model.DiningStatusActive, QrStatus: model.DiningStatusActive, QrToken: "old-token"}}

	resolved, err := s.ResolveTable(ctx, "old-token")
	if err != nil || resolved.Table == nil || resolved.Table.ID != "table-1" || repo.tables[0].QrScanCount != 1 || repo.tables[0].QrLastScannedAt == nil {
		t.Fatalf("首次解析应成功并累计扫码：resolved=%+v err=%v table=%+v", resolved, err, repo.tables[0])
	}

	updated, err := s.SetTableQRStatus(ctx, actor(), "store-1", "table-1", model.DiningStatusDisabled, "req-1")
	if err != nil || updated.QrStatus != model.DiningStatusDisabled {
		t.Fatalf("停用桌码失败：updated=%+v err=%v", updated, err)
	}
	if _, err := s.ResolveTable(ctx, "old-token"); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("桌码停用后解析应返回未找到，实际：%v", err)
	}

	reset, err := s.ResetTableQR(ctx, actor(), "store-1", "table-1", "req-2")
	if err != nil || reset.QrToken == "" || reset.QrToken == "old-token" || reset.QrScanCount != 0 {
		t.Fatalf("重置桌码失败：reset=%+v err=%v", reset, err)
	}
	if _, err := s.ResolveTable(ctx, "old-token"); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("重置后旧 token 应失效，实际：%v", err)
	}
	// 桌码仍是停用状态：先启用再解析新 token。
	if _, err := s.SetTableQRStatus(ctx, actor(), "store-1", "table-1", model.DiningStatusActive, "req-3"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ResolveTable(ctx, reset.QrToken); err != nil || repo.tables[0].QrScanCount != 1 {
		t.Fatalf("新 token 解析应成功并重新累计：err=%v table=%+v", err, repo.tables[0])
	}
}

// TestResolveTableRateLimit 验证公开解析的限流：无请求上下文时按来源窗口计数，
// 达到每分钟上限（IP 与 token 两道闸取先到者）后返回请求过频。
func TestResolveTableRateLimit(t *testing.T) {
	s, _, repo := newTestService(t)
	ctx := context.Background()
	repo.tables = []model.DiningTable{{ID: "table-1", TenantID: "tenant-1", StoreID: "store-1", Status: model.DiningStatusActive, QrStatus: model.DiningStatusActive, QrToken: "hot-token"}}
	for i := 0; i < resolvePerIPLimit; i++ {
		if _, err := s.ResolveTable(ctx, "hot-token"); err != nil {
			t.Fatalf("第 %d 次解析不应失败：%v", i+1, err)
		}
	}
	if _, err := s.ResolveTable(ctx, "hot-token"); gerror.Code(err).Code() != consts.CodeTooManyRequests.Code() {
		t.Fatalf("超过限流上限应返回请求过频，实际：%v", err)
	}
}
