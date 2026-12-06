package finance

import (
	"context"
	"net/http"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

// fakeNotifyRepository 同时实现支付配置与微信支付仓储，配置固定为空。
type fakeNotifyRepository struct {
	*fakeRepository
}

// GetPayConfig 测试仓储：始终未配置。
func (*fakeNotifyRepository) GetPayConfig(context.Context, string) (*model.PayConfigRecord, error) {
	return nil, nil
}

// SavePayConfig 测试仓储：原样返回记录。
func (*fakeNotifyRepository) SavePayConfig(_ context.Context, _, _, _, _ string, record model.PayConfigRecord) (*model.PayConfigRecord, error) {
	out := record
	return &out, nil
}

// PrepareWechatJsapiPayment 测试仓储：占位实现。
func (*fakeNotifyRepository) PrepareWechatJsapiPayment(context.Context, model.WechatJsapiPaymentCommand) (*model.PreparedWechatPayment, *model.WechatJsapiPaymentResult, error) {
	return nil, nil, nil
}

// CompleteWechatJsapiPrepay 测试仓储：占位实现。
func (*fakeNotifyRepository) CompleteWechatJsapiPrepay(context.Context, string, string, string, string, model.WechatJsapiPaymentResult) error {
	return nil
}

// FailWechatJsapiPayment 测试仓储：占位实现。
func (*fakeNotifyRepository) FailWechatJsapiPayment(context.Context, string, string, string) error {
	return nil
}

// SettleWechatPayment 测试仓储：占位实现。
func (*fakeNotifyRepository) SettleWechatPayment(context.Context, model.WechatSettleCommand) (string, error) {
	return model.WechatSettleSettled, nil
}

// ListPendingWechatAttempts 测试仓储：占位实现。
func (*fakeNotifyRepository) ListPendingWechatAttempts(context.Context, time.Time, int) ([]model.PendingWechatAttempt, error) {
	return nil, nil
}

// CloseWechatAttempt 测试仓储：占位实现。
func (*fakeNotifyRepository) CloseWechatAttempt(context.Context, string, string, string) error {
	return nil
}

// TestHandleWechatPayNotifyGuards 验证通知处理的前置守卫：
// 租户参数无效返回参数错误，未配置支付的租户返回未找到（均在验签前短路）。
// 验签与结算的完整链路依赖真实平台证书与商户密钥，只能在联调环境验证。
func TestHandleWechatPayNotifyGuards(t *testing.T) {
	service, err := NewService(&fakeNotifyRepository{fakeRepository: &fakeRepository{}}, &fakeAuthorization{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := service.HandleWechatPayNotify(ctx, "", &http.Request{}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("空租户应返回参数错误，实际：%v", err)
	}
	if err := service.HandleWechatPayNotify(ctx, "tenant-1", &http.Request{}); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("未配置租户应返回未找到，实际：%v", err)
	}
}
