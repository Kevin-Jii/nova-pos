package finance

import (
	"context"
	"database/sql"
	"errors"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

var _ MicropayRepository = (*MySQLRepository)(nil)

// PrepareWechatMicropayPayment 在事务内完成订单应付校验与 intent/attempt 落单。
// 待付金额 = 订单总额 − 已成功支付总额（与现金、JSAPI 同一口径）；命令金额为 0
// 时收全部待付，混合支付时可传小于待付的金额先收一部分，超过待付按冲突拒绝。
// 同一订单已有处理中的付款码尝试时按冲突拒绝：付款码扣款不可重入，必须等
// 上一笔出结果（成功/失败/关闭）后才能再次扫码。
func (r *MySQLRepository) PrepareWechatMicropayPayment(ctx context.Context, command model.WechatMicropayCommand) (*model.PreparedWechatPayment, error) {
	var prepared *model.PreparedWechatPayment
	err := dao.PaymentAttempts.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var orderRow struct {
			ID, Status  string
			Held        uint
			TotalAmount int64 `orm:"total_amount"`
		}
		e := tx.Ctx(ctx).GetScan(&orderRow, "SELECT id,status,held,total_amount FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if errors.Is(e, sql.ErrNoRows) || orderRow.ID == "" {
			return fail(consts.CodeNotFound, "未找到订单")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定支付关联订单")
		}
		if orderRow.Held != 0 || (orderRow.Status != "confirmed" && orderRow.Status != "preparing" && orderRow.Status != "ready") {
			return fail(consts.CodeConflict, "订单当前不可支付")
		}
		var processing struct {
			Count int `orm:"cnt"`
		}
		e = tx.Ctx(ctx).GetScan(&processing, "SELECT COUNT(*) cnt FROM payment_attempts a JOIN payment_intents i ON i.id=a.payment_intent_id WHERE a.tenant_id=? AND a.store_id=? AND i.order_id=? AND a.channel='wechat_micropay' AND a.status='processing'", command.TenantID, command.StoreID, command.OrderID)
		if e != nil {
			return gerror.Wrap(e, "检查处理中的付款码收款")
		}
		if processing.Count > 0 {
			return fail(consts.CodeConflict, "该订单有一笔付款码收款正在处理中，请等顾客完成付款或稍后重试")
		}
		var aggregate struct {
			Paid int64 `orm:"paid"`
		}
		e = tx.Ctx(ctx).GetScan(&aggregate, "SELECT COALESCE(SUM(amount),0) paid FROM payment_transactions WHERE tenant_id=? AND store_id=? AND order_id=? AND status='succeeded'", command.TenantID, command.StoreID, command.OrderID)
		if e != nil {
			return gerror.Wrap(e, "汇总支付金额")
		}
		payable := orderRow.TotalAmount - aggregate.Paid
		if payable <= 0 {
			return fail(consts.CodeConflict, "订单已结清")
		}
		charge, chargeErr := micropayChargeAmount(payable, command.Amount)
		if chargeErr != nil {
			return chargeErr
		}
		_, e = tx.Model(dao.PaymentIntents.Table()).Safe().Ctx(ctx).Data(do.PaymentIntents{Id: command.IntentID, TenantId: command.TenantID, StoreId: command.StoreID, OrderId: command.OrderID, Channel: wechatMicropayChannel, RequestedAmount: charge, Status: model.PayStatusPending}).Insert()
		if e != nil {
			return financeWriteError(e, "写入付款码支付意图")
		}
		_, e = tx.Model(dao.PaymentAttempts.Table()).Safe().Ctx(ctx).Data(do.PaymentAttempts{Id: command.AttemptID, TenantId: command.TenantID, StoreId: command.StoreID, PaymentIntentId: command.IntentID, Channel: wechatMicropayChannel, OutTradeNo: command.OutTradeNo, AmountCents: charge, AttemptNo: 1, Status: model.PayStatusProcessing, StartedAt: gtime.New(command.RequestedAt)}).Insert()
		if e != nil {
			return financeWriteError(e, "写入付款码支付尝试")
		}
		prepared = &model.PreparedWechatPayment{IntentID: command.IntentID, AttemptID: command.AttemptID, OutTradeNo: command.OutTradeNo, Amount: charge}
		return nil
	})
	return prepared, err
}

