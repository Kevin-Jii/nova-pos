package finance

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/oklog/ulid/v2"
)

const (
	wechatJsapiOperation = "payment.wechat.jsapi"
	// wechatJsapiTTLHours 是下单幂等记录的保留时长：调起支付参数中的 prepay_id
	// 有效期为 2 小时，超过后重放旧参数无意义，幂等键应由客户端换新。
	wechatJsapiTTLHours = 2
)

var _ WechatPayRepository = (*MySQLRepository)(nil)

// PrepareWechatJsapiPayment 在事务内完成幂等占用、订单应付校验与 intent/attempt 落单。
// 应付金额 = 订单总额 − 已成功支付总额（与现金收款同一口径），不接受外部传入金额。
func (r *MySQLRepository) PrepareWechatJsapiPayment(ctx context.Context, command model.WechatJsapiPaymentCommand) (prepared *model.PreparedWechatPayment, replay *model.WechatJsapiPaymentResult, err error) {
	err = dao.PaymentAttempts.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, e := tx.Ctx(ctx).Exec("INSERT INTO idempotency_requests (id,tenant_id,store_id,operation,request_id,request_sha256,status,lease_owner,lease_expires_at,expires_at) VALUES (?,?,?,?,?,?,'processing',?,DATE_ADD(UTC_TIMESTAMP(3),INTERVAL 30 SECOND),DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR)) ON DUPLICATE KEY UPDATE id=id", ulid.Make().String(), command.TenantID, command.StoreID, wechatJsapiOperation, command.RequestID, command.RequestSHA256, command.AttemptID, wechatJsapiTTLHours)
		if e != nil {
			return financeWriteError(e, "占用微信支付请求")
		}
		var idem struct {
			ID, StoreID, RequestSHA256, Status, LeaseOwner, ResponseBody string
		}
		e = tx.Ctx(ctx).GetScan(&idem, "SELECT id,store_id,request_sha256,status,lease_owner,response_body FROM idempotency_requests WHERE tenant_id=? AND operation=? AND request_id=? FOR UPDATE", command.TenantID, wechatJsapiOperation, command.RequestID)
		if e != nil {
			return gerror.Wrap(e, "锁定微信支付请求")
		}
		if idem.StoreID != command.StoreID || idem.RequestSHA256 != command.RequestSHA256 {
			return fail(consts.CodeConflict, "幂等键已被其他请求使用")
		}
		if idem.Status == "completed" {
			var stored model.WechatJsapiPaymentResult
			if e = json.Unmarshal([]byte(idem.ResponseBody), &stored); e != nil {
				return gerror.WrapCode(consts.CodeInternal, e, "解码微信支付重放响应")
			}
			stored.Idempotent = true
			replay = &stored
			return nil
		}
		if idem.Status != model.PayStatusProcessing || idem.LeaseOwner != command.AttemptID {
			return fail(consts.CodeConflict, "微信支付请求仍在处理中")
		}

		var orderRow struct {
			ID, Status  string
			Held        uint
			TotalAmount int64 `orm:"total_amount"`
		}
		e = tx.Ctx(ctx).GetScan(&orderRow, "SELECT id,status,held,total_amount FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if errors.Is(e, sql.ErrNoRows) || orderRow.ID == "" {
			return fail(consts.CodeNotFound, "未找到订单")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定支付关联订单")
		}
		if orderRow.Held != 0 || (orderRow.Status != "confirmed" && orderRow.Status != "preparing" && orderRow.Status != "ready") {
			return fail(consts.CodeConflict, "订单当前不可支付")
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

		_, e = tx.Model(dao.PaymentIntents.Table()).Safe().Ctx(ctx).Data(do.PaymentIntents{Id: command.IntentID, TenantId: command.TenantID, StoreId: command.StoreID, OrderId: command.OrderID, Channel: model.PayChannelWechatJSAPI, RequestedAmount: payable, Status: model.PayStatusPending}).Insert()
		if e != nil {
			return financeWriteError(e, "写入微信支付意图")
		}
		_, e = tx.Model(dao.PaymentAttempts.Table()).Safe().Ctx(ctx).Data(do.PaymentAttempts{Id: command.AttemptID, TenantId: command.TenantID, StoreId: command.StoreID, PaymentIntentId: command.IntentID, Channel: model.PayChannelWechatJSAPI, OutTradeNo: command.OutTradeNo, PayerOpenid: command.OpenID, AmountCents: payable, AttemptNo: 1, Status: model.PayStatusProcessing, StartedAt: gtime.New(command.RequestedAt)}).Insert()
		if e != nil {
			return financeWriteError(e, "写入微信支付尝试")
		}
		prepared = &model.PreparedWechatPayment{IntentID: command.IntentID, AttemptID: command.AttemptID, OutTradeNo: command.OutTradeNo, Amount: payable}
		return nil
	})
	return prepared, replay, err
}

