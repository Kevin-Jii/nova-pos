package finance

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"time"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"

	mysqlDriver "github.com/go-sql-driver/mysql"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/oklog/ulid/v2"
)

const (
	cashPaymentOperation        = "payment.cash"
	cashRefundRequestOperation  = "refund.cash.request"
	cashRefundDecideOperation   = "refund.decide"
	cashRefundCompleteOperation = "refund.cash.complete"
	cashPaymentTTLHours         = 24
)

type MySQLRepository struct{}

func NewMySQLRepository() *MySQLRepository { return &MySQLRepository{} }

var _ Repository = (*MySQLRepository)(nil)

func (r *MySQLRepository) ListAuditEvents(ctx context.Context, tenantID, storeID string, in ListAuditEventsInput) (model.AuditEventPage, error) {
	query := dao.AuditEvents.Ctx(ctx).Where(do.AuditEvents{TenantId: tenantID, StoreId: storeID})
	if in.Action != "" {
		query = query.Where("action", in.Action)
	}
	if in.ResourceType != "" {
		query = query.Where("resource_type", in.ResourceType)
	}
	if in.ResourceID != "" {
		query = query.Where("resource_id", in.ResourceID)
	}
	if in.RequestID != "" {
		query = query.Where("request_id", in.RequestID)
	}
	total, err := query.Count()
	if err != nil {
		return model.AuditEventPage{}, gerror.Wrap(err, "count audit events")
	}
	var rows []struct {
		ID, TenantID, StoreID, ActorUserID, Action string
		ResourceType, ResourceID, RequestID        string
		BeforeData, AfterData, IPAddress           string
		CreatedAt                                  *gtime.Time
	}
	if err = query.Fields("id,tenant_id,store_id,COALESCE(actor_user_id,'') actor_user_id,action,resource_type,resource_id,request_id,before_data,after_data,ip_address,created_at").Order("created_at DESC,id DESC").Page(in.Page, in.PageSize).Scan(&rows); err != nil {
		return model.AuditEventPage{}, gerror.Wrap(err, "query audit events")
	}
	items := make([]model.AuditEvent, 0, len(rows))
	for _, row := range rows {
		items = append(items, model.AuditEvent{ID: row.ID, TenantID: row.TenantID, StoreID: row.StoreID, ActorUserID: row.ActorUserID, Action: row.Action, ResourceType: row.ResourceType, ResourceID: row.ResourceID, RequestID: row.RequestID, BeforeData: json.RawMessage(row.BeforeData), AfterData: json.RawMessage(row.AfterData), IPAddress: row.IPAddress, CreatedAt: toTime(row.CreatedAt)})
	}
	return model.AuditEventPage{Items: items, Page: in.Page, PageSize: in.PageSize, Total: total}, nil
}

