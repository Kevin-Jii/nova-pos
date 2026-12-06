package finance

import (
	"context"
	"testing"
	"time"

	"api-server/internal/model"
)

// TestRunWechatPayReconcileToleratesAttemptErrors 验证查单补偿的容错语义：
// 无未决尝试时直接完成；单笔处理失败（本用例因未接支付配置仓储无法建客户端）
// 只记日志、不中断整轮、不误关单，留待下一轮重试。
func TestRunWechatPayReconcileToleratesAttemptErrors(t *testing.T) {
	ctx := context.Background()
	empty := newWechatPayService(t, &fakeWechatPayRepository{fakeRepository: &fakeRepository{}})
	if err := empty.RunWechatPayReconcile(ctx); err != nil {
		t.Fatalf("无未决尝试应成功完成：%v", err)
	}
	repo := &fakeWechatPayRepository{fakeRepository: &fakeRepository{}, pendings: []model.PendingWechatAttempt{
		{AttemptID: "attempt-1", TenantID: "tenant-1", StoreID: "store-1", IntentID: "intent-1", OutTradeNo: "NPxyz", Amount: 100, StartedAt: time.Now().Add(-time.Hour)},
	}}
	service := newWechatPayService(t, repo)
	if err := service.RunWechatPayReconcile(ctx); err != nil {
		t.Fatalf("单笔失败不应中断整轮：%v", err)
	}
	if repo.closedAttemptID != "" {
		t.Fatal("查单未成功前不应关单")
	}
}