// GetLatestMicropayAttempt 返回订单最近一笔付款码支付尝试，不存在时返回 nil。
func (r *MySQLRepository) GetLatestMicropayAttempt(ctx context.Context, tenantID, storeID, orderID string) (*model.MicropayAttemptState, error) {
	var row struct {
		IntentID      string `orm:"payment_intent_id"`
		AttemptID     string `orm:"id"`
		OutTradeNo    string `orm:"out_trade_no"`
		AmountCents   int64  `orm:"amount_cents"`
		Status        string `orm:"status"`
		FailureReason string `orm:"failure_reason"`
	}
	err := g.DB().GetScan(ctx, &row, "SELECT a.id, a.payment_intent_id, a.out_trade_no, a.amount_cents, a.status, IFNULL(a.failure_reason,'') failure_reason FROM payment_attempts a JOIN payment_intents i ON i.id=a.payment_intent_id WHERE a.tenant_id=? AND a.store_id=? AND i.order_id=? AND a.channel='wechat_micropay' ORDER BY a.started_at DESC, a.id DESC LIMIT 1", tenantID, storeID, orderID)
	if errors.Is(err, sql.ErrNoRows) || row.AttemptID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询最近付款码收款")
	}
	return &model.MicropayAttemptState{
		IntentID: row.IntentID, AttemptID: row.AttemptID, OutTradeNo: row.OutTradeNo,
		Amount: row.AmountCents, Status: row.Status, FailureReason: row.FailureReason,
	}, nil
}

// FailWechatMicropayAttempt 把仍在处理中的尝试置失败并取消其支付意图。
func (r *MySQLRepository) FailWechatMicropayAttempt(ctx context.Context, tenantID, attemptID, reason string) error {
	return dao.PaymentAttempts.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var attempt struct {
			PaymentIntentID string `orm:"payment_intent_id"`
		}
		e := tx.Ctx(ctx).GetScan(&attempt, "SELECT payment_intent_id FROM payment_attempts WHERE tenant_id=? AND id=? AND status='processing' FOR UPDATE", tenantID, attemptID)
		if errors.Is(e, sql.ErrNoRows) || attempt.PaymentIntentID == "" {
			return nil // 已被其他路径推进，幂等跳过
		}
		if e != nil {
			return gerror.Wrap(e, "锁定待失败付款码尝试")
		}
		now := gtime.Now()
		if _, e = tx.Model(dao.PaymentAttempts.Table()).Safe().Ctx(ctx).Where(do.PaymentAttempts{Id: attemptID}).Data(do.PaymentAttempts{Status: model.PayStatusFailed, FailureReason: reason, FinishedAt: now}).Update(); e != nil {
			return financeWriteError(e, "标记付款码尝试失败")
		}
		if _, e = tx.Model(dao.PaymentIntents.Table()).Safe().Ctx(ctx).Where(do.PaymentIntents{Id: attempt.PaymentIntentID, Status: model.PayStatusPending}).Data(do.PaymentIntents{Status: model.PayStatusCanceled, CanceledAt: now}).Update(); e != nil {
			return financeWriteError(e, "取消付款码支付意图")
		}
		return nil
	})
}

// micropayChargeAmount 决定本次付款码实际收款金额：requested 为 0 时收全部待付，
// 混合支付时收 requested（必须为正且不超过待付）。
func micropayChargeAmount(payable, requested int64) (int64, error) {
	if requested == 0 {
		return payable, nil
	}
	if requested < 0 || requested > payable {
		return 0, fail(consts.CodeConflict, "收款金额超过订单待付金额")
	}
	return requested, nil
}
