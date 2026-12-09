package finance

// 现金退款仓储（班次退款三段流）：退款上下文、申请、审批与完成（自 repository_mysql.go 拆分）。

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/oklog/ulid/v2"
)

const refundSelectSQL = "SELECT id,tenant_id,store_id,order_id,payment_transaction_id,refund_no,requested_amount,reason,status,COALESCE(requested_by,'') requested_by,requested_at,COALESCE(approved_by,'') approved_by,approved_at,COALESCE(rejected_by,'') rejected_by,rejected_at,rejection_reason,completed_at FROM refunds"

type refundRow struct {
	ID, TenantID, StoreID, OrderID, PaymentTransactionID string
	RefundNo, Reason, Status, RequestedBy                string
	ApprovedBy, RejectedBy, RejectionReason              string
	RequestedAmount                                      int64
	RequestedAt, ApprovedAt, RejectedAt, CompletedAt     *gtime.Time
}

// refundModel 把退款查询行转换为业务模型。
func refundModel(row refundRow) model.CashRefund {
	out := model.CashRefund{ID: row.ID, TenantID: row.TenantID, StoreID: row.StoreID, OrderID: row.OrderID, PaymentTransactionID: row.PaymentTransactionID, RefundNo: row.RefundNo, RequestedAmount: row.RequestedAmount, Reason: row.Reason, Status: row.Status, RequestedBy: row.RequestedBy, RequestedAt: toTime(row.RequestedAt), ApprovedBy: row.ApprovedBy, RejectedBy: row.RejectedBy, RejectionReason: row.RejectionReason}
	if row.ApprovedAt != nil {
		v := row.ApprovedAt.Time
		out.ApprovedAt = &v
	}
	if row.RejectedAt != nil {
		v := row.RejectedAt.Time
		out.RejectedAt = &v
	}
	if row.CompletedAt != nil {
		v := row.CompletedAt.Time
		out.CompletedAt = &v
	}
	return out
}

// GetOrderCashRefundContext 读取订单上已成功的现金支付，并按待审批、已批准和已完成退款计算可退余额。
func (r *MySQLRepository) GetOrderCashRefundContext(ctx context.Context, tenantID, storeID, orderID string) (model.OrderCashRefundContext, error) {
	var order struct {
		ID      string
		OrderNo string `orm:"order_no"`
		Status  string
	}
	err := g.DB().GetScan(ctx, &order, "SELECT id,order_no,status FROM orders WHERE tenant_id=? AND store_id=? AND id=?", tenantID, storeID, orderID)
	if errors.Is(err, sql.ErrNoRows) || order.ID == "" {
		return model.OrderCashRefundContext{}, fail(consts.CodeNotFound, "未找到订单")
	}
	if err != nil {
		return model.OrderCashRefundContext{}, gerror.Wrap(err, "查询退款订单")
	}
	var store struct {
		ID       string
		Required int `orm:"refund_approval_required"`
	}
	err = g.DB().GetScan(ctx, &store, "SELECT id,refund_approval_required FROM stores WHERE tenant_id=? AND id=?", tenantID, storeID)
	if errors.Is(err, sql.ErrNoRows) || store.ID == "" {
		return model.OrderCashRefundContext{}, fail(consts.CodeNotFound, "未找到门店")
	}
	if err != nil {
		return model.OrderCashRefundContext{}, gerror.Wrap(err, "查询退款审批配置")
	}
	var payments []struct {
		ID     string
		Amount int64
	}
	if err = g.DB().Ctx(ctx).Raw("SELECT id,amount FROM payment_transactions WHERE tenant_id=? AND store_id=? AND order_id=? AND channel='cash' AND status='succeeded' ORDER BY paid_at ASC, id ASC", tenantID, storeID, orderID).Scan(&payments); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return model.OrderCashRefundContext{}, gerror.Wrap(err, "查询可退现金支付")
	}
	var refunds []refundRow
	if err = g.DB().Ctx(ctx).Raw(refundSelectSQL+" WHERE tenant_id=? AND store_id=? AND order_id=? ORDER BY requested_at ASC, id ASC", tenantID, storeID, orderID).Scan(&refunds); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return model.OrderCashRefundContext{}, gerror.Wrap(err, "查询订单现金退款")
	}
	grouped := make(map[string][]model.CashRefund, len(payments))
	reserved := make(map[string]int64, len(payments))
	for _, row := range refunds {
		item := refundModel(row)
		grouped[row.PaymentTransactionID] = append(grouped[row.PaymentTransactionID], item)
		if row.Status != model.RefundStatusPending && row.Status != model.RefundStatusApproved && row.Status != model.RefundStatusCompleted {
			continue
		}
		next, addErr := addReservedAmount(reserved[row.PaymentTransactionID], row.RequestedAmount)
		if addErr != nil {
			return model.OrderCashRefundContext{}, addErr
		}
		reserved[row.PaymentTransactionID] = next
	}
	out := model.OrderCashRefundContext{OrderID: order.ID, OrderNo: order.OrderNo, Status: order.Status, RefundApprovalRequired: store.Required != 0, Payments: make([]model.CashRefundablePayment, 0, len(payments))}
	for _, payment := range payments {
		held := reserved[payment.ID]
		refundable := payment.Amount - held
		if held > payment.Amount {
			refundable = 0
		}
		items := grouped[payment.ID]
		if items == nil {
			items = make([]model.CashRefund, 0)
		}
		out.Payments = append(out.Payments, model.CashRefundablePayment{PaymentTransactionID: payment.ID, Channel: model.PayChannelCash, Amount: payment.Amount, ReservedAmount: held, RefundableAmount: refundable, Refunds: items})
	}
	return out, nil
}