func (r *MySQLRepository) ListDrawers(ctx context.Context, tenantID, storeID string) ([]model.CashDrawer, error) {
	var rows []struct {
		ID, TenantID, StoreID, Code, Name, DeviceID string
		Status                                      uint
		CreatedAt, UpdatedAt                        *gtime.Time
	}
	if err := dao.CashDrawers.Ctx(ctx).Fields("id,tenant_id,store_id,code,name,device_id,status,created_at,updated_at").Where(do.CashDrawers{TenantId: tenantID, StoreId: storeID}).Order("code ASC,id ASC").Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "list cash drawers")
	}
	out := make([]model.CashDrawer, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.CashDrawer{ID: row.ID, TenantID: row.TenantID, StoreID: row.StoreID, Code: row.Code, Name: row.Name, DeviceID: row.DeviceID, Status: row.Status, CreatedAt: toTime(row.CreatedAt), UpdatedAt: toTime(row.UpdatedAt)})
	}
	return out, nil
}
func (r *MySQLRepository) CreateDrawer(ctx context.Context, value model.CashDrawer, actorID, requestID string) error {
	return dao.CashDrawers.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err := tx.Model(dao.CashDrawers.Table()).Safe().Ctx(ctx).Data(do.CashDrawers{Id: value.ID, TenantId: value.TenantID, StoreId: value.StoreID, Code: value.Code, Name: value.Name, DeviceId: value.DeviceID, Status: value.Status}).Insert()
		if err != nil {
			return financeWriteError(err, "insert cash drawer")
		}
		return insertAudit(ctx, tx, value.TenantID, value.StoreID, actorID, "cash_drawer.created", "cash_drawer", value.ID, requestID, nil, value)
	})
}
func (r *MySQLRepository) OpenShift(ctx context.Context, value model.Shift, requestID string) error {
	return dao.Shifts.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var drawer struct {
			ID     string `orm:"id"`
			Status uint   `orm:"status"`
		}
		err := tx.Ctx(ctx).GetScan(&drawer, "SELECT id,status FROM cash_drawers WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", value.TenantID, value.StoreID, value.DrawerID)
		if errors.Is(err, sql.ErrNoRows) || drawer.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "cash drawer not found")
		}
		if err != nil {
			return gerror.Wrap(err, "lock cash drawer")
		}
		if drawer.Status != model.CashDrawerActive {
			return gerror.NewCode(consts.CodeConflict, "cash drawer is disabled")
		}
		// Explicit columns intentionally omit generated active_drawer_id.
		_, err = tx.Ctx(ctx).Exec("INSERT INTO shifts (id,tenant_id,store_id,drawer_id,shift_no,status,opened_by,opened_at,opening_float_amount,note) VALUES (?,?,?,?,?,'open',?,?,?,?)", value.ID, value.TenantID, value.StoreID, value.DrawerID, value.ShiftNo, value.OpenedBy, value.OpenedAt, value.OpeningFloatAmount, value.Note)
		if err != nil {
			return financeWriteError(err, "insert open shift")
		}
		if value.OpeningFloatAmount > 0 {
			_, err = tx.Ctx(ctx).Exec("INSERT INTO cash_movements (id,tenant_id,store_id,shift_id,sequence_no,movement_type,amount,reason,actor_user_id,request_id,occurred_at) VALUES (?,?,?,?,1,'opening_float',?,?,?,?,?)", ulid.Make().String(), value.TenantID, value.StoreID, value.ID, value.OpeningFloatAmount, "opening float", value.OpenedBy, requestID, value.OpenedAt)
			if err != nil {
				return financeWriteError(err, "insert opening float movement")
			}
		}
		return insertAudit(ctx, tx, value.TenantID, value.StoreID, value.OpenedBy, "shift.opened", "shift", value.ID, requestID, nil, value)
	})
}
func (r *MySQLRepository) CloseShift(ctx context.Context, tenantID, storeID, shiftID, actorID string, actual int64, note, requestID string, closedAt time.Time) (out *model.Shift, err error) {
	err = dao.Shifts.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var row struct {
			ID, TenantID, StoreID, DrawerID, ShiftNo, Status, OpenedBy, Note string
			OpenedAt, CreatedAt, UpdatedAt                                   *gtime.Time
			OpeningFloatAmount                                               int64 `orm:"opening_float_amount"`
		}
		e := tx.Ctx(ctx).GetScan(&row, "SELECT id,tenant_id,store_id,drawer_id,shift_no,status,opened_by,opened_at,opening_float_amount,note,created_at,updated_at FROM shifts WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", tenantID, storeID, shiftID)
		if errors.Is(e, sql.ErrNoRows) || row.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "shift not found")
		}
		if e != nil {
			return gerror.Wrap(e, "lock shift")
		}
		if row.Status != model.ShiftStatusOpen {
			return gerror.NewCode(consts.CodeConflict, "shift is not open")
		}
		var aggregate struct {
			Expected int64 `orm:"expected"`
		}
		e = tx.Ctx(ctx).GetScan(&aggregate, "SELECT COALESCE(SUM(amount),0) expected FROM cash_movements WHERE tenant_id=? AND store_id=? AND shift_id=?", tenantID, storeID, shiftID)
		if e != nil {
			return gerror.Wrap(e, "sum shift cash movements")
		}
		variance := actual - aggregate.Expected
		_, e = tx.Ctx(ctx).Exec("UPDATE shifts SET status='closed',closed_by=?,closed_at=?,expected_cash_amount=?,actual_cash_amount=?,variance_amount=?,note=? WHERE tenant_id=? AND store_id=? AND id=? AND status='open'", actorID, closedAt, aggregate.Expected, actual, variance, note, tenantID, storeID, shiftID)
		if e != nil {
			return financeWriteError(e, "update closed shift")
		}
		expectedValue, actualValue, varianceValue := aggregate.Expected, actual, variance
		out = &model.Shift{ID: row.ID, TenantID: row.TenantID, StoreID: row.StoreID, DrawerID: row.DrawerID, ShiftNo: row.ShiftNo, Status: model.ShiftStatusClosed, OpenedBy: row.OpenedBy, OpenedAt: toTime(row.OpenedAt), OpeningFloatAmount: row.OpeningFloatAmount, ClosedBy: actorID, ClosedAt: &closedAt, ExpectedCashAmount: &expectedValue, ActualCashAmount: &actualValue, VarianceAmount: &varianceValue, Note: note, CreatedAt: toTime(row.CreatedAt), UpdatedAt: closedAt}
		before := model.Shift{ID: row.ID, TenantID: row.TenantID, StoreID: row.StoreID, DrawerID: row.DrawerID, ShiftNo: row.ShiftNo, Status: row.Status, OpenedBy: row.OpenedBy, OpenedAt: toTime(row.OpenedAt), OpeningFloatAmount: row.OpeningFloatAmount, Note: row.Note}
		return insertAudit(ctx, tx, tenantID, storeID, actorID, "shift.closed", "shift", shiftID, requestID, before, out)
	})
	return
}
func (r *MySQLRepository) CreateCashPayment(ctx context.Context, command model.CashPaymentCommand) (out model.CashPaymentResult, err error) {
	err = dao.PaymentTransactions.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// Lock order is deliberately idempotency -> order -> shift -> payment aggregate.
		_, e := tx.Ctx(ctx).Exec("INSERT INTO idempotency_requests (id,tenant_id,store_id,operation,request_id,request_sha256,status,lease_owner,lease_expires_at,expires_at) VALUES (?,?,?,?,?,?,'processing',?,DATE_ADD(UTC_TIMESTAMP(3),INTERVAL 30 SECOND),DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR)) ON DUPLICATE KEY UPDATE id=id", ulid.Make().String(), command.TenantID, command.StoreID, cashPaymentOperation, command.RequestID, command.RequestSHA256, command.TransactionID, cashPaymentTTLHours)
		if e != nil {
			return financeWriteError(e, "claim cash payment request")
		}
		var idem struct {
			ID, StoreID, RequestSHA256, Status, LeaseOwner, ResponseBody string
		}
		e = tx.Ctx(ctx).GetScan(&idem, "SELECT id,store_id,request_sha256,status,lease_owner,response_body FROM idempotency_requests WHERE tenant_id=? AND operation=? AND request_id=? FOR UPDATE", command.TenantID, cashPaymentOperation, command.RequestID)
		if e != nil {
			return gerror.Wrap(e, "lock cash payment request")
		}
		if idem.StoreID != command.StoreID || idem.RequestSHA256 != command.RequestSHA256 {
			return gerror.NewCode(consts.CodeConflict, "idempotency key was already used for another request")
		}
		if idem.Status == "completed" {
			if e = json.Unmarshal([]byte(idem.ResponseBody), &out); e != nil {
				return gerror.WrapCode(consts.CodeInternal, e, "decode cash payment replay")
			}
			out.Idempotent = true
			return nil
		}
		if idem.Status != "processing" || idem.LeaseOwner != command.TransactionID {
			return gerror.NewCode(consts.CodeConflict, "cash payment request is still processing")
		}

		var orderRow struct {
			ID, Status  string
			Held        uint
			TotalAmount int64 `orm:"total_amount"`
		}
		e = tx.Ctx(ctx).GetScan(&orderRow, "SELECT id,status,held,total_amount FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if errors.Is(e, sql.ErrNoRows) || orderRow.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "order not found")
		}
		if e != nil {
			return gerror.Wrap(e, "lock payment order")
		}
		if orderRow.Held != 0 || (orderRow.Status != "confirmed" && orderRow.Status != "preparing" && orderRow.Status != "ready") {
			return gerror.NewCode(consts.CodeConflict, "order is not payable")
		}

		var shift struct{ ID, Status, OpenedBy string }
		e = tx.Ctx(ctx).GetScan(&shift, "SELECT id,status,opened_by FROM shifts WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.ShiftID)
		if errors.Is(e, sql.ErrNoRows) || shift.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "shift not found")
		}
		if e != nil {
			return gerror.Wrap(e, "lock payment shift")
		}
		if shift.Status != model.ShiftStatusOpen || shift.OpenedBy != command.ActorID {
			return gerror.NewCode(consts.CodeConflict, "cashier does not own an open shift")
		}

		var paymentRows []struct{ ID string }
		e = tx.Ctx(ctx).GetScan(&paymentRows, "SELECT id FROM payment_transactions WHERE tenant_id=? AND store_id=? AND order_id=? AND status='succeeded' FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if e != nil {
			return gerror.Wrap(e, "lock payment aggregate rows")
		}
		var aggregate struct {
			Paid int64 `orm:"paid"`
		}
		e = tx.Ctx(ctx).GetScan(&aggregate, "SELECT COALESCE(SUM(amount),0) paid FROM payment_transactions WHERE tenant_id=? AND store_id=? AND order_id=? AND status='succeeded'", command.TenantID, command.StoreID, command.OrderID)
		if e != nil {
			return gerror.Wrap(e, "sum payment aggregate")
		}
		if aggregate.Paid > orderRow.TotalAmount || command.Amount > orderRow.TotalAmount-aggregate.Paid {
			return gerror.NewCode(consts.CodeConflict, "cash payment exceeds order total")
		}

		change := command.ReceivedAmount - command.Amount
		payment := model.CashPaymentTransaction{ID: command.TransactionID, TenantID: command.TenantID, StoreID: command.StoreID, OrderID: command.OrderID, PaymentIntentID: command.IntentID, PaymentAttemptID: command.AttemptID, ShiftID: command.ShiftID, TransactionNo: "P-" + command.TransactionID, Channel: "cash", Amount: command.Amount, ReceivedAmount: command.ReceivedAmount, ChangeAmount: change, Status: "succeeded", CashierUserID: command.ActorID, PaidAt: command.PaidAt}
		_, e = tx.Model(dao.PaymentIntents.Table()).Safe().Ctx(ctx).Data(do.PaymentIntents{Id: command.IntentID, TenantId: command.TenantID, StoreId: command.StoreID, OrderId: command.OrderID, Channel: "cash", RequestedAmount: command.Amount, Status: "succeeded", CreatedBy: command.ActorID, SucceededAt: gtime.New(command.PaidAt)}).Insert()
		if e != nil {
			return financeWriteError(e, "insert payment intent")
		}
		_, e = tx.Model(dao.PaymentAttempts.Table()).Safe().Ctx(ctx).Data(do.PaymentAttempts{Id: command.AttemptID, TenantId: command.TenantID, StoreId: command.StoreID, PaymentIntentId: command.IntentID, AttemptNo: 1, Status: "succeeded", FailureReason: "", StartedAt: gtime.New(command.PaidAt), FinishedAt: gtime.New(command.PaidAt)}).Insert()
		if e != nil {
			return financeWriteError(e, "insert payment attempt")
		}
		_, e = tx.Model(dao.PaymentTransactions.Table()).Safe().Ctx(ctx).Data(do.PaymentTransactions{Id: payment.ID, TenantId: payment.TenantID, StoreId: payment.StoreID, OrderId: payment.OrderID, PaymentIntentId: payment.PaymentIntentID, PaymentAttemptId: payment.PaymentAttemptID, ShiftId: payment.ShiftID, TransactionNo: payment.TransactionNo, Channel: payment.Channel, Amount: payment.Amount, ReceivedAmount: payment.ReceivedAmount, ChangeAmount: payment.ChangeAmount, Status: payment.Status, CashierUserId: payment.CashierUserID, PaidAt: gtime.New(payment.PaidAt)}).Insert()
		if e != nil {
			return financeWriteError(e, "insert payment transaction")
		}
		var sequence struct {
			Value uint64 `orm:"value"`
		}
		e = tx.Ctx(ctx).GetScan(&sequence, "SELECT COALESCE(MAX(sequence_no),0)+1 value FROM cash_movements WHERE tenant_id=? AND store_id=? AND shift_id=?", command.TenantID, command.StoreID, command.ShiftID)
		if e != nil {
			return gerror.Wrap(e, "allocate cash movement sequence")
		}
		_, e = tx.Model(dao.CashMovements.Table()).Safe().Ctx(ctx).Data(do.CashMovements{Id: command.MovementID, TenantId: command.TenantID, StoreId: command.StoreID, ShiftId: command.ShiftID, SequenceNo: sequence.Value, MovementType: "cash_sale", Amount: command.Amount, PaymentTransactionId: command.TransactionID, Reason: "cash sale", ActorUserId: command.ActorID, RequestId: command.RequestID, OccurredAt: gtime.New(command.PaidAt)}).Insert()
		if e != nil {
			return financeWriteError(e, "insert cash sale movement")
		}
		out = model.CashPaymentResult{Payment: payment}
		if e = insertAudit(ctx, tx, command.TenantID, command.StoreID, command.ActorID, "payment.cash.succeeded", "payment_transaction", command.TransactionID, command.RequestID, nil, out); e != nil {
			return e
		}
		body, e := json.Marshal(out)
		if e != nil {
			return gerror.Wrap(e, "encode cash payment response")
		}
		res, e := tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET status='completed',lease_owner=NULL,lease_expires_at=NULL,resource_type='payment_transaction',resource_id=?,response_code=200,response_body=?,expires_at=DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR) WHERE id=? AND status='processing' AND lease_owner=?", command.TransactionID, string(body), cashPaymentTTLHours, idem.ID, command.TransactionID)
		if e != nil {
			return financeWriteError(e, "complete cash payment request")
		}
		n, e := res.RowsAffected()
		if e != nil || n != 1 {
			return gerror.NewCode(consts.CodeConflict, "cash payment request completion was lost")
		}
		return nil
	})
	return
}

