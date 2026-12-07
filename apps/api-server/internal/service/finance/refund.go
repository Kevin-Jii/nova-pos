package finance

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/services/refunddomestic"
)

// OrderRefundRepository 是统一订单退款（整单/按菜品 + 微信渠道）的可选仓储能力，由 MySQL 仓储实现。
type OrderRefundRepository interface {
	// GetOrderRefundContext 查询订单全部渠道支付的可退余额与菜品可退数量。
	GetOrderRefundContext(context.Context, string, string, string) (model.OrderRefundContext, error)
	// RequestOrderRefund 按服务端计算的金额创建退款申请并写菜品明细。
	RequestOrderRefund(context.Context, model.OrderRefundCommand) (model.CashRefundResult, error)
	// PrepareWechatRefund 落库微信退款渠道记录并把退款单置 completed（调接口前的第一阶段）。
	PrepareWechatRefund(context.Context, model.CashRefundCommand) (model.WechatRefundPrepared, error)
	// UpdateWechatRefundChannel 按商户退款单号回写微信侧状态，返回记录是否存在。
	UpdateWechatRefundChannel(context.Context, string, string, string, string, string) (bool, error)
	// RollbackWechatRefund 在微信退款接口调用失败时把渠道记录关闭、退款单退回 approved。
	RollbackWechatRefund(context.Context, string, string, string, string, string, string) error
	// ListProcessingWechatRefunds 列出仍在处理中的微信退款（查单补偿用）。
	ListProcessingWechatRefunds(context.Context, time.Time, int) ([]model.PendingWechatRefund, error)
}

// orderRefunds 返回统一退款仓储，未启用时返回内部错误。
func (s *Service) orderRefunds() (OrderRefundRepository, error) {
	repo, ok := s.repository.(OrderRefundRepository)
	if !ok || repo == nil {
		return nil, fail(consts.CodeInternal, "订单退款仓储未启用")
	}
	return repo, nil
}

// GetOrderRefundContext 校验退款申请权限后返回订单的退款上下文（全部渠道支付 + 菜品可退数量）。
func (s *Service) GetOrderRefundContext(ctx context.Context, actor Actor, storeID, orderID string) (model.OrderRefundContext, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashRefundCreate); err != nil {
		return model.OrderRefundContext{}, err
	}
	orderID = strings.TrimSpace(orderID)
	if !validID(orderID) {
		return model.OrderRefundContext{}, fail(consts.CodeInvalidRequest, "订单编号无效")
	}
	repo, err := s.orderRefunds()
	if err != nil {
		return model.OrderRefundContext{}, err
	}
	result, err := repo.GetOrderRefundContext(ctx, actor.TenantID, storeID, orderID)
	if err != nil {
		return model.OrderRefundContext{}, preserveCode(err, "查询订单退款上下文")
	}
	if result.Payments == nil {
		result.Payments = make([]model.CashRefundablePayment, 0)
	}
	if result.Items == nil {
		result.Items = make([]model.OrderRefundItem, 0)
	}
	for i := range result.Payments {
		if result.Payments[i].Refunds == nil {
			result.Payments[i].Refunds = make([]model.CashRefund, 0)
		}
	}
	return result, nil
}

// RequestOrderRefundInput 是统一退款申请入参：整单（FullRefund）与按菜品二选一，金额一律服务端计算。
type RequestOrderRefundInput struct {
	OrderID              string
	PaymentTransactionID string
	Reason               string
	RequestID            string
	FullRefund           bool
	Items                []model.RefundItemSelection
}