// ListCashRefunds 按状态分页查询门店现金退款。未指定状态时只返回待审批和已批准。
func (r *MySQLRepository) ListCashRefunds(ctx context.Context, tenantID, storeID string, in ListCashRefundsInput) (model.CashRefundPage, error) {
	args := []any{tenantID, storeID}
	where := " WHERE tenant_id=? AND store_id=?"
	if in.Status != "" {
		where += " AND status=?"
		args = append(args, in.Status)
	} else {
		where += " AND status IN ('pending','approved')"
	}
	var count struct{ Total int }
	if err := g.DB().GetScan(ctx, &count, "SELECT COUNT(1) total FROM refunds"+where, args...); err != nil {
		return model.CashRefundPage{}, gerror.Wrap(err, "统计现金退款")
	}
	queryArgs := append(append([]any(nil), args...), in.PageSize, (in.Page-1)*in.PageSize)
	var rows []refundRow
	if err := g.DB().Ctx(ctx).Raw(refundSelectSQL+where+" ORDER BY requested_at DESC, id DESC LIMIT ? OFFSET ?", queryArgs...).Scan(&rows); err != nil {
		return model.CashRefundPage{}, gerror.Wrap(err, "查询现金退款")
	}
	items := make([]model.CashRefund, 0, len(rows))
	for _, row := range rows {
		items = append(items, refundModel(row))
	}
	return model.CashRefundPage{Items: items, Page: in.Page, PageSize: in.PageSize, Total: count.Total}, nil
}

// addReservedAmount 安全累加已占用的退款金额，溢出时拒绝。
func addReservedAmount(total, amount int64) (int64, error) {
	if amount <= 0 || total > math.MaxInt64-amount {
		return 0, fail(consts.CodeConflict, "退款汇总数据无效")
	}
	return total + amount, nil
}