type refundRow struct {
	ID, TenantID, StoreID, OrderID, PaymentTransactionID string
	RefundNo, Reason, Status, RequestedBy                string
	ApprovedBy, RejectedBy, RejectionReason              string
	RequestedAmount                                      int64
	RequestedAt, ApprovedAt, RejectedAt, CompletedAt     *gtime.Time
}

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

func claimFinanceRequest(ctx context.Context, tx gdb.TX, operation, owner, tenantID, storeID, requestID, requestHash string) (string, string, bool, error) {
	_, err := tx.Ctx(ctx).Exec("INSERT INTO idempotency_requests (id,tenant_id,store_id,operation,request_id,request_sha256,status,lease_owner,lease_expires_at,expires_at) VALUES (?,?,?,?,?,?,'processing',?,DATE_ADD(UTC_TIMESTAMP(3),INTERVAL 30 SECOND),DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR)) ON DUPLICATE KEY UPDATE id=id", ulid.Make().String(), tenantID, storeID, operation, requestID, requestHash, owner, cashPaymentTTLHours)
	if err != nil {
		return "", "", false, financeWriteError(err, "claim finance request")
	}
	var row struct{ ID, StoreID, RequestSHA256, Status, LeaseOwner, ResponseBody string }
	if err = tx.Ctx(ctx).GetScan(&row, "SELECT id,store_id,request_sha256,status,lease_owner,response_body FROM idempotency_requests WHERE tenant_id=? AND operation=? AND request_id=? FOR UPDATE", tenantID, operation, requestID); err != nil {
		return "", "", false, gerror.Wrap(err, "lock finance request")
	}
	if row.StoreID != storeID || row.RequestSHA256 != requestHash {
		return "", "", false, gerror.NewCode(consts.CodeConflict, "idempotency key was already used for another request")
	}
	if row.Status == "completed" {
		return row.ID, row.ResponseBody, true, nil
	}
	if row.Status != "processing" || row.LeaseOwner != owner {
		return "", "", false, gerror.NewCode(consts.CodeConflict, "finance request is still processing")
	}
	return row.ID, "", false, nil
}

