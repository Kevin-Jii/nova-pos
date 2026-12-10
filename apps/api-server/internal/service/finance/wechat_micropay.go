package finance

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/notify"

	"github.com/gogf/gf/v2/frame/g"
)

// MicropayRepository 是付款码收款的可选仓储能力，由 MySQL 仓储实现。
type MicropayRepository interface {
	// PrepareWechatMicropayPayment 在事务内完成订单应付校验与 intent/attempt 落单；
	// 同一订单已有处理中的付款码尝试时按冲突拒绝，避免重复扣款。
	PrepareWechatMicropayPayment(context.Context, model.WechatMicropayCommand) (*model.PreparedWechatPayment, error)
	// GetLatestMicropayAttempt 返回订单最近一笔付款码尝试，不存在时返回 nil。
	GetLatestMicropayAttempt(context.Context, string, string, string) (*model.MicropayAttemptState, error)
	// FailWechatMicropayAttempt 把仍在处理中的尝试置失败并取消其支付意图，
	// 收银员可随即重新扫码（新尝试会生成新的意图与商户订单号）。
	FailWechatMicropayAttempt(context.Context, string, string, string) error
}

// micropayRepo 返回付款码仓储，未启用时返回内部错误。
func (s *Service) micropayRepo() (MicropayRepository, error) {
	repo, ok := s.repository.(MicropayRepository)
	if !ok || repo == nil {
		return nil, fail(consts.CodeInternal, "付款码收款仓储未启用")
	}
	return repo, nil
}

// CreateWechatMicropayPayment 收银员扫顾客付款码发起收款：先落 intent/attempt
// （amount 为 0 时收全部待付，混合支付时可传小于待付的金额），再调微信 v2
// 付款码接口。同步成功即结算入账；
// 顾客需在手机上确认时返回 processing，最终结果靠 QueryWechatMicropayPayment
// 查单推进；微信明确拒绝时尝试置失败并回可读原因，收银员可直接重新扫码。
// 付款码只在本方法内透传，不落库、不进日志、不进审计。
func (s *Service) CreateWechatMicropayPayment(ctx context.Context, actor Actor, storeID, orderID, authCode string, amount int64) (model.WechatMicropayResult, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashPaymentCreate); err != nil {
		return model.WechatMicropayResult{}, err
	}
	orderID, authCode = strings.TrimSpace(orderID), strings.TrimSpace(authCode)
	repo, err := s.micropayRepo()
	if err != nil {
		return model.WechatMicropayResult{}, err
	}
	record, apiV2Key, err := s.loadMicropayConfig(ctx, actor.TenantID)
	if err != nil {
		return model.WechatMicropayResult{}, err
	}
	prepared, err := repo.PrepareWechatMicropayPayment(ctx, model.WechatMicropayCommand{
		TenantID: actor.TenantID, StoreID: storeID, OrderID: orderID,
		IntentID: s.newID(), AttemptID: s.newID(), OutTradeNo: "NP" + s.newID(),
		Amount: amount, RequestedAt: s.now().UTC(),
	})
	if err != nil {
		return model.WechatMicropayResult{}, preserveCode(err, "准备付款码收款")
	}
	result := model.WechatMicropayResult{
		PaymentIntentID: prepared.IntentID, PaymentAttemptID: prepared.AttemptID,
		OutTradeNo: prepared.OutTradeNo, Amount: prepared.Amount, Status: model.PayStatusProcessing,
	}
	resp, err := newWechatV2Client(record, apiV2Key).micropay(ctx, prepared.OutTradeNo, prepared.Amount, authCode)
	if err != nil {
		_ = repo.FailWechatMicropayAttempt(ctx, actor.TenantID, prepared.AttemptID, truncateText(err.Error(), 500))
		return model.WechatMicropayResult{}, err
	}
	if resp["result_code"] == "SUCCESS" {
		if err := s.settleMicropayResult(ctx, actor.TenantID, prepared.OutTradeNo, resp); err != nil {
			return model.WechatMicropayResult{}, err
		}
		result.Status = model.PayStatusSucceeded
		return result, nil
	}
	if resp["err_code"] == "USERPAYING" {
		// 顾客还需在手机上输入密码确认：保持处理中，前端轮询查单感知结果。
		return result, nil
	}
	reason := micropayFailureText(resp)
	_ = repo.FailWechatMicropayAttempt(ctx, actor.TenantID, prepared.AttemptID, truncateText(reason, 500))
	result.Status = model.PayStatusFailed
	result.FailureReason = reason
	return result, nil
}