// RequestOrderRefund 校验退款申请权限后创建退款申请（现金与微信共用审批流）。
func (s *Service) RequestOrderRefund(ctx context.Context, actor Actor, storeID string, in RequestOrderRefundInput) (model.CashRefundResult, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashRefundCreate); err != nil {
		return model.CashRefundResult{}, err
	}
	in.OrderID, in.PaymentTransactionID, in.Reason, in.RequestID = strings.TrimSpace(in.OrderID), strings.TrimSpace(in.PaymentTransactionID), strings.TrimSpace(in.Reason), strings.TrimSpace(in.RequestID)
	if !validID(in.OrderID) || !validID(in.PaymentTransactionID) || in.Reason == "" || utf8.RuneCountInString(in.Reason) > 500 || !validRequestID(in.RequestID) {
		return model.CashRefundResult{}, fail(consts.CodeInvalidRequest, "退款申请无效")
	}
	if !in.FullRefund {
		if len(in.Items) == 0 || len(in.Items) > 200 {
			return model.CashRefundResult{}, fail(consts.CodeInvalidRequest, "请选择要退款的菜品")
		}
		for _, item := range in.Items {
			if !validID(item.OrderItemID) || item.Quantity == 0 {
				return model.CashRefundResult{}, fail(consts.CodeInvalidRequest, "所选菜品无效")
			}
		}
	}
	repo, err := s.orderRefunds()
	if err != nil {
		return model.CashRefundResult{}, err
	}
	digest, err := hashCanonical(struct {
		TenantID, StoreID, OrderID, PaymentTransactionID string
		FullRefund                                       bool
		Items                                            []model.RefundItemSelection
		Reason                                           string
		ActorID, PlatformActorID                         string
	}{actor.TenantID, storeID, in.OrderID, in.PaymentTransactionID, in.FullRefund, in.Items, in.Reason, actor.UserID, actor.PlatformAdminID})
	if err != nil {
		return model.CashRefundResult{}, err
	}
	result, err := repo.RequestOrderRefund(ctx, model.OrderRefundCommand{
		TenantID: actor.TenantID, StoreID: storeID, OrderID: in.OrderID, PaymentTransactionID: in.PaymentTransactionID,
		RefundID: s.newID(), ActorID: actor.UserID, PlatformActorID: actor.PlatformAdminID,
		RequestID: in.RequestID, RequestSHA256: digest, Reason: in.Reason,
		FullRefund: in.FullRefund, Items: in.Items, At: s.now().UTC(),
	})
	if err != nil {
		return model.CashRefundResult{}, preserveCode(err, "申请退款")
	}
	return result, nil
}

// CompleteWechatRefund 完成一笔已批准的微信退款：先落库渠道记录（幂等），再调微信退款接口原路退回。
// 微信接口失败时落库结果被补偿回滚，退款单回到已批准状态，可再次点击完成（商户退款单号不变，不会重复退款）。
func (s *Service) CompleteWechatRefund(ctx context.Context, actor Actor, storeID, refundID, requestID string) (model.WechatRefundResult, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashRefundCreate); err != nil {
		return model.WechatRefundResult{}, err
	}
	refundID, requestID = strings.TrimSpace(refundID), strings.TrimSpace(requestID)
	if !validID(refundID) || !validRequestID(requestID) {
		return model.WechatRefundResult{}, fail(consts.CodeInvalidRequest, "微信退款完成请求无效")
	}
	return s.completeWechatRefund(ctx, actor, storeID, refundID, requestID)
}