// CompleteWechatJsapiPrepay 回填 attempt 的 prepay_id，并把幂等记录置为完成、保存下单结果。
func (r *MySQLRepository) CompleteWechatJsapiPrepay(ctx context.Context, tenantID, storeID, attemptID, prepayID string, result model.WechatJsapiPaymentResult) error {
	return dao.PaymentAttempts.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		res, e := tx.Model(dao.PaymentAttempts.Table()).Safe().Ctx(ctx).Where(do.PaymentAttempts{Id: attemptID, TenantId: tenantID}).Data(do.PaymentAttempts{PrepayId: prepayID}).Update()
		if e != nil {
			return financeWriteError(e, "回填微信预支付 ID")
		}
		if n, e := res.RowsAffected(); e != nil || n != 1 {
			return fail(consts.CodeConflict, "微信支付尝试状态已变化")
		}
		body, e := json.Marshal(result)
		if e != nil {
			return gerror.Wrap(e, "编码微信支付响应")
		}
		res, e = tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET status='completed',lease_owner=NULL,lease_expires_at=NULL,resource_type='payment_attempt',resource_id=?,response_code=200,response_body=?,expires_at=DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR) WHERE tenant_id=? AND operation=? AND status='processing' AND lease_owner=?", attemptID, string(body), wechatJsapiTTLHours, tenantID, wechatJsapiOperation, attemptID)
		if e != nil {
			return financeWriteError(e, "完成微信支付请求")
		}
		if n, e := res.RowsAffected(); e != nil || n != 1 {
			return fail(consts.CodeConflict, "微信支付请求完成状态丢失")
		}
		return nil
	})
}