func completeFinanceRequest(ctx context.Context, tx gdb.TX, idemID, owner, resourceType, resourceID string, response any) error {
	body, err := json.Marshal(response)
	if err != nil {
		return gerror.Wrap(err, "encode finance response")
	}
	result, err := tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET status='completed',lease_owner=NULL,lease_expires_at=NULL,resource_type=?,resource_id=?,response_code=200,response_body=?,expires_at=DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR) WHERE id=? AND status='processing' AND lease_owner=?", resourceType, resourceID, string(body), cashPaymentTTLHours, idemID, owner)
	if err != nil {
		return financeWriteError(err, "complete finance request")
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return gerror.NewCode(consts.CodeConflict, "finance request completion was lost")
	}
	return nil
}

func lockRefundAggregate(ctx context.Context, tx gdb.TX, tenantID, storeID, paymentID string) (int64, error) {
	var rows []struct {
		ID              string
		RequestedAmount int64 `orm:"requested_amount"`
	}
	if err := tx.Ctx(ctx).GetScan(&rows, "SELECT id,requested_amount FROM refunds WHERE tenant_id=? AND store_id=? AND payment_transaction_id=? AND status IN ('pending','approved','completed') FOR UPDATE", tenantID, storeID, paymentID); err != nil {
		return 0, gerror.Wrap(err, "lock refund aggregate")
	}
	var total int64
	for _, row := range rows {
		if row.RequestedAmount <= 0 || total > math.MaxInt64-row.RequestedAmount {
			return 0, gerror.NewCode(consts.CodeConflict, "refund aggregate is invalid")
		}
		total += row.RequestedAmount
	}
	return total, nil
}

