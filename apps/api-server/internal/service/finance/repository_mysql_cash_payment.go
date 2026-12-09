package finance

// 现金收款仓储：在事务内登记现金支付并联动就餐会话关台（自 repository_mysql.go 拆分）。

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/oklog/ulid/v2"
)

// CreateCashPayment 在事务中占用幂等键，锁定订单和班次后登记现金支付。
func (r *MySQLRepository) CreateCashPayment(ctx context.Context, command model.CashPaymentCommand) (out model.CashPaymentResult, err error) {
	if command.PlatformActorID != "" {
		return out, fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	err = dao.PaymentTransactions.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 锁定顺序按设计为 idempotency -> order -> shift -> payment aggregate。
		_, e := tx.Ctx(ctx).Exec("INSERT INTO idempotency_requests (id,tenant_id,store_id,operation,request_id,request_sha256,status,lease_owner,lease_expires_at,expires_at) VALUES (?,?,?,?,?,?,'processing',?,DATE_ADD(UTC_TIMESTAMP(3),INTERVAL 30 SECOND),DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR)) ON DUPLICATE KEY UPDATE id=id", ulid.Make().String(), command.TenantID, command.StoreID, cashPaymentOperation, command.RequestID, command.RequestSHA256, command.TransactionID, cashPaymentTTLHours)
		if e != nil {
			return financeWriteError(e, "占用现金支付请求")
		}
		var idem struct {
			ID, StoreID, RequestSHA256, Status, LeaseOwner, ResponseBody string
		}
		e = tx.Ctx(ctx).GetScan(&idem, "SELECT id,store_id,request_sha256,status,lease_owner,response_body FROM idempotency_requests WHERE tenant_id=? AND operation=? AND request_id=? FOR UPDATE", command.TenantID, cashPaymentOperation, command.RequestID)
		if e != nil {
			return gerror.Wrap(e, "锁定现金支付请求")
		}
		if idem.StoreID != command.StoreID || idem.RequestSHA256 != command.RequestSHA256 {
			return fail(consts.CodeConflict, "幂等键已被其他请求使用")
		}
		if idem.Status == "completed" {
			if e = json.Unmarshal([]byte(idem.ResponseBody), &out); e != nil {
				return gerror.WrapCode(consts.CodeInternal, e, "解码现金支付重放响应")
			}
			out.Idempotent = true
			return nil
		}
		if idem.Status != "processing" || idem.LeaseOwner != command.TransactionID {
			return fail(consts.CodeConflict, "现金支付请求仍在处理中")
		}

		var orderRow struct {
			ID, Status      string
			Held            uint
			TotalAmount     int64  `orm:"total_amount"`
			DiningSessionID string `orm:"dining_session_id"`
		}
		e = tx.Ctx(ctx).GetScan(&orderRow, "SELECT id,status,held,total_amount,COALESCE(dining_session_id,'') dining_session_id FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if errors.Is(e, sql.ErrNoRows) || orderRow.ID == "" {
			return fail(consts.CodeNotFound, "未找到订单")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定支付关联订单")
		}
		if orderRow.Held != 0 || (orderRow.Status != "confirmed" && orderRow.Status != "preparing" && orderRow.Status != "ready") {
			return fail(consts.CodeConflict, "订单当前不可支付")
		}

		var shift struct{ ID, Status, OpenedBy string }
		e = tx.Ctx(ctx).GetScan(&shift, "SELECT id,status,opened_by FROM shifts WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.ShiftID)
		if errors.Is(e, sql.ErrNoRows) || shift.ID == "" {
			return fail(consts.CodeNotFound, "未找到班次")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定支付关联班次")
		}
		if shift.Status != model.ShiftStatusOpen || shift.OpenedBy != command.ActorID {
			return fail(consts.CodeConflict, "收银员没有本人开启的班次")
		}

		var paymentRows []struct{ ID string }
		e = tx.Ctx(ctx).GetScan(&paymentRows, "SELECT id FROM payment_transactions WHERE tenant_id=? AND store_id=? AND order_id=? AND status='succeeded' FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if e != nil {
			return gerror.Wrap(e, "锁定支付汇总记录")
		}
		var aggregate struct {
			Paid int64 `orm:"paid"`
		}
		e = tx.Ctx(ctx).GetScan(&aggregate, "SELECT COALESCE(SUM(amount),0) paid FROM payment_transactions WHERE tenant_id=? AND store_id=? AND order_id=? AND status='succeeded'", command.TenantID, command.StoreID, command.OrderID)
		if e != nil {
			return gerror.Wrap(e, "汇总支付金额")
		}
		if aggregate.Paid > orderRow.TotalAmount || command.Amount > orderRow.TotalAmount-aggregate.Paid {
			return fail(consts.CodeConflict, "现金支付金额超过订单总额")
		}

		change := command.ReceivedAmount - command.Amount
		payment := model.CashPaymentTransaction{ID: command.TransactionID, TenantID: command.TenantID, StoreID: command.StoreID, OrderID: command.OrderID, PaymentIntentID: command.IntentID, PaymentAttemptID: command.AttemptID, ShiftID: command.ShiftID, TransactionNo: "P-" + command.TransactionID, Channel: model.PayChannelCash, Amount: command.Amount, ReceivedAmount: command.ReceivedAmount, ChangeAmount: change, Status: model.PayStatusSucceeded, CashierUserID: command.ActorID, PaidAt: command.PaidAt}
		_, e = tx.Model(dao.PaymentIntents.Table()).Safe().Ctx(ctx).Data(do.PaymentIntents{Id: command.IntentID, TenantId: command.TenantID, StoreId: command.StoreID, OrderId: command.OrderID, Channel: model.PayChannelCash, RequestedAmount: command.Amount, Status: model.PayStatusSucceeded, CreatedBy: command.ActorID, SucceededAt: gtime.New(command.PaidAt)}).Insert()
		if e != nil {
			return financeWriteError(e, "写入支付意图")
		}
		_, e = tx.Model(dao.PaymentAttempts.Table()).Safe().Ctx(ctx).Data(do.PaymentAttempts{Id: command.AttemptID, TenantId: command.TenantID, StoreId: command.StoreID, PaymentIntentId: command.IntentID, AttemptNo: 1, Status: "succeeded", FailureReason: "", StartedAt: gtime.New(command.PaidAt), FinishedAt: gtime.New(command.PaidAt)}).Insert()
		if e != nil {
			return financeWriteError(e, "写入支付尝试")
		}
		_, e = tx.Model(dao.PaymentTransactions.Table()).Safe().Ctx(ctx).Data(do.PaymentTransactions{Id: payment.ID, TenantId: payment.TenantID, StoreId: payment.StoreID, OrderId: payment.OrderID, PaymentIntentId: payment.PaymentIntentID, PaymentAttemptId: payment.PaymentAttemptID, ShiftId: payment.ShiftID, TransactionNo: payment.TransactionNo, Channel: payment.Channel, Amount: payment.Amount, ReceivedAmount: payment.ReceivedAmount, ChangeAmount: payment.ChangeAmount, Status: payment.Status, CashierUserId: payment.CashierUserID, PaidAt: gtime.New(payment.PaidAt)}).Insert()
		if e != nil {
			return financeWriteError(e, "写入支付交易")
		}
		var sequence struct {
			Value uint64 `orm:"value"`
		}
		e = tx.Ctx(ctx).GetScan(&sequence, "SELECT COALESCE(MAX(sequence_no),0)+1 value FROM cash_movements WHERE tenant_id=? AND store_id=? AND shift_id=?", command.TenantID, command.StoreID, command.ShiftID)
		if e != nil {
			return gerror.Wrap(e, "分配现金流水序号")
		}
		_, e = tx.Model(dao.CashMovements.Table()).Safe().Ctx(ctx).Data(do.CashMovements{Id: command.MovementID, TenantId: command.TenantID, StoreId: command.StoreID, ShiftId: command.ShiftID, SequenceNo: sequence.Value, MovementType: "cash_sale", Amount: command.Amount, PaymentTransactionId: command.TransactionID, Reason: "cash sale", ActorUserId: command.ActorID, RequestId: command.RequestID, OccurredAt: gtime.New(command.PaidAt)}).Insert()
		if e != nil {
			return financeWriteError(e, "写入现金销售流水")
		}
		out = model.CashPaymentResult{Payment: payment}
		if e = insertAudit(ctx, tx, command.TenantID, command.StoreID, command.ActorID, "payment.cash.succeeded", "payment_transaction", command.TransactionID, command.RequestID, nil, out); e != nil {
			return e
		}
		// 本次收款结清且订单已出餐（或无菜品金额单）时自动完成订单。
		if e = autoCompleteOrderIfSettled(ctx, tx, command.TenantID, command.StoreID, command.OrderID, orderRow.Status, orderRow.TotalAmount, aggregate.Paid+command.Amount, command.ActorID, gtime.New(command.PaidAt)); e != nil {
			return e
		}
		// 本次收款后会话内订单全部结清（其余订单已取消/已完成）时自动清台，与微信结算同规则。
		if e = closeDiningSessionIfSettled(ctx, tx, command.TenantID, command.StoreID, orderRow.DiningSessionID, gtime.New(command.PaidAt)); e != nil {
			return e
		}
		body, e := json.Marshal(out)
		if e != nil {
			return gerror.Wrap(e, "编码现金支付响应")
		}
		res, e := tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET status='completed',lease_owner=NULL,lease_expires_at=NULL,resource_type='payment_transaction',resource_id=?,response_code=200,response_body=?,expires_at=DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR) WHERE id=? AND status='processing' AND lease_owner=?", command.TransactionID, string(body), cashPaymentTTLHours, idem.ID, command.TransactionID)
		if e != nil {
			return financeWriteError(e, "完成现金支付请求")
		}
		n, e := res.RowsAffected()
		if e != nil || n != 1 {
			return fail(consts.CodeConflict, "现金支付请求完成状态丢失")
		}
		return nil
	})
	return
}