// completeWechatRefund 是不查权限的内部版（退菜联动自动退款用，触发动作已过退菜权限校验）。
func (s *Service) completeWechatRefund(ctx context.Context, actor Actor, storeID, refundID, requestID string) (model.WechatRefundResult, error) {
	repo, err := s.orderRefunds()
	if err != nil {
		return model.WechatRefundResult{}, err
	}
	digest, err := hashCanonical(struct{ TenantID, StoreID, RefundID, ActorID, PlatformActorID string }{actor.TenantID, storeID, refundID, actor.UserID, actor.PlatformAdminID})
	if err != nil {
		return model.WechatRefundResult{}, err
	}
	prepared, err := repo.PrepareWechatRefund(ctx, model.CashRefundCommand{
		TenantID: actor.TenantID, StoreID: storeID, RefundID: refundID, TransactionID: s.newID(),
		ActorID: actor.UserID, PlatformActorID: actor.PlatformAdminID,
		RequestID: requestID, RequestSHA256: digest, At: s.now().UTC(),
	})
	if err != nil {
		return model.WechatRefundResult{}, preserveCode(err, "准备微信退款")
	}
	result := model.WechatRefundResult{Refund: prepared.Refund, OutRefundNo: prepared.OutRefundNo, WxRefundID: prepared.WxRefundID, ChannelStatus: prepared.ChannelStatus}
	if prepared.AlreadyDone {
		result.Idempotent = true
		return result, nil
	}
	wxRefundID, channelStatus, callErr := s.callWechatRefundCreate(ctx, actor.TenantID, prepared)
	if callErr != nil {
		if rbErr := repo.RollbackWechatRefund(ctx, actor.TenantID, storeID, refundID, actor.UserID, requestID, truncateText(callErr.Error(), 500)); rbErr != nil {
			g.Log().Warningf(ctx, "微信退款提交失败且回滚失败 refund=%s err=%v rollback=%v", refundID, callErr, rbErr)
		}
		return model.WechatRefundResult{}, callErr
	}
	if _, err := repo.UpdateWechatRefundChannel(ctx, actor.TenantID, prepared.OutRefundNo, wxRefundID, channelStatus, ""); err != nil {
		g.Log().Warningf(ctx, "微信退款已提交但状态回写失败 outRefundNo=%s err=%v", prepared.OutRefundNo, err)
	}
	result.WxRefundID = wxRefundID
	result.ChannelStatus = channelStatus
	return result, nil
}

// callWechatRefundCreate 调微信退款申请接口，返回微信退款单号与本地渠道状态。
func (s *Service) callWechatRefundCreate(ctx context.Context, tenantID string, prepared model.WechatRefundPrepared) (string, string, error) {
	client, record, err := s.wechatClient(ctx, tenantID)
	if err != nil {
		return "", "", err
	}
	notifyURL := record.NotifyBaseURL + s.apiBasePath + "/pay/wechat/refund-notify/" + tenantID
	svc := refunddomestic.RefundsApiService{Client: client}
	request := refunddomestic.CreateRequest{
		OutRefundNo: core.String(prepared.OutRefundNo),
		Reason:      core.String(truncateText(prepared.Refund.Reason, 80)),
		NotifyUrl:   core.String(notifyURL),
		Amount: &refunddomestic.AmountReq{
			Refund:   core.Int64(prepared.RefundAmount),
			Total:    core.Int64(prepared.TotalAmount),
			Currency: core.String("CNY"),
		},
	}
	if prepared.ExternalTransactionID != "" {
		request.TransactionId = core.String(prepared.ExternalTransactionID)
	} else {
		request.OutTradeNo = core.String(prepared.OutTradeNo)
	}
	resp, _, err := svc.Create(ctx, request)
	if err != nil {
		return "", "", preserveCode(err, "微信退款申请失败")
	}
	return derefString(resp.RefundId), mapWechatRefundStatus(derefRefundStatus(resp.Status)), nil
}

// derefRefundStatus 解引用 SDK 的退款状态枚举（*refunddomestic.Status，非 *string）。
func derefRefundStatus(status *refunddomestic.Status) string {
	if status == nil {
		return ""
	}
	return string(*status)
}

// mapWechatRefundStatus 把微信退款状态映射为本地渠道状态。
func mapWechatRefundStatus(status string) string {
	switch status {
	case "SUCCESS":
		return "success"
	case "CLOSED":
		return "closed"
	case "ABNORMAL":
		return "abnormal"
	default: // PROCESSING 及未知状态按处理中对待，等待回调/查单推进
		return "processing"
	}
}