func (r *MySQLRepository) RequestCashRefund(ctx context.Context, command model.CashRefundCommand) (out model.CashRefundResult, err error) {
	err = dao.Refunds.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		idemID, body, replay, e := claimFinanceRequest(ctx, tx, cashRefundRequestOperation, command.RefundID, command.TenantID, command.StoreID, command.RequestID, command.RequestSHA256)
		if e != nil {
			return e
		}
		if replay {
			if e = json.Unmarshal([]byte(body), &out); e != nil {
				return gerror.Wrap(e, "decode refund request replay")
			}
			out.Idempotent = true
			return nil
		}
		var order struct{ ID string }
		e = tx.Ctx(ctx).GetScan(&order, "SELECT id FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if errors.Is(e, sql.ErrNoRows) || order.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "order not found")
		}
		if e != nil {
			return gerror.Wrap(e, "lock refund order")
		}
		var payment struct {
			ID, OrderID, Channel, Status string
			Amount                       int64
		}
		e = tx.Ctx(ctx).GetScan(&payment, "SELECT id,order_id,channel,status,amount FROM payment_transactions WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.PaymentTransactionID)
		if errors.Is(e, sql.ErrNoRows) || payment.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "payment transaction not found")
		}
		if e != nil {
			return gerror.Wrap(e, "lock refund payment")
		}
		if payment.OrderID != command.OrderID || payment.Channel != "cash" || payment.Status != "succeeded" {
			return gerror.NewCode(consts.CodeConflict, "payment is not refundable")
		}
		reserved, e := lockRefundAggregate(ctx, tx, command.TenantID, command.StoreID, payment.ID)
		if e != nil {
			return e
		}
		if reserved > payment.Amount || command.Amount > payment.Amount-reserved {
			return gerror.NewCode(consts.CodeConflict, "cash refund exceeds refundable payment amount")
		}
		refund := model.CashRefund{ID: command.RefundID, TenantID: command.TenantID, StoreID: command.StoreID, OrderID: command.OrderID, PaymentTransactionID: payment.ID, RefundNo: "R-" + command.RefundID, RequestedAmount: command.Amount, Reason: command.Reason, Status: model.RefundStatusPending, RequestedBy: command.ActorID, RequestedAt: command.At}
		_, e = tx.Model(dao.Refunds.Table()).Safe().Ctx(ctx).Data(do.Refunds{Id: refund.ID, TenantId: refund.TenantID, StoreId: refund.StoreID, OrderId: refund.OrderID, PaymentTransactionId: refund.PaymentTransactionID, RefundNo: refund.RefundNo, RequestedAmount: refund.RequestedAmount, Reason: refund.Reason, Status: refund.Status, RequestedBy: refund.RequestedBy, RequestedAt: gtime.New(refund.RequestedAt), RejectionReason: ""}).Insert()
		if e != nil {
			return financeWriteError(e, "insert refund request")
		}
		out = model.CashRefundResult{Refund: refund}
		if e = insertAudit(ctx, tx, command.TenantID, command.StoreID, command.ActorID, "refund.cash.requested", "refund", refund.ID, command.RequestID, nil, out); e != nil {
			return e
		}
		return completeFinanceRequest(ctx, tx, idemID, command.RefundID, "refund", refund.ID, out)
	})
	return
}