// SettleWechatPayment 在事务内结算一笔支付成功通知：
// 锁定 attempt 与 intent → 留存通知报文 → 重复通知直接确认 → 金额等值校验 →
// 落 payment_transactions 并把 attempt/intent 推进 succeeded、写系统审计 →
// 订单所属就餐会话的全部订单付清时自动清台（closeDiningSessionIfSettled）。
// 金额与服务端签发的 attempt/intent 不符才是不入账的异常（payment.wechat.anomaly）；
// 已付总额超过订单当前总额不拦截：退菜/改价会下调订单总额，顾客按原额付的钱是
// 真实入账，超出部分写 payment.wechat.settled_overpaid 审计，由退款流程退回顾客。
func (r *MySQLRepository) SettleWechatPayment(ctx context.Context, command model.WechatSettleCommand) (string, error) {
	outcome := model.WechatSettleAttemptNotFound
	err := dao.PaymentAttempts.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var attempt struct {
			ID, StoreID, PaymentIntentID, Status, Channel string
			AmountCents                                   int64 `orm:"amount_cents"`
		}
		e := tx.Ctx(ctx).GetScan(&attempt, "SELECT id,store_id,payment_intent_id,status,channel,amount_cents FROM payment_attempts WHERE tenant_id=? AND out_trade_no=? FOR UPDATE", command.TenantID, command.OutTradeNo)
		if errors.Is(e, sql.ErrNoRows) || attempt.ID == "" {
			return nil
		}
		if e != nil {
			return gerror.Wrap(e, "锁定微信支付尝试")
		}
		var intent struct {
			ID, OrderID, Status string
			RequestedAmount     int64 `orm:"requested_amount"`
		}
		e = tx.Ctx(ctx).GetScan(&intent, "SELECT id,order_id,status,requested_amount FROM payment_intents WHERE tenant_id=? AND id=? FOR UPDATE", command.TenantID, attempt.PaymentIntentID)
		if e != nil {
			return gerror.Wrap(e, "锁定微信支付意图")
		}
		if _, e = tx.Model(dao.PaymentAttempts.Table()).Safe().Ctx(ctx).Where(do.PaymentAttempts{Id: attempt.ID}).Data(do.PaymentAttempts{ExternalTransactionId: command.WechatTransactionID, NotifyDigest: command.Digest}).Update(); e != nil {
			return financeWriteError(e, "留存微信支付通知报文")
		}
		if attempt.Status == model.PayStatusSucceeded || intent.Status == model.PayStatusSucceeded {
			outcome = model.WechatSettleAlreadySettled
			return nil
		}
		requestID := command.NotifyID
		if requestID == "" {
			requestID = command.OutTradeNo
		}
		anomaly := func(reason string, expected, actual int64) error {
			outcome = reason
			return insertChannelAudit(ctx, tx, command.TenantID, attempt.StoreID, "payment.wechat.anomaly", "payment_attempt", attempt.ID, requestID, map[string]any{
				"outTradeNo": command.OutTradeNo, "wechatTransactionId": command.WechatTransactionID,
				"expectedAmount": expected, "actualAmount": actual, "attemptStatus": attempt.Status,
			})
		}
		if command.Amount != attempt.AmountCents || command.Amount != intent.RequestedAmount {
			return anomaly(model.WechatSettleAmountMismatch, intent.RequestedAmount, command.Amount)
		}
		var orderRow struct {
			TotalAmount     int64  `orm:"total_amount"`
			Status          string `orm:"status"`
			DiningSessionID string `orm:"dining_session_id"`
		}
		e = tx.Ctx(ctx).GetScan(&orderRow, "SELECT total_amount,status,IFNULL(dining_session_id,'') dining_session_id FROM orders WHERE tenant_id=? AND id=? FOR UPDATE", command.TenantID, intent.OrderID)
		if e != nil {
			return gerror.Wrap(e, "锁定结算订单")
		}
		var aggregate struct {
			Paid int64 `orm:"paid"`
		}
		e = tx.Ctx(ctx).GetScan(&aggregate, "SELECT COALESCE(SUM(amount),0) paid FROM payment_transactions WHERE tenant_id=? AND store_id=? AND order_id=? AND status='succeeded'", command.TenantID, attempt.StoreID, intent.OrderID)
		if e != nil {
			return gerror.Wrap(e, "汇总订单已付金额")
		}
		// 退菜/改价后订单总额可能低于已付总额：照常入账，超出部分留待退款流程退回。
		overpaidAmount := aggregate.Paid + command.Amount - orderRow.TotalAmount
		paidAt := gtime.New(command.PaidAt)
		if _, e = tx.Model(dao.PaymentAttempts.Table()).Safe().Ctx(ctx).Where(do.PaymentAttempts{Id: attempt.ID}).Data(do.PaymentAttempts{Status: model.PayStatusSucceeded, FinishedAt: paidAt}).Update(); e != nil {
			return financeWriteError(e, "推进微信支付尝试状态")
		}
		if _, e = tx.Model(dao.PaymentIntents.Table()).Safe().Ctx(ctx).Where(do.PaymentIntents{Id: intent.ID}).Data(do.PaymentIntents{Status: model.PayStatusSucceeded, SucceededAt: paidAt}).Update(); e != nil {
			return financeWriteError(e, "推进微信支付意图状态")
		}
		// 交易流水通道取 attempt 自身通道：JSAPI 与付款码共用结算路径，
		// 付款码（wechat_micropay）入账必须按自身通道记账，退款才认得出原路。
		channel := attempt.Channel
		if channel == "" {
			channel = model.PayChannelWechatJSAPI
		}
		_, e = tx.Model(dao.PaymentTransactions.Table()).Safe().Ctx(ctx).Data(do.PaymentTransactions{
			Id: command.TransactionRecordID, TenantId: command.TenantID, StoreId: attempt.StoreID, OrderId: intent.OrderID,
			PaymentIntentId: intent.ID, PaymentAttemptId: attempt.ID, TransactionNo: "P-" + command.TransactionRecordID,
			Channel: channel, Amount: command.Amount, ReceivedAmount: command.Amount, ChangeAmount: 0,
			Status: model.PayStatusSucceeded, PaidAt: paidAt,
		}).Insert()
		if e != nil {
			return financeWriteError(e, "写入微信支付交易")
		}
		if e = insertChannelAudit(ctx, tx, command.TenantID, attempt.StoreID, "payment.wechat.succeeded", "payment_transaction", command.TransactionRecordID, requestID, map[string]any{
			"outTradeNo": command.OutTradeNo, "wechatTransactionId": command.WechatTransactionID,
			"amount": command.Amount, "payerOpenid": command.PayerOpenID,
		}); e != nil {
			return e
		}
		if overpaidAmount > 0 {
			if e = insertChannelAudit(ctx, tx, command.TenantID, attempt.StoreID, "payment.wechat.settled_overpaid", "payment_transaction", command.TransactionRecordID, requestID, map[string]any{
				"outTradeNo": command.OutTradeNo, "orderTotalAmount": orderRow.TotalAmount,
				"paidAmount": aggregate.Paid + command.Amount, "overpaidAmount": overpaidAmount,
			}); e != nil {
				return e
			}
		}
		// 本次结算结清且订单已出餐（或无菜品金额单）时自动完成订单（系统操作者）。
		if e = autoCompleteOrderIfSettled(ctx, tx, command.TenantID, attempt.StoreID, intent.OrderID, orderRow.Status, orderRow.TotalAmount, aggregate.Paid+command.Amount, "", paidAt); e != nil {
			return e
		}
		if e = closeDiningSessionIfSettled(ctx, tx, command.TenantID, attempt.StoreID, orderRow.DiningSessionID, paidAt); e != nil {
			return e
		}
		outcome = model.WechatSettleSettled
		return nil
	})
	return outcome, err
}