// wechatRefundNotifyResource 是退款结果通知解密后的资源报文：字段与申请/查询
// 退款的应答结构 refunddomestic.Refund 不同（带商户号 mchid、状态字段名为
// refund_status），SDK 未提供通知专用结构，故按微信退款通知文档在此定义。
type wechatRefundNotifyResource struct {
	Mchid         string `json:"mchid"`
	OutTradeNo    string `json:"out_trade_no"`
	TransactionID string `json:"transaction_id"`
	OutRefundNo   string `json:"out_refund_no"`
	RefundID      string `json:"refund_id"`
	RefundStatus  string `json:"refund_status"`
	SuccessTime   string `json:"success_time"`
}

// HandleWechatRefundNotify 处理某租户的微信退款结果通知（原始 HTTP 请求）：
// 验签解密 → 商户号校验 → 按商户退款单号回写渠道状态。找不到记录时返回错误让微信重试。
func (s *Service) HandleWechatRefundNotify(ctx context.Context, tenantID string, request *http.Request) error {
	tenantID = strings.TrimSpace(tenantID)
	if !validID(tenantID) {
		return fail(consts.CodeInvalidRequest, "tenantId 无效")
	}
	configs, err := s.payConfigs()
	if err != nil {
		return err
	}
	record, err := configs.GetPayConfig(ctx, tenantID)
	if err != nil {
		return preserveCode(err, "读取支付配置")
	}
	if record == nil {
		return fail(consts.CodeNotFound, "租户未配置微信支付")
	}
	if s.secretBox == nil {
		return fail(consts.CodeInternal, "未配置支付密钥加密主密钥（NOVA_PAY_SECRET_KEY），无法处理退款通知")
	}
	apiV3Key, err := s.secretBox.Decrypt(record.APIV3KeyEnc)
	if err != nil {
		return preserveCode(err, "解密 APIv3 密钥")
	}
	handler, err := s.wechatNotifyHandler(ctx, *record, apiV3Key)
	if err != nil {
		return err
	}
	refund := &wechatRefundNotifyResource{}
	if _, err := handler.ParseNotifyRequest(ctx, request, refund); err != nil {
		return preserveCode(err, "微信退款通知验签或解密失败")
	}
	if refund.Mchid != record.WxMchID {
		return fail(consts.CodeInvalidRequest, "退款通知商户号与配置不一致")
	}
	repo, err := s.orderRefunds()
	if err != nil {
		return err
	}
	digest, err := json.Marshal(refund)
	if err != nil {
		return preserveCode(err, "编码退款通知报文")
	}
	found, err := repo.UpdateWechatRefundChannel(ctx, tenantID, refund.OutRefundNo, refund.RefundID, mapWechatRefundStatus(refund.RefundStatus), string(digest))
	if err != nil {
		return preserveCode(err, "回写微信退款通知")
	}
	if !found {
		return fail(consts.CodeNotFound, "退款通知对应的退款记录不存在")
	}
	return nil
}

const (
	// wechatRefundReconcileGrace 是退款提交后留给退款通知到达的宽限期，超过才主动查单。
	wechatRefundReconcileGrace = 2 * time.Minute
	// wechatRefundReconcileBatchSize 是单轮退款查单补偿处理的最大笔数。
	wechatRefundReconcileBatchSize = 50
)

// RunWechatRefundReconcile 执行一轮微信退款查单补偿（系统任务，不走授权）：
// 扫描仍在处理中的退款逐笔向微信查询，按最新状态回写。单笔失败只记日志不中断整轮。
func (s *Service) RunWechatRefundReconcile(ctx context.Context) error {
	repo, err := s.orderRefunds()
	if err != nil {
		return err
	}
	pendings, err := repo.ListProcessingWechatRefunds(ctx, s.now().Add(-wechatRefundReconcileGrace), wechatRefundReconcileBatchSize)
	if err != nil {
		return preserveCode(err, "扫描处理中微信退款")
	}
	for _, pending := range pendings {
		client, _, err := s.wechatClient(ctx, pending.TenantID)
		if err != nil {
			g.Log().Warningf(ctx, "微信退款查单补偿失败 tenant=%s outRefundNo=%s：%v", pending.TenantID, pending.OutRefundNo, err)
			continue
		}
		svc := refunddomestic.RefundsApiService{Client: client}
		resp, _, err := svc.QueryByOutRefundNo(ctx, refunddomestic.QueryByOutRefundNoRequest{OutRefundNo: core.String(pending.OutRefundNo)})
		if err != nil {
			g.Log().Warningf(ctx, "微信退款查单失败 tenant=%s outRefundNo=%s：%v", pending.TenantID, pending.OutRefundNo, err)
			continue
		}
		if _, err := repo.UpdateWechatRefundChannel(ctx, pending.TenantID, pending.OutRefundNo, derefString(resp.RefundId), mapWechatRefundStatus(derefRefundStatus(resp.Status)), ""); err != nil {
			g.Log().Warningf(ctx, "微信退款查单回写失败 tenant=%s outRefundNo=%s：%v", pending.TenantID, pending.OutRefundNo, err)
		}
	}
	return nil
}

