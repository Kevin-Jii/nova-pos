package finance

import (
	"context"
	"encoding/json"
	"time"

	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/jsapi"
)

const (
	// wechatReconcileGrace 是下单后留给支付通知到达的宽限期，超过才主动查单。
	wechatReconcileGrace = 2 * time.Minute
	// wechatReconcilePayWindow 与下单时的 TimeExpire 对齐：未支付超过此时长关单。
	wechatReconcilePayWindow = 30 * time.Minute
	// wechatReconcileBatchSize 是单轮查单补偿处理的最大笔数。
	wechatReconcileBatchSize = 50
)

// RunWechatPayReconcile 执行一轮查单补偿（系统任务，不走授权）：
// 扫描超时未决的微信支付尝试并逐笔向微信查单——已支付的走与回调相同的结算入账，
// 微信侧已关闭的同步关闭本地记录，未支付且超过支付时限的调微信关单后本地关单。
// 单笔失败只记日志不中断整轮（下一轮会重试）。
func (s *Service) RunWechatPayReconcile(ctx context.Context) error {
	repo, err := s.wechatPayments()
	if err != nil {
		return err
	}
	pendings, err := repo.ListPendingWechatAttempts(ctx, s.now().Add(-wechatReconcileGrace), wechatReconcileBatchSize)
	if err != nil {
		return preserveCode(err, "扫描未决微信支付")
	}
	for _, pending := range pendings {
		if err := s.reconcileWechatAttempt(ctx, repo, pending); err != nil {
			g.Log().Warningf(ctx, "微信支付查单补偿失败 tenant=%s outTradeNo=%s：%v", pending.TenantID, pending.OutTradeNo, err)
		}
	}
	return nil
}

// reconcileWechatAttempt 对一笔未决尝试查单并按微信侧状态推进本地状态。
// 付款码（wechat_micropay）走 v2 查单，其余（JSAPI）走 APIv3 查单。
func (s *Service) reconcileWechatAttempt(ctx context.Context, repo WechatPayRepository, pending model.PendingWechatAttempt) error {
	if pending.Channel == wechatMicropayChannel {
		return s.reconcileMicropayAttempt(ctx, repo, pending)
	}
	client, record, err := s.wechatClient(ctx, pending.TenantID)
	if err != nil {
		return err
	}
	svc := jsapi.JsapiApiService{Client: client}
	transaction, _, err := svc.QueryOrderByOutTradeNo(ctx, jsapi.QueryOrderByOutTradeNoRequest{
		OutTradeNo: core.String(pending.OutTradeNo),
		Mchid:      core.String(record.WxMchID),
	})
	if err != nil {
		return preserveCode(err, "微信查单失败")
	}
	switch derefString(transaction.TradeState) {
	case "SUCCESS":
		return s.settleQueriedTransaction(ctx, repo, pending, transaction)
	case "NOTPAY":
		if s.now().Sub(pending.StartedAt) < wechatReconcilePayWindow {
			return nil // 仍在支付时限内，等用户支付或回调到达
		}
		if _, err := svc.CloseOrder(ctx, jsapi.CloseOrderRequest{
			OutTradeNo: core.String(pending.OutTradeNo),
			Mchid:      core.String(record.WxMchID),
		}); err != nil {
			// 关单失败多半是订单刚被支付：不关本地单，下一轮查单会看到 SUCCESS 并结算。
			return preserveCode(err, "微信关单失败")
		}
		return repo.CloseWechatAttempt(ctx, pending.TenantID, pending.AttemptID, "超时未支付，系统关单")
	case "CLOSED", "REVOKED", "PAYERROR":
		return repo.CloseWechatAttempt(ctx, pending.TenantID, pending.AttemptID, "微信侧订单已关闭（"+derefString(transaction.TradeState)+")")
	default:
		// USERPAYING（用户支付中）等中间状态：保持未决，下一轮再查。
		return nil
	}
}