// insertChannelAudit 写渠道系统审计：无租户/平台操作者（actor 两列留空），
// 仅供迁移 00036 放开的 payment.wechat.* 系统动作使用。
func insertChannelAudit(ctx context.Context, tx gdb.TX, tenantID, storeID, action, resourceType, resourceID, requestID string, after any) error {
	var afterJSON []byte
	var err error
	if after != nil {
		afterJSON, err = json.Marshal(after)
		if err != nil {
			return gerror.Wrap(err, "编码渠道审计数据")
		}
	}
	_, err = tx.Model(dao.AuditEvents.Table()).Safe().Ctx(ctx).Data(do.AuditEvents{
		Id: ulid.Make().String(), TenantId: tenantID, StoreId: storeID, Action: action,
		ResourceType: resourceType, ResourceId: resourceID, RequestId: requestID,
		AfterData: nullableJSON(afterJSON),
	}).Insert()
	return financeWriteError(err, "写入渠道审计事件")
}

// ListPendingWechatAttempts 列出未决（processing）的微信支付尝试，供查单补偿轮询。
func (r *MySQLRepository) ListPendingWechatAttempts(ctx context.Context, before time.Time, limit int) ([]model.PendingWechatAttempt, error) {
	var rows []struct {
		ID, TenantID, StoreID, PaymentIntentID, Channel, OutTradeNo string
		AmountCents                                                 int64       `orm:"amount_cents"`
		StartedAt                                                   *gtime.Time `orm:"started_at"`
	}
	err := dao.PaymentAttempts.Ctx(ctx).
		Where("channel IN (?,?)", model.PayChannelWechatJSAPI, model.PayChannelWechatMicropay).Where("status", model.PayStatusProcessing).WhereLT("started_at", before).
		OrderAsc("started_at").Limit(limit).Scan(&rows)
	if err != nil {
		return nil, gerror.Wrap(err, "查询未决微信支付尝试")
	}
	out := make([]model.PendingWechatAttempt, 0, len(rows))
	for _, row := range rows {
		item := model.PendingWechatAttempt{
			AttemptID: row.ID, TenantID: row.TenantID, StoreID: row.StoreID,
			IntentID: row.PaymentIntentID, Channel: row.Channel, OutTradeNo: row.OutTradeNo, Amount: row.AmountCents,
		}
		if row.StartedAt != nil {
			item.StartedAt = row.StartedAt.Time
		}
		out = append(out, item)
	}
	return out, nil
}