// claimFinanceRequest 插入或查询资金操作的幂等请求，已完成则返回可回放的响应体。
func claimFinanceRequest(ctx context.Context, tx gdb.TX, operation, owner, tenantID, storeID, requestID, requestHash string) (string, string, bool, error) {
	_, err := tx.Ctx(ctx).Exec("INSERT INTO idempotency_requests (id,tenant_id,store_id,operation,request_id,request_sha256,status,lease_owner,lease_expires_at,expires_at) VALUES (?,?,?,?,?,?,'processing',?,DATE_ADD(UTC_TIMESTAMP(3),INTERVAL 30 SECOND),DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR)) ON DUPLICATE KEY UPDATE id=id", ulid.Make().String(), tenantID, storeID, operation, requestID, requestHash, owner, cashPaymentTTLHours)
	if err != nil {
		return "", "", false, financeWriteError(err, "占用资金操作请求")
	}
	var row struct{ ID, StoreID, RequestSHA256, Status, LeaseOwner, ResponseBody string }
	if err = tx.Ctx(ctx).GetScan(&row, "SELECT id,store_id,request_sha256,status,lease_owner,response_body FROM idempotency_requests WHERE tenant_id=? AND operation=? AND request_id=? FOR UPDATE", tenantID, operation, requestID); err != nil {
		return "", "", false, gerror.Wrap(err, "锁定资金操作请求")
	}
	if row.StoreID != storeID || row.RequestSHA256 != requestHash {
		return "", "", false, fail(consts.CodeConflict, "幂等键已被其他请求使用")
	}
	if row.Status == "completed" {
		return row.ID, row.ResponseBody, true, nil
	}
	if row.Status != "processing" || row.LeaseOwner != owner {
		return "", "", false, fail(consts.CodeConflict, "资金操作请求仍在处理中")
	}
	return row.ID, "", false, nil
}

// completeFinanceRequest 把资金操作响应写入幂等请求并标记为已完成。
func completeFinanceRequest(ctx context.Context, tx gdb.TX, idemID, owner, resourceType, resourceID string, response any) error {
	body, err := json.Marshal(response)
	if err != nil {
		return gerror.Wrap(err, "编码资金操作响应")
	}
	result, err := tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET status='completed',lease_owner=NULL,lease_expires_at=NULL,resource_type=?,resource_id=?,response_code=200,response_body=?,expires_at=DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR) WHERE id=? AND status='processing' AND lease_owner=?", resourceType, resourceID, string(body), cashPaymentTTLHours, idemID, owner)
	if err != nil {
		return financeWriteError(err, "完成资金操作请求")
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return fail(consts.CodeConflict, "资金操作请求完成状态丢失")
	}
	return nil
}

// lockRefundAggregate 锁定同一笔支付下的退款记录，用于汇总已申请金额。
func lockRefundAggregate(ctx context.Context, tx gdb.TX, tenantID, storeID, paymentID string) (int64, error) {
	var rows []struct {
		ID              string
		RequestedAmount int64 `orm:"requested_amount"`
	}
	if err := tx.Ctx(ctx).GetScan(&rows, "SELECT id,requested_amount FROM refunds WHERE tenant_id=? AND store_id=? AND payment_transaction_id=? AND status IN ('pending','approved','completed') FOR UPDATE", tenantID, storeID, paymentID); err != nil {
		return 0, gerror.Wrap(err, "锁定退款汇总记录")
	}
	var total int64
	for _, row := range rows {
		if row.RequestedAmount <= 0 || total > math.MaxInt64-row.RequestedAmount {
			return 0, fail(consts.CodeConflict, "退款汇总数据无效")
		}
		total += row.RequestedAmount
	}
	return total, nil
}

// loadRefundApprovalRequired 锁定门店行并读取退款是否需要审批。缺省为需要审批。
func loadRefundApprovalRequired(ctx context.Context, tx gdb.TX, tenantID, storeID string) (bool, error) {
	var row struct {
		ID       string `orm:"id"`
		Required int    `orm:"refund_approval_required"`
	}
	err := tx.Ctx(ctx).GetScan(&row, "SELECT id,refund_approval_required FROM stores WHERE tenant_id=? AND id=? FOR UPDATE", tenantID, storeID)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return true, fail(consts.CodeNotFound, "未找到门店")
	}
	if err != nil {
		return true, gerror.Wrap(err, "查询退款审批配置")
	}
	return row.Required != 0, nil
}