// openShiftFinder 是定位操作人当前开启班次的可选仓储能力（退菜联动自动退款完成现金退款用）。
type openShiftFinder interface {
	FindOpenShiftID(context.Context, string, string, string) (string, error)
}

// AutoRefundForItemReturn 是退菜联动的自动退款（系统触发，不查退款权限——触发动作
// 本身已通过退菜权限校验）：把各笔支付仍未被退款占用的金额里超过订单当前总额的
// 部分（封顶为本次退菜金额）按支付时间倒序分配，逐笔建退款单并按渠道完成——
// 微信原路退回，现金走操作人当班班次记钱箱。门店开启退款审批时只建单待审批。
// 签名与订单服务的 ReturnRefundNotifier 接口对齐，由 cmd 装配注入。
func (s *Service) AutoRefundForItemReturn(ctx context.Context, tenantID, storeID, orderID, actorID, platformActorID string, maxAmount int64, reason, requestID string) (model.AutoRefundResult, error) {
	result := model.AutoRefundResult{Status: "none"}
	if platformActorID != "" {
		result.Status = "failed"
		result.Message = "平台账号退菜不自动退款，请在门店端处理"
		return result, nil
	}
	if maxAmount <= 0 {
		return result, nil
	}
	repo, err := s.orderRefunds()
	if err != nil {
		return model.AutoRefundResult{}, err
	}
	contextData, err := repo.GetOrderRefundContext(ctx, tenantID, storeID, orderID)
	if err != nil {
		return model.AutoRefundResult{}, preserveCode(err, "查询自动退款上下文")
	}
	var refundableTotal int64
	for _, payment := range contextData.Payments {
		refundableTotal += payment.RefundableAmount
	}
	// 未被任何退款占用的钱超过订单现总额的部分，才是退菜产生的可退超额。
	target := refundableTotal - contextData.TotalAmount
	if target > maxAmount {
		target = maxAmount
	}
	if target <= 0 {
		return result, nil
	}
	actor := Actor{TenantID: tenantID, UserID: actorID, PlatformAdminID: platformActorID}
	refundReason := "退菜自动退款"
	if trimmed := strings.TrimSpace(reason); trimmed != "" {
		refundReason += "：" + trimmed
	}
	if utf8.RuneCountInString(refundReason) > 500 {
		refundReason = string([]rune(refundReason)[:500])
	}
	result.Amount = target
	remaining := target
	// 上下文按支付时间正序返回，倒序分配：最近的一笔支付先退。
	for i := len(contextData.Payments) - 1; i >= 0 && remaining > 0; i-- {
		payment := contextData.Payments[i]
		alloc := payment.RefundableAmount
		if alloc > remaining {
			alloc = remaining
		}
		if alloc <= 0 {
			continue
		}
		seq := len(contextData.Payments) - 1 - i
		step := s.autoRefundOne(ctx, repo, actor, storeID, orderID, payment, alloc, refundReason, fmt.Sprintf("%s:ar%d", requestID, seq), fmt.Sprintf("%s:ac%d", requestID, seq))
		remaining -= alloc
		result.Channel = payment.Channel
		result.Status = mergeAutoRefundStatus(result.Status, step)
		if step == "failed" {
			result.Message = "自动退款未全部完成，已生成的退款单请到历史订单退款弹窗继续处理"
			break
		}
	}
	g.Log().Infof(ctx, "退菜联动自动退款 order=%s status=%s amount=%d", orderID, result.Status, result.Amount)
	return result, nil
}