// reconcileMicropayAttempt 付款码查单补偿：v2 查单确认成功走同一结算入账；
// 微信侧已关闭/撤销/失败的同步关单；仍在支付中且超过 30 分钟的本地关单
// （付款码 1 分钟即过期，长时间 USERPAYING 实际已作废）。
func (s *Service) reconcileMicropayAttempt(ctx context.Context, repo WechatPayRepository, pending model.PendingWechatAttempt) error {
	record, apiV2Key, err := s.loadMicropayConfig(ctx, pending.TenantID)
	if err != nil {
		return err
	}
	result, err := newWechatV2Client(record, apiV2Key).orderQuery(ctx, pending.OutTradeNo)
	if err != nil {
		return err
	}
	switch result["trade_state"] {
	case "SUCCESS":
		return s.settleMicropayResult(ctx, pending.TenantID, pending.OutTradeNo, result)
	case "CLOSED", "REVOKED", "PAYERROR":
		return repo.CloseWechatAttempt(ctx, pending.TenantID, pending.AttemptID, "微信侧订单已关闭（"+result["trade_state"]+")")
	default:
		if s.now().Sub(pending.StartedAt) >= wechatReconcilePayWindow {
			return repo.CloseWechatAttempt(ctx, pending.TenantID, pending.AttemptID, "付款码收款超时未完成，系统关单")
		}
		return nil
	}
}

// settleQueriedTransaction 把查单确认已支付的交易走结算入账（与回调共用同一事务路径）。
func (s *Service) settleQueriedTransaction(ctx context.Context, repo WechatPayRepository, pending model.PendingWechatAttempt, transaction *payments.Transaction) error {
	digest, err := json.Marshal(transaction)
	if err != nil {
		return preserveCode(err, "编码查单结果")
	}
	paidAt := s.now().UTC()
	if raw := derefString(transaction.SuccessTime); raw != "" {
		if parsed, perr := time.Parse(time.RFC3339, raw); perr == nil {
			paidAt = parsed
		}
	}
	var total int64
	if transaction.Amount != nil && transaction.Amount.Total != nil {
		total = *transaction.Amount.Total
	}
	payerOpenID := ""
	if transaction.Payer != nil {
		payerOpenID = derefString(transaction.Payer.Openid)
	}
	outcome, err := repo.SettleWechatPayment(ctx, model.WechatSettleCommand{
		TenantID:            pending.TenantID,
		OutTradeNo:          pending.OutTradeNo,
		WechatTransactionID: derefString(transaction.TransactionId),
		PayerOpenID:         payerOpenID,
		Amount:              total,
		PaidAt:              paidAt,
		Digest:              string(digest),
		TransactionRecordID: s.newID(),
	})
	if err != nil {
		return preserveCode(err, "查单结算入账")
	}
	if outcome == model.WechatSettleAmountMismatch || outcome == model.WechatSettleOverpaid {
		g.Log().Warningf(ctx, "微信支付查单结算异常 tenant=%s outTradeNo=%s outcome=%s（已写异常审计，待人工处理）", pending.TenantID, pending.OutTradeNo, outcome)
	}
	if outcome == model.WechatSettleSettled && s.printNotifier != nil {
		s.printNotifier.NotifyWechatOrderPaid(ctx, pending.TenantID, pending.OutTradeNo)
	}
	return nil
}

// StartWechatPayReconcileJob 启动查单补偿后台任务：启动时先跑一轮（覆盖停机期间丢失的回调），
// 之后每分钟一轮。
func StartWechatPayReconcileJob(ctx context.Context, service *Service) {
	if service == nil {
		return
	}
	go func() {
		run := func() {
			if err := service.RunWechatPayReconcile(ctx); err != nil {
				g.Log().Warningf(ctx, "微信支付查单补偿失败：%v", err)
			}
			if err := service.RunWechatRefundReconcile(ctx); err != nil {
				g.Log().Warningf(ctx, "微信退款查单补偿失败：%v", err)
			}
		}
		run()
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				run()
			}
		}
	}()
}