func (r *MySQLRepository) DecideCashRefund(ctx context.Context, command model.CashRefundDecisionCommand) (out model.CashRefundResult, err error) {
	var located struct{ OrderID, PaymentTransactionID string }
	if err = dao.Refunds.Ctx(ctx).Fields("order_id,payment_transaction_id").Where(do.Refunds{TenantId: command.TenantID, StoreId: command.StoreID, Id: command.RefundID}).Scan(&located); err != nil {
		return out, gerror.Wrap(err, "locate refund decision")
	}
	if located.OrderID == "" {
		return out, gerror.NewCode(consts.CodeNotFound, "refund not found")
	}
	owner := ulid.Make().String()
	err = dao.Refunds.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		idemID, body, replay, e := claimFinanceRequest(ctx, tx, cashRefundDecideOperation, owner, command.TenantID, command.StoreID, command.RequestID, command.RequestSHA256)
		if e != nil {
			return e
		}
		if replay {
			if e = json.Unmarshal([]byte(body), &out); e != nil {
				return gerror.Wrap(e, "decode refund decision replay")
			}
			out.Idempotent = true
			return nil
		}
		var order struct{ ID string }
		e = tx.Ctx(ctx).GetScan(&order, "SELECT id FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, located.OrderID)
		if e != nil {
			return gerror.Wrap(e, "lock decision order")
		}
		var payment struct{ ID, OrderID string }
		e = tx.Ctx(ctx).GetScan(&payment, "SELECT id,order_id FROM payment_transactions WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, located.PaymentTransactionID)
		if errors.Is(e, sql.ErrNoRows) || payment.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "payment transaction not found")
		}
		if e != nil {
			return gerror.Wrap(e, "lock decision payment")
		}
		if payment.OrderID != located.OrderID {
			return gerror.NewCode(consts.CodeConflict, "refund ownership changed")
		}
		if _, e = lockRefundAggregate(ctx, tx, command.TenantID, command.StoreID, located.PaymentTransactionID); e != nil {
			return e
		}
		var row refundRow
		e = tx.Ctx(ctx).GetScan(&row, "SELECT id,tenant_id,store_id,order_id,payment_transaction_id,refund_no,requested_amount,reason,status,requested_by,requested_at,COALESCE(approved_by,'') approved_by,approved_at,COALESCE(rejected_by,'') rejected_by,rejected_at,rejection_reason,completed_at FROM refunds WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.RefundID)
		if e != nil {
			return gerror.Wrap(e, "lock refund decision")
		}
		if row.OrderID != located.OrderID || row.PaymentTransactionID != located.PaymentTransactionID {
			return gerror.NewCode(consts.CodeConflict, "refund ownership changed")
		}
		if row.Status != model.RefundStatusPending {
			return gerror.NewCode(consts.CodeConflict, "refund is not pending")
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
			return financeWriteError(e, "update refund decision")
		}
		if affected, rowsErr := updateResult.RowsAffected(); rowsErr != nil || affected != 1 {
			return gerror.NewCode(consts.CodeConflict, "refund decision update was lost")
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

func (r *MySQLRepository) CompleteCashRefund(ctx context.Context, command model.CashRefundCommand) (out model.CashRefundCompletionResult, err error) {
	var located struct{ OrderID, PaymentTransactionID string }
	if err = dao.Refunds.Ctx(ctx).Fields("order_id,payment_transaction_id").Where(do.Refunds{TenantId: command.TenantID, StoreId: command.StoreID, Id: command.RefundID}).Scan(&located); err != nil {
		return out, gerror.Wrap(err, "locate refund completion")
	}
	if located.OrderID == "" {
		return out, gerror.NewCode(consts.CodeNotFound, "refund not found")
	}
	err = dao.RefundTransactions.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		idemID, body, replay, e := claimFinanceRequest(ctx, tx, cashRefundCompleteOperation, command.TransactionID, command.TenantID, command.StoreID, command.RequestID, command.RequestSHA256)
		if e != nil {
			return e
		}
		if replay {
			if e = json.Unmarshal([]byte(body), &out); e != nil {
				return gerror.Wrap(e, "decode refund completion replay")
			}
			out.Idempotent = true
			return nil
		}
		var order struct{ ID string }
		e = tx.Ctx(ctx).GetScan(&order, "SELECT id FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, located.OrderID)
		if e != nil {
			return gerror.Wrap(e, "lock completion order")
		}
		var shift struct{ ID, Status, OpenedBy string }
		e = tx.Ctx(ctx).GetScan(&shift, "SELECT id,status,opened_by FROM shifts WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.ShiftID)
		if errors.Is(e, sql.ErrNoRows) || shift.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "shift not found")
		}
		if e != nil {
			return gerror.Wrap(e, "lock completion shift")
		}
		if shift.Status != model.ShiftStatusOpen || shift.OpenedBy != command.ActorID {
			return gerror.NewCode(consts.CodeConflict, "cashier does not own an open shift")
		}
		var payment struct {
			ID, OrderID, Status, Channel string
			Amount                       int64
		}
		e = tx.Ctx(ctx).GetScan(&payment, "SELECT id,order_id,status,channel,amount FROM payment_transactions WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, located.PaymentTransactionID)
		if errors.Is(e, sql.ErrNoRows) || payment.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "payment transaction not found")
		}
		if e != nil {
			return gerror.Wrap(e, "lock completion payment")
		}
		if payment.OrderID != located.OrderID {
			return gerror.NewCode(consts.CodeConflict, "refund ownership changed")
		}
		if payment.Status != "succeeded" || payment.Channel != "cash" {
			return gerror.NewCode(consts.CodeConflict, "payment is not refundable")
		}
		if _, e = lockRefundAggregate(ctx, tx, command.TenantID, command.StoreID, payment.ID); e != nil {
			return e
		}
		var row refundRow
		e = tx.Ctx(ctx).GetScan(&row, "SELECT id,tenant_id,store_id,order_id,payment_transaction_id,refund_no,requested_amount,reason,status,requested_by,requested_at,COALESCE(approved_by,'') approved_by,approved_at,COALESCE(rejected_by,'') rejected_by,rejected_at,rejection_reason,completed_at FROM refunds WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.RefundID)
		if e != nil {
			return gerror.Wrap(e, "lock refund completion")
		}
		if row.OrderID != located.OrderID || row.PaymentTransactionID != located.PaymentTransactionID {
			return gerror.NewCode(consts.CodeConflict, "refund ownership changed")
		}
		if row.Status != model.RefundStatusApproved {
			return gerror.NewCode(consts.CodeConflict, "refund is not approved")
		}
		before := refundModel(row)
		transaction := model.CashRefundTransaction{ID: command.TransactionID, TenantID: command.TenantID, StoreID: command.StoreID, RefundID: command.RefundID, PaymentTransactionID: payment.ID, ShiftID: command.ShiftID, TransactionNo: "RT-" + command.TransactionID, Channel: "cash", Amount: row.RequestedAmount, Status: "succeeded", HandledBy: command.ActorID, ProcessedAt: command.At}
		_, e = tx.Model(dao.RefundTransactions.Table()).Safe().Ctx(ctx).Data(do.RefundTransactions{Id: transaction.ID, TenantId: transaction.TenantID, StoreId: transaction.StoreID, RefundId: transaction.RefundID, PaymentTransactionId: transaction.PaymentTransactionID, ShiftId: transaction.ShiftID, TransactionNo: transaction.TransactionNo, Channel: transaction.Channel, Amount: transaction.Amount, Status: transaction.Status, HandledBy: transaction.HandledBy, ProcessedAt: gtime.New(transaction.ProcessedAt), FailureReason: ""}).Insert()
		if e != nil {
			return financeWriteError(e, "insert refund transaction")
		}
		var seq struct {
			Value uint64 `orm:"value"`
		}
		if e = tx.Ctx(ctx).GetScan(&seq, "SELECT COALESCE(MAX(sequence_no),0)+1 value FROM cash_movements WHERE tenant_id=? AND store_id=? AND shift_id=?", command.TenantID, command.StoreID, command.ShiftID); e != nil {
			return gerror.Wrap(e, "allocate refund movement sequence")
		}
		_, e = tx.Model(dao.CashMovements.Table()).Safe().Ctx(ctx).Data(do.CashMovements{Id: command.MovementID, TenantId: command.TenantID, StoreId: command.StoreID, ShiftId: command.ShiftID, SequenceNo: seq.Value, MovementType: "cash_refund", Amount: -row.RequestedAmount, RefundTransactionId: transaction.ID, Reason: row.Reason, ActorUserId: command.ActorID, RequestId: command.RequestID, OccurredAt: gtime.New(command.At)}).Insert()
		if e != nil {
			return financeWriteError(e, "insert cash refund movement")
		}
		updateResult, e := tx.Ctx(ctx).Exec("UPDATE refunds SET status='completed',completed_at=? WHERE tenant_id=? AND store_id=? AND id=? AND status='approved'", command.At, command.TenantID, command.StoreID, command.RefundID)
		if e != nil {
			return financeWriteError(e, "complete refund")
		}
		if affected, rowsErr := updateResult.RowsAffected(); rowsErr != nil || affected != 1 {
			return gerror.NewCode(consts.CodeConflict, "refund completion update was lost")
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

func insertAudit(ctx context.Context, tx gdb.TX, tenantID, storeID, actorID, action, resourceType, resourceID, requestID string, before, after any) error {
	var beforeJSON, afterJSON []byte
	var err error
	if before != nil {
		beforeJSON, err = json.Marshal(before)
		if err != nil {
			return gerror.Wrap(err, "encode audit before data")
		}
	}
	if after != nil {
		afterJSON, err = json.Marshal(after)
		if err != nil {
			return gerror.Wrap(err, "encode audit after data")
		}
	}
	_, err = tx.Model(dao.AuditEvents.Table()).Safe().Ctx(ctx).Data(do.AuditEvents{Id: ulid.Make().String(), TenantId: tenantID, StoreId: storeID, ActorUserId: actorID, Action: action, ResourceType: resourceType, ResourceId: resourceID, RequestId: requestID, BeforeData: nullableJSON(beforeJSON), AfterData: nullableJSON(afterJSON)}).Insert()
	return financeWriteError(err, "insert audit event")
}
func nullableJSON(value []byte) any {
	if len(value) == 0 {
		return nil
	}
	return string(value)
}
func financeWriteError(err error, message string) error {
	if err == nil {
		return nil
	}
	var my *mysqlDriver.MySQLError
	if errors.As(err, &my) {
		switch my.Number {
		case 1062:
			return gerror.WrapCode(consts.CodeConflict, err, message)
		case 1451, 1452:
			return gerror.WrapCode(consts.CodeNotFound, err, message)
		case 3819:
			return gerror.WrapCode(consts.CodeInvalidRequest, err, message)
		}
	}
	return gerror.Wrap(err, message)
}
func toTime(value *gtime.Time) time.Time {
	if value == nil {
		return time.Time{}
	}
	return value.Time
}
