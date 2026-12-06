package finance

import (
	"context"
	"strings"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

// fakeWechatPayRepository 在 fakeRepository 之上补齐微信支付落单仓储能力。
type fakeWechatPayRepository struct {
	*fakeRepository
	prepared           *model.PreparedWechatPayment
	replay             *model.WechatJsapiPaymentResult
	prepareErr         error
	command            model.WechatJsapiPaymentCommand
	failedAttemptID    string
	completedAttemptID string
	pendings           []model.PendingWechatAttempt
	closedAttemptID    string
}

// PrepareWechatJsapiPayment 测试仓储：按预设返回落单结果、重放结果或错误。
func (r *fakeWechatPayRepository) PrepareWechatJsapiPayment(_ context.Context, command model.WechatJsapiPaymentCommand) (*model.PreparedWechatPayment, *model.WechatJsapiPaymentResult, error) {
	r.command = command
	if r.prepareErr != nil {
		return nil, nil, r.prepareErr
	}
	if r.replay != nil {
		return nil, r.replay, nil
	}
	return r.prepared, nil, nil
}

// CompleteWechatJsapiPrepay 测试仓储：记录完成的 attempt。
func (r *fakeWechatPayRepository) CompleteWechatJsapiPrepay(_ context.Context, _, _, attemptID, _ string, _ model.WechatJsapiPaymentResult) error {
	r.completedAttemptID = attemptID
	return nil
}

// FailWechatJsapiPayment 测试仓储：记录置失败的 attempt。
func (r *fakeWechatPayRepository) FailWechatJsapiPayment(_ context.Context, _, attemptID, _ string) error {
	r.failedAttemptID = attemptID
	return nil
}

// SettleWechatPayment 测试仓储：返回预设结算结果。
func (r *fakeWechatPayRepository) SettleWechatPayment(_ context.Context, _ model.WechatSettleCommand) (string, error) {
	return model.WechatSettleSettled, nil
}

// ListPendingWechatAttempts 测试仓储：返回预设未决尝试。
func (r *fakeWechatPayRepository) ListPendingWechatAttempts(context.Context, time.Time, int) ([]model.PendingWechatAttempt, error) {
	return r.pendings, nil
}

// CloseWechatAttempt 测试仓储：记录被关单的 attempt。
func (r *fakeWechatPayRepository) CloseWechatAttempt(_ context.Context, _, attemptID, _ string) error {
	r.closedAttemptID = attemptID
	return nil
}

func newWechatPayService(t *testing.T, repo *fakeWechatPayRepository) *Service {
	t.Helper()
	service, err := NewService(repo, &fakeAuthorization{})
	if err != nil {
		t.Fatal(err)
	}
	return service
}

func jsapiInput() CreateWechatJsapiPaymentInput {
	return CreateWechatJsapiPaymentInput{TenantID: "tenant-1", StoreID: "store-1", OrderID: "order-1", OpenID: "openid-1", RequestID: "req-1"}
}

// TestCreateWechatJsapiPaymentValidation 验证公开下单的入参校验。
func TestCreateWechatJsapiPaymentValidation(t *testing.T) {
	service := newWechatPayService(t, &fakeWechatPayRepository{fakeRepository: &fakeRepository{}})
	ctx := context.Background()
	for _, in := range []CreateWechatJsapiPaymentInput{
		{TenantID: "", StoreID: "store-1", OrderID: "order-1", OpenID: "openid-1", RequestID: "req-1"},
		{TenantID: "tenant-1", StoreID: "store-1", OrderID: "order-1", OpenID: "", RequestID: "req-1"},
		{TenantID: "tenant-1", StoreID: "store-1", OrderID: "order-1", OpenID: "openid-1", RequestID: ""},
	} {
		if _, err := service.CreateWechatJsapiPayment(ctx, in); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
			t.Fatalf("入参 %+v 应返回参数错误，实际：%v", in, err)
		}
	}
}

// TestCreateWechatJsapiPaymentReplay 验证幂等重放直接返回已保存的下单结果，不再调微信。
func TestCreateWechatJsapiPaymentReplay(t *testing.T) {
	stored := &model.WechatJsapiPaymentResult{PaymentIntentID: "intent-1", PaymentAttemptID: "attempt-1", OutTradeNo: "NPabc", Amount: 8800, PaySign: "sign"}
	repo := &fakeWechatPayRepository{fakeRepository: &fakeRepository{}, replay: stored}
	service := newWechatPayService(t, repo)
	result, err := service.CreateWechatJsapiPayment(context.Background(), jsapiInput())
	if err != nil {
		t.Fatal(err)
	}
	if !result.Idempotent || result.PaymentIntentID != "intent-1" || result.Amount != 8800 {
		t.Fatalf("重放结果不正确：%+v", result)
	}
	if repo.command.RequestSHA256 == "" || !strings.HasPrefix(repo.command.OutTradeNo, "NP") || len(repo.command.OutTradeNo) > 32 {
		t.Fatalf("落单命令不合法：%+v", repo.command)
	}
	if repo.failedAttemptID != "" || repo.completedAttemptID != "" {
		t.Fatal("重放路径不应再走完成/失败阶段")
	}
}

// TestCreateWechatJsapiPaymentPrepareConflict 验证落单阶段的业务冲突原样透传。
func TestCreateWechatJsapiPaymentPrepareConflict(t *testing.T) {
	repo := &fakeWechatPayRepository{fakeRepository: &fakeRepository{}, prepareErr: gerror.NewCode(consts.CodeConflict, "订单当前不可支付")}
	service := newWechatPayService(t, repo)
	if _, err := service.CreateWechatJsapiPayment(context.Background(), jsapiInput()); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("应透传冲突错误，实际：%v", err)
	}
}

// TestCreateWechatJsapiPaymentClientFailureMarksAttemptFailed 验证落单成功但
// 客户端阶段失败时，attempt 被置失败以便同幂等键重试（本用例因未接支付配置仓储而失败）。
func TestCreateWechatJsapiPaymentClientFailureMarksAttemptFailed(t *testing.T) {
	repo := &fakeWechatPayRepository{fakeRepository: &fakeRepository{}, prepared: &model.PreparedWechatPayment{IntentID: "intent-1", AttemptID: "attempt-1", OutTradeNo: "NPxyz", Amount: 100}}
	service := newWechatPayService(t, repo)
	if _, err := service.CreateWechatJsapiPayment(context.Background(), jsapiInput()); err == nil {
		t.Fatal("未接支付配置仓储时应返回错误")
	}
	if repo.failedAttemptID != "attempt-1" {
		t.Fatalf("失败时应标记 attempt 置失败，实际：%q", repo.failedAttemptID)
	}
}