// QueryWechatMicropayPayment 返回订单最近一笔付款码收款状态；本地仍未决时
// 实时向微信查单并按结果推进（成功走结算、已关闭同步关单）。
func (s *Service) QueryWechatMicropayPayment(ctx context.Context, actor Actor, storeID, orderID string) (model.WechatMicropayResult, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashPaymentCreate); err != nil {
		return model.WechatMicropayResult{}, err
	}
	orderID = strings.TrimSpace(orderID)
	repo, err := s.micropayRepo()
	if err != nil {
		return model.WechatMicropayResult{}, err
	}
	latest, err := repo.GetLatestMicropayAttempt(ctx, actor.TenantID, storeID, orderID)
	if err != nil {
		return model.WechatMicropayResult{}, preserveCode(err, "查询付款码收款状态")
	}
	if latest == nil {
		return model.WechatMicropayResult{}, fail(consts.CodeNotFound, "该订单尚无付款码收款记录")
	}
	result := micropayResultFromState(latest)
	if latest.Status != model.PayStatusProcessing {
		return result, nil
	}
	record, apiV2Key, err := s.loadMicropayConfig(ctx, actor.TenantID)
	if err != nil {
		return model.WechatMicropayResult{}, err
	}
	queried, err := newWechatV2Client(record, apiV2Key).orderQuery(ctx, latest.OutTradeNo)
	if err != nil {
		return model.WechatMicropayResult{}, err
	}
	switch queried["trade_state"] {
	case "SUCCESS":
		if err := s.settleMicropayResult(ctx, actor.TenantID, latest.OutTradeNo, queried); err != nil {
			return model.WechatMicropayResult{}, err
		}
		result.Status = model.PayStatusSucceeded
		result.FailureReason = ""
	case "CLOSED", "REVOKED", "PAYERROR":
		payRepo, err := s.wechatPayments()
		if err != nil {
			return model.WechatMicropayResult{}, err
		}
		if err := payRepo.CloseWechatAttempt(ctx, actor.TenantID, latest.AttemptID, "微信侧订单已关闭（"+queried["trade_state"]+")"); err != nil {
			return model.WechatMicropayResult{}, preserveCode(err, "关闭付款码收款")
		}
		result.Status = model.PayStatusClosed
		result.FailureReason = "微信侧订单已关闭"
	case "REFUND":
		result.Status = model.PayStatusClosed
		result.FailureReason = "该笔支付已退款"
	}
	return result, nil
}

// settleMicropayResult 把一笔已确认支付成功的付款码结果走与 JSAPI 回调相同的
// 结算入账（金额等值校验、交易落账、自动清台与小票打印共用同一路径）。
func (s *Service) settleMicropayResult(ctx context.Context, tenantID, outTradeNo string, result map[string]string) error {
	repo, err := s.wechatPayments()
	if err != nil {
		return err
	}
	amount, _ := strconv.ParseInt(strings.TrimSpace(result["total_fee"]), 10, 64)
	digest, err := json.Marshal(result)
	if err != nil {
		return preserveCode(err, "编码付款码支付结果")
	}
	outcome, err := repo.SettleWechatPayment(ctx, model.WechatSettleCommand{
		TenantID:            tenantID,
		OutTradeNo:          outTradeNo,
		WechatTransactionID: result["transaction_id"],
		PayerOpenID:         result["openid"],
		Amount:              amount,
		PaidAt:              s.now().UTC(),
		Digest:              string(digest),
		TransactionRecordID: s.newID(),
	})
	if err != nil {
		return preserveCode(err, "付款码结算入账")
	}
	switch outcome {
	case model.WechatSettleSettled:
		if s.printNotifier != nil {
			s.printNotifier.NotifyWechatOrderPaid(ctx, tenantID, outTradeNo)
		}
		s.publishEvent(notify.EventFloorChanged, tenantID, "", "")
		return nil
	case model.WechatSettleAlreadySettled:
		return nil
	default:
		g.Log().Warningf(ctx, "微信付款码结算异常 tenant=%s outTradeNo=%s outcome=%s（已写异常审计，待人工处理）", tenantID, outTradeNo, outcome)
		return fail(consts.CodeConflict, "支付结算异常（"+outcome+"），已记录待人工处理")
	}
}

// micropayResultFromState 把仓储状态快照映射为对外结果。
func micropayResultFromState(state *model.MicropayAttemptState) model.WechatMicropayResult {
	return model.WechatMicropayResult{
		PaymentIntentID:  state.IntentID,
		PaymentAttemptID: state.AttemptID,
		OutTradeNo:       state.OutTradeNo,
		Amount:           state.Amount,
		Status:           state.Status,
		FailureReason:    state.FailureReason,
	}
}

// micropayFailureText 提取付款码业务失败的可读原因：优先微信返回的错误描述，
// 常见错误码补中文说明（余额不足、付款码过期等）。
func micropayFailureText(resp map[string]string) string {
	if message := strings.TrimSpace(resp["err_code_des"]); message != "" {
		return message
	}
	switch resp["err_code"] {
	case "NOTENOUGH":
		return "顾客余额不足"
	case "AUTHCODE_INVALID", "AUTH_CODE_ERROR":
		return "付款码无效或已过期，请顾客刷新付款码后重试"
	case "TRADE_ERROR":
		return "交易失败，请重新扫码"
	}
	if code := strings.TrimSpace(resp["err_code"]); code != "" {
		return "微信支付失败（" + code + "）"
	}
	return "微信支付失败，请重新扫码"
}