// RequestCashRefund 在事务中占用幂等键并创建现金退款申请。是否直接批准由门店配置决定。
func (r *MySQLRepository) RequestCashRefund(ctx context.Context, command model.CashRefundCommand) (out model.CashRefundResult, err error) {
	if command.PlatformActorID != "" {
		return out, fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	err = dao.Refunds.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		idemID, body, replay, e := claimFinanceRequest(ctx, tx, cashRefundRequestOperation, command.RefundID, command.TenantID, command.StoreID, command.RequestID, command.RequestSHA256)
		if e != nil {
			return e
		}
		if replay {
			if e = json.Unmarshal([]byte(body), &out); e != nil {
				return gerror.Wrap(e, "解码退款请求重放响应")
			}
			out.Idempotent = true
			return nil
		}
		var order struct{ ID string }
		e = tx.Ctx(ctx).GetScan(&order, "SELECT id FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if errors.Is(e, sql.ErrNoRows) || order.ID == "" {
			return fail(consts.CodeNotFound, "未找到订单")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定退款关联订单")
		}
		var payment struct {
			ID, OrderID, Channel, Status string
			Amount                       int64
		}
		e = tx.Ctx(ctx).GetScan(&payment, "SELECT id,order_id,channel,status,amount FROM payment_transactions WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.PaymentTransactionID)
		if errors.Is(e, sql.ErrNoRows) || payment.ID == "" {
			return fail(consts.CodeNotFound, "未找到支付交易")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定退款关联支付")
		}
		if payment.OrderID != command.OrderID || payment.Channel != model.PayChannelCash || payment.Status != model.PayStatusSucceeded {
			return fail(consts.CodeConflict, "支付当前不可退款")
		}
		reserved, e := lockRefundAggregate(ctx, tx, command.TenantID, command.StoreID, payment.ID)
		if e != nil {
			return e
		}
		if reserved > payment.Amount || command.Amount > payment.Amount-reserved {
			return fail(consts.CodeConflict, "现金退款金额超过可退支付金额")
		}
		approvalRequired, e := loadRefundApprovalRequired(ctx, tx, command.TenantID, command.StoreID)
		if e != nil {
			return e
		}
		status := initialRefundStatus(approvalRequired, command.ActorID)
		refund := model.CashRefund{ID: command.RefundID, TenantID: command.TenantID, StoreID: command.StoreID, OrderID: command.OrderID, PaymentTransactionID: payment.ID, RefundNo: "R-" + command.RefundID, RequestedAmount: command.Amount, Reason: command.Reason, Status: status, RequestedBy: command.ActorID, RequestedAt: command.At}
		approvedBy := any(nil)
		var approvedAt *gtime.Time
		if status == model.RefundStatusApproved {
			approvedBy = command.ActorID
			approvedAt = gtime.New(command.At)
			refund.ApprovedBy = command.ActorID
			at := command.At
			refund.ApprovedAt = &at
		}
		_, e = tx.Model(dao.Refunds.Table()).Safe().Ctx(ctx).Data(do.Refunds{Id: refund.ID, TenantId: refund.TenantID, StoreId: refund.StoreID, OrderId: refund.OrderID, PaymentTransactionId: refund.PaymentTransactionID, RefundNo: refund.RefundNo, RequestedAmount: refund.RequestedAmount, Reason: refund.Reason, Status: refund.Status, RequestedBy: refund.RequestedBy, RequestedAt: gtime.New(refund.RequestedAt), ApprovedBy: approvedBy, ApprovedAt: approvedAt, RejectionReason: ""}).Insert()
		if e != nil {
			return financeWriteError(e, "写入退款请求")
		}
		out = model.CashRefundResult{Refund: refund}
		action := "refund.cash.requested"
		if status == model.RefundStatusApproved {
			action = "refund.cash.auto_approved"
		}
		if e = insertAudit(ctx, tx, command.TenantID, command.StoreID, command.ActorID, action, "refund", refund.ID, command.RequestID, nil, out); e != nil {
			return e
		}
		return completeFinanceRequest(ctx, tx, idemID, command.RefundID, "refund", refund.ID, out)
	})
	return
}