// CloseWechatAttempt 把仍未决的 attempt 置 closed、其 intent 置 canceled（超时关单或微信侧已关闭）。
func (r *MySQLRepository) CloseWechatAttempt(ctx context.Context, tenantID, attemptID, reason string) error {
	return dao.PaymentAttempts.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var attempt struct {
			PaymentIntentID string `orm:"payment_intent_id"`
		}
		e := tx.Ctx(ctx).GetScan(&attempt, "SELECT payment_intent_id FROM payment_attempts WHERE tenant_id=? AND id=? AND status='processing' FOR UPDATE", tenantID, attemptID)
		if errors.Is(e, sql.ErrNoRows) || attempt.PaymentIntentID == "" {
			return nil // 已被其他路径推进，幂等跳过
		}
		if e != nil {
			return gerror.Wrap(e, "锁定待关单支付尝试")
		}
		now := gtime.Now()
		if _, e = tx.Model(dao.PaymentAttempts.Table()).Safe().Ctx(ctx).Where(do.PaymentAttempts{Id: attemptID}).Data(do.PaymentAttempts{Status: model.PayStatusClosed, FailureReason: reason, FinishedAt: now}).Update(); e != nil {
			return financeWriteError(e, "关闭微信支付尝试")
		}
		if _, e = tx.Model(dao.PaymentIntents.Table()).Safe().Ctx(ctx).Where(do.PaymentIntents{Id: attempt.PaymentIntentID, Status: model.PayStatusPending}).Data(do.PaymentIntents{Status: model.PayStatusCanceled, CanceledAt: now}).Update(); e != nil {
			return financeWriteError(e, "取消微信支付意图")
		}
		return nil
	})
}

// FailWechatJsapiPayment 把仍在处理中的 attempt 置失败，并删除其幂等占用，允许同幂等键重试。
func (r *MySQLRepository) FailWechatJsapiPayment(ctx context.Context, tenantID, attemptID, reason string) error {
	return dao.PaymentAttempts.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, e := tx.Model(dao.PaymentAttempts.Table()).Safe().Ctx(ctx).Where(do.PaymentAttempts{Id: attemptID, TenantId: tenantID, Status: model.PayStatusProcessing}).Data(do.PaymentAttempts{Status: model.PayStatusFailed, FailureReason: reason, FinishedAt: gtime.Now()}).Update(); e != nil {
			return financeWriteError(e, "标记微信支付尝试失败")
		}
		if _, e := tx.Ctx(ctx).Exec("DELETE FROM idempotency_requests WHERE tenant_id=? AND operation=? AND lease_owner=? AND status='processing'", tenantID, wechatJsapiOperation, attemptID); e != nil {
			return financeWriteError(e, "释放微信支付幂等占用")
		}
		return nil
	})
}

// closeDiningSessionIfSettled 在一笔微信支付结算落账后检查订单所属就餐会话：
// 会话内全部未结束订单（排除已取消/已完成）均已付清时，在同一事务内自动清台
// （关闭会话）。扫码点餐的规则是未付款时同会话可继续加菜下单、付清即清台；
// 订单未挂会话、会话不存在或已关闭时跳过。关闭人留空表示系统自动清台——
// audit_events 的无 actor 审计仅放行支付渠道动作，此处不另写审计，会话行本身即记录。
func closeDiningSessionIfSettled(ctx context.Context, tx gdb.TX, tenantID, storeID, sessionID string, closedAt *gtime.Time) error {
	if sessionID == "" {
		return nil
	}
	var session struct {
		ID     string
		Status string
	}
	e := tx.Ctx(ctx).GetScan(&session, "SELECT id,status FROM dining_sessions WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", tenantID, storeID, sessionID)
	if errors.Is(e, sql.ErrNoRows) || session.ID == "" {
		return nil
	}
	if e != nil {
		return gerror.Wrap(e, "锁定就餐会话")
	}
	if session.Status != model.DiningSessionOpen {
		return nil
	}
	var unpaid struct {
		Count int `orm:"cnt"`
	}
	e = tx.Ctx(ctx).GetScan(&unpaid, "SELECT COUNT(*) cnt FROM orders o WHERE o.tenant_id=? AND o.store_id=? AND o.dining_session_id=? AND o.status NOT IN ('canceled','completed') AND o.total_amount > (SELECT COALESCE(SUM(t.amount),0) FROM payment_transactions t WHERE t.tenant_id=o.tenant_id AND t.store_id=o.store_id AND t.order_id=o.id AND t.status='succeeded')", tenantID, storeID, sessionID)
	if e != nil {
		return gerror.Wrap(e, "统计会话未结订单")
	}
	if unpaid.Count > 0 {
		return nil
	}
	if _, e = tx.Ctx(ctx).Exec("UPDATE dining_sessions SET status=?, closed_at=? WHERE tenant_id=? AND store_id=? AND id=? AND status='open'", model.DiningSessionClosed, closedAt, tenantID, storeID, sessionID); e != nil {
		return gerror.Wrap(e, "自动清台关闭就餐会话")
	}
	return nil
}