// autoRefundOne 为单笔支付创建一笔金额模式退款并按渠道尝试完成，返回该笔的自动退款状态。
func (s *Service) autoRefundOne(ctx context.Context, repo OrderRefundRepository, actor Actor, storeID, orderID string, payment model.CashRefundablePayment, amount int64, reason, createRequestID, completeRequestID string) string {
	digest, err := hashCanonical(struct {
		TenantID, StoreID, OrderID, PaymentTransactionID string
		Amount                                           int64
		Reason                                           string
		ActorID, PlatformActorID                         string
	}{actor.TenantID, storeID, orderID, payment.PaymentTransactionID, amount, reason, actor.UserID, actor.PlatformAdminID})
	if err != nil {
		g.Log().Warningf(ctx, "退菜自动退款计算摘要失败 order=%s err=%v", orderID, err)
		return "failed"
	}
	created, err := repo.RequestOrderRefund(ctx, model.OrderRefundCommand{
		TenantID: actor.TenantID, StoreID: storeID, OrderID: orderID, PaymentTransactionID: payment.PaymentTransactionID,
		RefundID: s.newID(), ActorID: actor.UserID, PlatformActorID: actor.PlatformAdminID,
		RequestID: createRequestID, RequestSHA256: digest, Amount: amount, Reason: reason,
		At: s.now().UTC(),
	})
	if err != nil {
		g.Log().Warningf(ctx, "退菜自动退款建单失败 order=%s err=%v", orderID, err)
		return "failed"
	}
	refund := created.Refund
	switch refund.Status {
	case model.RefundStatusPending:
		return "pending"
	case model.RefundStatusCompleted:
		// 幂等重放返回已完成的历史退款。
		return "completed"
	case model.RefundStatusApproved:
		// 继续按渠道完成。
	default:
		return "failed"
	}
	switch payment.Channel {
	case "wechat_jsapi", "wechat_micropay":
		wxResult, err := s.completeWechatRefund(ctx, actor, storeID, refund.ID, completeRequestID)
		if err != nil {
			g.Log().Warningf(ctx, "退菜自动退款微信提交失败 refund=%s err=%v", refund.ID, err)
			return "failed"
		}
		if wxResult.ChannelStatus == "success" {
			return "completed"
		}
		return "processing"
	case "cash":
		finder, ok := s.repository.(openShiftFinder)
		if !ok {
			return "approved"
		}
		shiftID, err := finder.FindOpenShiftID(ctx, actor.TenantID, storeID, actor.UserID)
		if err != nil {
			g.Log().Warningf(ctx, "退菜自动退款查询班次失败 order=%s err=%v", orderID, err)
			return "approved"
		}
		if shiftID == "" {
			return "approved"
		}
		if _, err := s.completeCashRefund(ctx, actor, storeID, refund.ID, CompleteCashRefundInput{ShiftID: shiftID, RequestID: completeRequestID}); err != nil {
			g.Log().Warningf(ctx, "退菜自动退款现金完成失败 refund=%s err=%v", refund.ID, err)
			return "failed"
		}
		return "completed"
	default:
		return "approved"
	}
}

// mergeAutoRefundStatus 合并多笔分配的自动退款状态：失败 > 待审批 > 待完成 > 处理中 > 已完成。
func mergeAutoRefundStatus(current, next string) string {
	precedence := map[string]int{"none": 0, "completed": 1, "processing": 2, "approved": 3, "pending": 4, "failed": 5}
	if precedence[next] > precedence[current] {
		return next
	}
	return current
}
