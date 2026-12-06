package finance

import (
	"context"
	"strings"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/jsapi"
)

// WechatPayRepository 是微信支付落单的可选仓储能力，由 MySQL 仓储实现。
type WechatPayRepository interface {
	// PrepareWechatJsapiPayment 在事务内完成幂等占用、订单应付校验与 intent/attempt 落单；
	// 幂等重放时第二个返回值为已保存的下单结果。
	PrepareWechatJsapiPayment(context.Context, model.WechatJsapiPaymentCommand) (*model.PreparedWechatPayment, *model.WechatJsapiPaymentResult, error)
	// CompleteWechatJsapiPrepay 回填 prepay_id 并把幂等记录置为完成（保存下单结果）。
	CompleteWechatJsapiPrepay(context.Context, string, string, string, string, model.WechatJsapiPaymentResult) error
	// FailWechatJsapiPayment 把 attempt 置失败并释放幂等占用，允许同幂等键重试。
	FailWechatJsapiPayment(context.Context, string, string, string) error
	// SettleWechatPayment 在事务内完成支付成功通知的入账（或异常审计），返回结算结果。
	SettleWechatPayment(context.Context, model.WechatSettleCommand) (string, error)
	// ListPendingWechatAttempts 列出 started_at 早于 before 的未决微信支付尝试（查单补偿用）。
	ListPendingWechatAttempts(context.Context, time.Time, int) ([]model.PendingWechatAttempt, error)
	// CloseWechatAttempt 把仍未决的 attempt 置 closed 并把其 intent 置 canceled。
	CloseWechatAttempt(context.Context, string, string, string) error
}

// wechatPayments 返回微信支付仓储，未启用时返回内部错误。
func (s *Service) wechatPayments() (WechatPayRepository, error) {
	repo, ok := s.repository.(WechatPayRepository)
	if !ok || repo == nil {
		return nil, fail(consts.CodeInternal, "微信支付仓储未启用")
	}
	return repo, nil
}

// CreateWechatJsapiPaymentInput 是公开下单接口的入参。租户与门店来自路径，
// 不要求登录态；金额不由入参提供，一律取订单应付。
type CreateWechatJsapiPaymentInput struct {
	TenantID  string
	StoreID   string
	OrderID   string
	OpenID    string
	RequestID string
}

// CreateWechatJsapiPayment 为小程序订单创建微信 JSAPI 支付：先落 intent/attempt
// （幂等 + 服务端计算应付金额），再调微信预下单，最后回填 prepay_id 并完成幂等记录。
// 微信调用失败时 attempt 置失败、幂等占用释放，同一幂等键可重试。
func (s *Service) CreateWechatJsapiPayment(ctx context.Context, in CreateWechatJsapiPaymentInput) (model.WechatJsapiPaymentResult, error) {
	in.TenantID, in.StoreID, in.OrderID = strings.TrimSpace(in.TenantID), strings.TrimSpace(in.StoreID), strings.TrimSpace(in.OrderID)
	in.OpenID, in.RequestID = strings.TrimSpace(in.OpenID), strings.TrimSpace(in.RequestID)
	if !validID(in.TenantID) || !validID(in.StoreID) || !validID(in.OrderID) || in.OpenID == "" || len(in.OpenID) > 128 || !validRequestID(in.RequestID) {
		return model.WechatJsapiPaymentResult{}, fail(consts.CodeInvalidRequest, "tenantId、storeId、orderId、openid 或幂等键无效")
	}
	repo, err := s.wechatPayments()
	if err != nil {
		return model.WechatJsapiPaymentResult{}, err
	}
	digest, err := hashCanonical(struct {
		TenantID string `json:"tenantId"`
		StoreID  string `json:"storeId"`
		OrderID  string `json:"orderId"`
		OpenID   string `json:"openid"`
	}{in.TenantID, in.StoreID, in.OrderID, in.OpenID})
	if err != nil {
		return model.WechatJsapiPaymentResult{}, err
	}
	command := model.WechatJsapiPaymentCommand{
		TenantID: in.TenantID, StoreID: in.StoreID, OrderID: in.OrderID, OpenID: in.OpenID,
		IntentID: s.newID(), AttemptID: s.newID(), OutTradeNo: "NP" + s.newID(),
		RequestID: in.RequestID, RequestSHA256: digest, RequestedAt: s.now().UTC(),
	}
	prepared, replay, err := repo.PrepareWechatJsapiPayment(ctx, command)
	if err != nil {
		return model.WechatJsapiPaymentResult{}, preserveCode(err, "准备微信支付")
	}
	if replay != nil {
		return *replay, nil
	}
	result, prepayID, err := s.callWechatJsapiPrepay(ctx, in.TenantID, in.OpenID, *prepared)
	if err != nil {
		_ = repo.FailWechatJsapiPayment(ctx, in.TenantID, prepared.AttemptID, truncateText(err.Error(), 500))
		return model.WechatJsapiPaymentResult{}, err
	}
	result.PaymentIntentID = prepared.IntentID
	result.PaymentAttemptID = prepared.AttemptID
	result.OutTradeNo = prepared.OutTradeNo
	result.Amount = prepared.Amount
	if err := repo.CompleteWechatJsapiPrepay(ctx, in.TenantID, in.StoreID, prepared.AttemptID, prepayID, result); err != nil {
		return model.WechatJsapiPaymentResult{}, preserveCode(err, "完成微信支付下单")
	}
	return result, nil
}

// callWechatJsapiPrepay 调微信 JSAPI 预下单，返回调起支付参数与 prepay_id。
func (s *Service) callWechatJsapiPrepay(ctx context.Context, tenantID, openID string, prepared model.PreparedWechatPayment) (model.WechatJsapiPaymentResult, string, error) {
	client, record, err := s.wechatClient(ctx, tenantID)
	if err != nil {
		return model.WechatJsapiPaymentResult{}, "", err
	}
	notifyURL := record.NotifyBaseURL + "/api/v1/pay/wechat/notify/" + tenantID
	expire := s.now().Add(30 * time.Minute)
	svc := jsapi.JsapiApiService{Client: client}
	resp, _, err := svc.PrepayWithRequestPayment(ctx, jsapi.PrepayRequest{
		Appid:       core.String(record.WxAppID),
		Mchid:       core.String(record.WxMchID),
		Description: core.String("Nova POS 订单支付"),
		OutTradeNo:  core.String(prepared.OutTradeNo),
		TimeExpire:  &expire,
		NotifyUrl:   core.String(notifyURL),
		Amount:      &jsapi.Amount{Total: core.Int64(prepared.Amount), Currency: core.String("CNY")},
		Payer:       &jsapi.Payer{Openid: core.String(openID)},
	})
	if err != nil {
		return model.WechatJsapiPaymentResult{}, "", preserveCode(err, "微信预下单失败")
	}
	return model.WechatJsapiPaymentResult{
		AppID:     derefString(resp.Appid),
		TimeStamp: derefString(resp.TimeStamp),
		NonceStr:  derefString(resp.NonceStr),
		Package:   derefString(resp.Package),
		SignType:  derefString(resp.SignType),
		PaySign:   derefString(resp.PaySign),
	}, derefString(resp.PrepayId), nil
}

// derefString 安全解引用字符串指针，空指针返回空串。
func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// truncateText 按字符截断文本到上限（失败原因列宽 500），避免截断多字节字符。
func truncateText(value string, max int) string {
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return string(runes[:max])
}