// DecideCashRefund 在事务中批准或驳回退款申请，并写入相应审计。
func (r *MySQLRepository) DecideCashRefund(ctx context.Context, command model.CashRefundDecisionCommand) (out model.CashRefundResult, err error) {
	if command.PlatformActorID != "" {
		return out, fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	var located struct{ OrderID, PaymentTransactionID string }
	if err = dao.Refunds.Ctx(ctx).Fields("order_id,payment_transaction_id").Where(do.Refunds{TenantId: command.TenantID, StoreId: command.StoreID, Id: command.RefundID}).Scan(&located); err != nil {
		return out, gerror.Wrap(err, "定位退款审批记录")
	}
	if located.OrderID == "" {
		return out, fail(consts.CodeNotFound, "未找到退款")
	}
	owner := ulid.Make().String()
	err = dao.Refunds.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		idemID, body, replay, e := claimFinanceRequest(ctx, tx, cashRefundDecideOperation, owner, command.TenantID, command.StoreID, command.RequestID, command.RequestSHA256)
		if e != nil {
			return e
		}
		if replay {
			if e = json.Unmarshal([]byte(body), &out); e != nil {
				return gerror.Wrap(e, "解码退款审批重放响应")
			}
			out.Idempotent = true
			return nil
		}
		var order struct{ ID string }
		e = tx.Ctx(ctx).GetScan(&order, "SELECT id FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, located.OrderID)
		if e != nil {
			return gerror.Wrap(e, "锁定退款审批关联订单")
		}
		var payment struct{ ID, OrderID string }
		e = tx.Ctx(ctx).GetScan(&payment, "SELECT id,order_id FROM payment_transactions WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, located.PaymentTransactionID)
		if errors.Is(e, sql.ErrNoRows) || payment.ID == "" {
			return fail(consts.CodeNotFound, "未找到支付交易")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定退款审批关联支付")
		}
		if payment.OrderID != located.OrderID {
			return fail(consts.CodeConflict, "退款归属已变更")
		}
		if _, e = lockRefundAggregate(ctx, tx, command.TenantID, command.StoreID, located.PaymentTransactionID); e != nil {
			return e
		}
		var row refundRow
		e = tx.Ctx(ctx).GetScan(&row, "SELECT id,tenant_id,store_id,order_id,payment_transaction_id,refund_no,requested_amount,reason,status,requested_by,requested_at,COALESCE(approved_by,'') approved_by,approved_at,COALESCE(rejected_by,'') rejected_by,rejected_at,rejection_reason,completed_at FROM refunds WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.RefundID)
		if e != nil {
			return gerror.Wrap(e, "锁定退款审批记录")
		}
		if row.OrderID != located.OrderID || row.PaymentTransactionID != located.PaymentTransactionID {
			return fail(consts.CodeConflict, "退款归属已变更")
		}
		if row.Status != model.RefundStatusPending {
			return fail(consts.CodeConflict, "退款不处于待审批状态")
		}
		before := refundModel(row)
		var updateResult sql.Result
		if command.Approve {
			updateResult, e = tx.Ctx(ctx).Exec("UPDATE refunds SET status='approved',approved_by=?,approved_at=? WHERE tenant_id=? AND store_id=? AND id=? AND status='pending'", command.ActorID, command.At, command.TenantID, command.StoreID, command.RefundID)
			row.Status = model.RefundStatusApproved
			row.ApprovedBy = command.ActorID
			row.ApprovedAt = gtime.New(command.At)
		} else {
			updateResult, e = tx.Ctx(ctx).Exec("UPDATE refunds SET status='rejected',rejected_by=?,rejected_at=?,rejection_reason=? WHERE tenant_id=? AND store_id=? AND id=? AND status='pending'", command.ActorID, command.At, command.RejectionReason, command.TenantID, command.StoreID, command.RefundID)
			row.Status = model.RefundStatusRejected
			row.RejectedBy = command.ActorID
			row.RejectedAt = gtime.New(command.At)
			row.RejectionReason = command.RejectionReason
		}
		if e != nil {
			return financeWriteError(e, "更新退款审批结果")
		}
		if affected, rowsErr := updateResult.RowsAffected(); rowsErr != nil || affected != 1 {
			return fail(consts.CodeConflict, "退款审批状态更新丢失")
		}
		out = model.CashRefundResult{Refund: refundModel(row)}
		action := "refund.cash.rejected"
		if command.Approve {
			action = "refund.cash.approved"
		}
		if e = insertAudit(ctx, tx, command.TenantID, command.StoreID, command.ActorID, action, "refund", command.RefundID, command.RequestID, before, out); e != nil {
			return e
		}
		return completeFinanceRequest(ctx, tx, idemID, owner, "refund", command.RefundID, out)
	})
	return
}

// CompleteCashRefund 在事务中完成已批准退款，登记退款流水并更新支付状态。
func (r *MySQLRepository) CompleteCashRefund(ctx context.Context, command model.CashRefundCommand) (out model.CashRefundCompletionResult, err error) {
	if command.PlatformActorID != "" {
		return out, fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	var located struct{ OrderID, PaymentTransactionID string }
	if err = dao.Refunds.Ctx(ctx).Fields("order_id,payment_transaction_id").Where(do.Refunds{TenantId: command.TenantID, StoreId: command.StoreID, Id: command.RefundID}).Scan(&located); err != nil {
		return out, gerror.Wrap(err, "定位退款完成记录")
	}
	if located.OrderID == "" {
		return out, fail(consts.CodeNotFound, "未找到退款")
	}
	err = dao.RefundTransactions.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		idemID, body, replay, e := claimFinanceRequest(ctx, tx, cashRefundCompleteOperation, command.TransactionID, command.TenantID, command.StoreID, command.RequestID, command.RequestSHA256)
		if e != nil {
			return e
		}
		if replay {
			if e = json.Unmarshal([]byte(body), &out); e != nil {
				return gerror.Wrap(e, "解码退款完成重放响应")
			}
			out.Idempotent = true
			return nil
		}
		var order struct{ ID string }
		e = tx.Ctx(ctx).GetScan(&order, "SELECT id FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, located.OrderID)
		if e != nil {
			return gerror.Wrap(e, "锁定退款完成关联订单")
		}
		var shift struct{ ID, Status, OpenedBy string }
		e = tx.Ctx(ctx).GetScan(&shift, "SELECT id,status,opened_by FROM shifts WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.ShiftID)
		if errors.Is(e, sql.ErrNoRows) || shift.ID == "" {
			return fail(consts.CodeNotFound, "未找到班次")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定退款完成关联班次")
		}
		if shift.Status != model.ShiftStatusOpen || shift.OpenedBy != command.ActorID {
			return fail(consts.CodeConflict, "收银员没有本人开启的班次")
		}
		var payment struct {
			ID, OrderID, Status, Channel string
			Amount                       int64
		}
		e = tx.Ctx(ctx).GetScan(&payment, "SELECT id,order_id,status,channel,amount FROM payment_transactions WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, located.PaymentTransactionID)
		if errors.Is(e, sql.ErrNoRows) || payment.ID == "" {
			return fail(consts.CodeNotFound, "未找到支付交易")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定退款完成关联支付")
		}
		if payment.OrderID != located.OrderID {
			return fail(consts.CodeConflict, "退款归属已变更")
		}
		if payment.Status != model.PayStatusSucceeded || payment.Channel != model.PayChannelCash {
			return fail(consts.CodeConflict, "支付当前不可退款")
		}
		if _, e = lockRefundAggregate(ctx, tx, command.TenantID, command.StoreID, payment.ID); e != nil {
			return e
		}
		var row refundRow
		e = tx.Ctx(ctx).GetScan(&row, "SELECT id,tenant_id,store_id,order_id,payment_transaction_id,refund_no,requested_amount,reason,status,requested_by,requested_at,COALESCE(approved_by,'') approved_by,approved_at,COALESCE(rejected_by,'') rejected_by,rejected_at,rejection_reason,completed_at FROM refunds WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.RefundID)
		if e != nil {
			return gerror.Wrap(e, "锁定退款完成记录")
		}
		if row.OrderID != located.OrderID || row.PaymentTransactionID != located.PaymentTransactionID {
			return fail(consts.CodeConflict, "退款归属已变更")
		}
		if row.Status != model.RefundStatusApproved {
			return fail(consts.CodeConflict, "退款未获批准")
		}
		before := refundModel(row)
		transaction := model.CashRefundTransaction{ID: command.TransactionID, TenantID: command.TenantID, StoreID: command.StoreID, RefundID: command.RefundID, PaymentTransactionID: payment.ID, ShiftID: command.ShiftID, TransactionNo: "RT-" + command.TransactionID, Channel: model.PayChannelCash, Amount: row.RequestedAmount, Status: model.PayStatusSucceeded, HandledBy: command.ActorID, ProcessedAt: command.At}
		_, e = tx.Model(dao.RefundTransactions.Table()).Safe().Ctx(ctx).Data(do.RefundTransactions{Id: transaction.ID, TenantId: transaction.TenantID, StoreId: transaction.StoreID, RefundId: transaction.RefundID, PaymentTransactionId: transaction.PaymentTransactionID, ShiftId: transaction.ShiftID, TransactionNo: transaction.TransactionNo, Channel: transaction.Channel, Amount: transaction.Amount, Status: transaction.Status, HandledBy: transaction.HandledBy, ProcessedAt: gtime.New(transaction.ProcessedAt), FailureReason: ""}).Insert()
		if e != nil {
			return financeWriteError(e, "写入退款交易")
		}
		var seq struct {
			Value uint64 `orm:"value"`
		}
		if e = tx.Ctx(ctx).GetScan(&seq, "SELECT COALESCE(MAX(sequence_no),0)+1 value FROM cash_movements WHERE tenant_id=? AND store_id=? AND shift_id=?", command.TenantID, command.StoreID, command.ShiftID); e != nil {
			return gerror.Wrap(e, "分配退款流水序号")
		}
		_, e = tx.Model(dao.CashMovements.Table()).Safe().Ctx(ctx).Data(do.CashMovements{Id: command.MovementID, TenantId: command.TenantID, StoreId: command.StoreID, ShiftId: command.ShiftID, SequenceNo: seq.Value, MovementType: "cash_refund", Amount: -row.RequestedAmount, RefundTransactionId: transaction.ID, Reason: row.Reason, ActorUserId: command.ActorID, RequestId: command.RequestID, OccurredAt: gtime.New(command.At)}).Insert()
		if e != nil {
			return financeWriteError(e, "写入现金退款流水")
		}
		updateResult, e := tx.Ctx(ctx).Exec("UPDATE refunds SET status='completed',completed_at=? WHERE tenant_id=? AND store_id=? AND id=? AND status='approved'", command.At, command.TenantID, command.StoreID, command.RefundID)
		if e != nil {
			return financeWriteError(e, "完成退款")
		}
		if affected, rowsErr := updateResult.RowsAffected(); rowsErr != nil || affected != 1 {
			return fail(consts.CodeConflict, "退款完成状态更新丢失")
		}
		row.Status = model.RefundStatusCompleted
		row.CompletedAt = gtime.New(command.At)
		out = model.CashRefundCompletionResult{Refund: refundModel(row), Transaction: transaction}
		if e = insertAudit(ctx, tx, command.TenantID, command.StoreID, command.ActorID, "refund.cash.completed", "refund", command.RefundID, command.RequestID, before, out); e != nil {
			return e
		}
		return completeFinanceRequest(ctx, tx, idemID, command.TransactionID, "refund", command.RefundID, out)
	})
	return
}
