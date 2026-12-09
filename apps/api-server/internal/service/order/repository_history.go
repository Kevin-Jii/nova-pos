package order

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

const historyOrderSelectSQL = `
SELECT o.id,o.order_no,o.order_type,o.fulfillment_type,o.source,o.status,o.acceptance_status,o.reject_reason,o.pending_batch_no,o.held,o.guest_count,
       IFNULL(o.dining_session_id,'') dining_session_id,IFNULL(s.table_id,'') table_id,IFNULL(t.code,'') table_code,
       IFNULL(o.created_by,'') created_by,o.created_at,o.subtotal_amount,o.discount_amount,o.service_charge_amount,
       o.packaging_fee_amount,o.tax_amount,o.rounding_amount,o.total_amount,o.note
FROM orders o
LEFT JOIN dining_sessions s ON s.tenant_id=o.tenant_id AND s.store_id=o.store_id AND s.id=o.dining_session_id
LEFT JOIN dining_tables t ON t.tenant_id=o.tenant_id AND t.store_id=o.store_id AND t.id=s.table_id
WHERE o.tenant_id=? AND o.store_id=? AND o.id=?`

type historyOrderHeader struct {
	ID                  string      `orm:"id"`
	OrderNo             string      `orm:"order_no"`
	OrderType           string      `orm:"order_type"`
	FulfillmentType     string      `orm:"fulfillment_type"`
	Source              string      `orm:"source"`
	Status              string      `orm:"status"`
	AcceptanceStatus    string      `orm:"acceptance_status"`
	RejectReason        string      `orm:"reject_reason"`
	PendingBatchNo      uint        `orm:"pending_batch_no"`
	Held                int         `orm:"held"`
	GuestCount          uint        `orm:"guest_count"`
	DiningSessionID     string      `orm:"dining_session_id"`
	TableID             string      `orm:"table_id"`
	TableCode           string      `orm:"table_code"`
	CreatedBy           string      `orm:"created_by"`
	CreatedAt           *gtime.Time `orm:"created_at"`
	SubtotalAmount      int64       `orm:"subtotal_amount"`
	DiscountAmount      int64       `orm:"discount_amount"`
	ServiceChargeAmount int64       `orm:"service_charge_amount"`
	PackagingFeeAmount  int64       `orm:"packaging_fee_amount"`
	TaxAmount           int64       `orm:"tax_amount"`
	RoundingAmount      int64       `orm:"rounding_amount"`
	TotalAmount         int64       `orm:"total_amount"`
	Note                string      `orm:"note"`
}

func (header historyOrderHeader) toDetail(items []model.OrderLine) model.OrderDetail {
	return model.OrderDetail{
		ID: header.ID, OrderNo: header.OrderNo, OrderType: header.OrderType, FulfillmentType: header.FulfillmentType,
		Source: header.Source, Status: header.Status, AcceptanceStatus: header.AcceptanceStatus,
		RejectReason: header.RejectReason, PendingBatchNo: header.PendingBatchNo,
		Held: header.Held != 0, GuestCount: header.GuestCount,
		DiningSessionID: header.DiningSessionID, TableID: header.TableID, TableCode: header.TableCode,
		CreatedBy: header.CreatedBy, CreatedAt: historyTime(header.CreatedAt),
		SubtotalAmount: header.SubtotalAmount, DiscountAmount: header.DiscountAmount,
		ServiceChargeAmount: header.ServiceChargeAmount, PackagingFeeAmount: header.PackagingFeeAmount,
		TaxAmount: header.TaxAmount, RoundingAmount: header.RoundingAmount, TotalAmount: header.TotalAmount,
		Note: header.Note, Items: items,
	}
}

// LoadStoreCalendar 读取门店时区与营业日切换时间。门店不存在时返回空。
func (r *MySQLRepository) LoadStoreCalendar(ctx context.Context, tenantID, storeID string) (*StoreCalendar, error) {
	var row struct {
		ID       string `orm:"id"`
		Timezone string `orm:"timezone"`
		Cutoff   string `orm:"cutoff"`
	}
	err := g.DB().GetScan(ctx, &row, "SELECT id,timezone,TIME_FORMAT(business_day_cutoff,'%H:%i:%s') cutoff FROM stores WHERE tenant_id=? AND id=?", tenantID, storeID)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询门店营业日")
	}
	return &StoreCalendar{Timezone: row.Timezone, Cutoff: row.Cutoff}, nil
}

// ListOrders 按租户和门店分页查询历史订单。调用方必须已经限定租户和门店。
func (r *MySQLRepository) ListOrders(ctx context.Context, tenantID, storeID string, query ListOrdersQuery) (model.OrderPage, error) {
	countSQL, listSQL, countArgs, listArgs := buildOrderListQuery(tenantID, storeID, query)
	var count struct{ Total int }
	if err := g.DB().GetScan(ctx, &count, countSQL, countArgs...); err != nil {
		return model.OrderPage{}, gerror.Wrap(err, "统计历史订单")
	}
	var rows []historyListRow
	if err := g.DB().Ctx(ctx).Raw(listSQL, listArgs...).Scan(&rows); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return model.OrderPage{}, gerror.Wrap(err, "查询历史订单")
	}
	items := make([]model.OrderSummary, 0, len(rows))
	for _, row := range rows {
		items = append(items, row.toSummary())
	}
	return model.OrderPage{Items: items, Page: query.Page, PageSize: query.PageSize, Total: count.Total}, nil
}

type historyListRow struct {
	ID               string      `orm:"id"`
	OrderNo          string      `orm:"order_no"`
	OrderType        string      `orm:"order_type"`
	Source           string      `orm:"source"`
	Status           string      `orm:"status"`
	AcceptanceStatus string      `orm:"acceptance_status"`
	RejectReason     string      `orm:"reject_reason"`
	PendingBatchNo   uint        `orm:"pending_batch_no"`
	Held             int         `orm:"held"`
	GuestCount       uint        `orm:"guest_count"`
	TotalAmount      int64       `orm:"total_amount"`
	CreatedBy        string      `orm:"created_by"`
	CreatedAt        *gtime.Time `orm:"created_at"`
	TableID          string      `orm:"table_id"`
	TableCode        string      `orm:"table_code"`
	PaidAmount       int64       `orm:"paid_amount"`
	RefundedAmount   int64       `orm:"refunded_amount"`
	RefundStatus     string      `orm:"refund_status"`
}

func (row historyListRow) toSummary() model.OrderSummary {
	return model.OrderSummary{
		ID: row.ID, OrderNo: row.OrderNo, OrderType: row.OrderType, Source: row.Source, Status: row.Status,
		AcceptanceStatus: row.AcceptanceStatus, RejectReason: row.RejectReason, PendingBatchNo: row.PendingBatchNo,
		Held: row.Held != 0, CreatedBy: row.CreatedBy, CreatedAt: historyTime(row.CreatedAt),
		TableID: row.TableID, TableCode: row.TableCode, GuestCount: row.GuestCount,
		TotalAmount: row.TotalAmount, PaidAmount: row.PaidAmount, RefundedAmount: row.RefundedAmount,
		RefundStatus: row.RefundStatus,
	}
}

func loadOrderPayments(ctx context.Context, tenantID, storeID, orderID string) ([]model.CashPaymentTransaction, error) {
	var rows []struct {
		ID, TenantID, StoreID, OrderID, PaymentIntentID, PaymentAttemptID, ShiftID string
		TransactionNo, Channel, Status, CashierUserID                              string
		Amount, ReceivedAmount, ChangeAmount                                       int64
		PaidAt                                                                     *gtime.Time
	}
	err := g.DB().Ctx(ctx).Raw(`SELECT id,tenant_id,store_id,order_id,payment_intent_id,payment_attempt_id,shift_id,transaction_no,channel,amount,received_amount,change_amount,status,IFNULL(cashier_user_id,'') cashier_user_id,paid_at FROM payment_transactions WHERE tenant_id=? AND store_id=? AND order_id=? ORDER BY paid_at ASC, id ASC`, tenantID, storeID, orderID).Scan(&rows)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Wrap(err, "查询订单支付")
	}
	out := make([]model.CashPaymentTransaction, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.CashPaymentTransaction{
			ID: row.ID, TenantID: row.TenantID, StoreID: row.StoreID, OrderID: row.OrderID,
			PaymentIntentID: row.PaymentIntentID, PaymentAttemptID: row.PaymentAttemptID, ShiftID: row.ShiftID,
			TransactionNo: row.TransactionNo, Channel: row.Channel, Amount: row.Amount, ReceivedAmount: row.ReceivedAmount,
			ChangeAmount: row.ChangeAmount, Status: row.Status, CashierUserID: row.CashierUserID, PaidAt: historyTime(row.PaidAt),
		})
	}
	return out, nil
}

func loadOrderRefunds(ctx context.Context, tenantID, storeID, orderID string) ([]model.CashRefund, int64, int64, error) {
	var rows []struct {
		ID, TenantID, StoreID, OrderID, PaymentTransactionID string
		RefundNo, Reason, Status, RequestedBy, ApprovedBy    string
		RejectedBy, RejectionReason                          string
		RequestedAmount                                      int64
		RequestedAt, ApprovedAt, RejectedAt, CompletedAt     *gtime.Time
		ChannelStatus, WxRefundID                            string
	}
	err := g.DB().Ctx(ctx).Raw(`SELECT r.id,r.tenant_id,r.store_id,r.order_id,r.payment_transaction_id,r.refund_no,r.requested_amount,r.reason,r.status,COALESCE(r.requested_by,'') requested_by,r.requested_at,COALESCE(r.approved_by,'') approved_by,r.approved_at,COALESCE(r.rejected_by,'') rejected_by,r.rejected_at,r.rejection_reason,r.completed_at,COALESCE(pr.status,'') channel_status,COALESCE(pr.wx_refund_id,'') wx_refund_id FROM refunds r LEFT JOIN payment_refunds pr ON pr.tenant_id=r.tenant_id AND pr.refund_id=r.id WHERE r.tenant_id=? AND r.store_id=? AND r.order_id=? ORDER BY r.requested_at ASC, r.id ASC`, tenantID, storeID, orderID).Scan(&rows)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, 0, 0, gerror.Wrap(err, "查询订单退款")
	}
	out := make([]model.CashRefund, 0, len(rows))
	var completed, reserved int64
	for _, row := range rows {
		item := model.CashRefund{
			ID: row.ID, TenantID: row.TenantID, StoreID: row.StoreID, OrderID: row.OrderID,
			PaymentTransactionID: row.PaymentTransactionID, RefundNo: row.RefundNo, RequestedAmount: row.RequestedAmount,
			Reason: row.Reason, Status: row.Status, RequestedBy: row.RequestedBy, RequestedAt: historyTime(row.RequestedAt),
			ApprovedBy: row.ApprovedBy, ApprovedAt: historyTimePtr(row.ApprovedAt), RejectedBy: row.RejectedBy,
			RejectedAt: historyTimePtr(row.RejectedAt), RejectionReason: row.RejectionReason, CompletedAt: historyTimePtr(row.CompletedAt),
			ChannelStatus: row.ChannelStatus, WxRefundID: row.WxRefundID,
		}
		out = append(out, item)
		if row.Status == model.RefundStatusCompleted {
			completed += row.RequestedAmount
		}
		if row.Status == model.RefundStatusPending || row.Status == model.RefundStatusApproved || row.Status == model.RefundStatusCompleted {
			reserved += row.RequestedAmount
		}
	}
	return out, completed, reserved, nil
}

func loadOrderEvents(ctx context.Context, tenantID, storeID, orderID string) ([]model.OrderTimelineEvent, error) {
	var rows []struct {
		ID, EventType, FromStatus, ToStatus, ActorUserID, RequestID string
		SequenceNo                                                  uint64
		CreatedAt                                                   *gtime.Time
	}
	err := g.DB().Ctx(ctx).Raw(`SELECT id,sequence_no,event_type,IFNULL(from_status,'') from_status,IFNULL(to_status,'') to_status,IFNULL(actor_user_id,'') actor_user_id,request_id,created_at FROM order_events WHERE tenant_id=? AND store_id=? AND order_id=? ORDER BY sequence_no ASC`, tenantID, storeID, orderID).Scan(&rows)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Wrap(err, "查询订单事件")
	}
	out := make([]model.OrderTimelineEvent, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.OrderTimelineEvent{
			ID: row.ID, SequenceNo: row.SequenceNo, EventType: row.EventType, FromStatus: row.FromStatus,
			ToStatus: row.ToStatus, ActorUserID: row.ActorUserID, RequestID: row.RequestID, CreatedAt: historyTime(row.CreatedAt),
		})
	}
	return out, nil
}

func loadOrderReturns(ctx context.Context, tenantID, storeID, orderID string) ([]model.OrderItemReturnView, error) {
	var rows []struct {
		ID, OrderItemID, ProductName, Reason, ReturnedBy string
		Quantity                                         uint
		ReturnAmount                                     int64
		ReturnedAt                                       *gtime.Time
	}
	err := g.DB().Ctx(ctx).Raw(`SELECT r.id,r.order_item_id,i.product_name,r.quantity,r.return_amount,r.reason,IFNULL(r.returned_by,'') returned_by,r.returned_at FROM order_item_returns r JOIN order_items i ON i.tenant_id=r.tenant_id AND i.store_id=r.store_id AND i.order_id=r.order_id AND i.id=r.order_item_id WHERE r.tenant_id=? AND r.store_id=? AND r.order_id=? ORDER BY r.returned_at ASC, r.id ASC`, tenantID, storeID, orderID).Scan(&rows)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Wrap(err, "查询退菜记录")
	}
	out := make([]model.OrderItemReturnView, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.OrderItemReturnView{
			ID: row.ID, OrderItemID: row.OrderItemID, ProductName: row.ProductName, Quantity: row.Quantity,
			ReturnAmount: row.ReturnAmount, Reason: row.Reason, ReturnedBy: row.ReturnedBy, ReturnedAt: historyTime(row.ReturnedAt),
		})
	}
	return out, nil
}

func succeededPaymentAmount(payments []model.CashPaymentTransaction) int64 {
	var total int64
	for _, payment := range payments {
		if payment.Status == "succeeded" {
			total += payment.Amount
		}
	}
	return total
}

func refundableAmount(paid, reserved int64) int64 {
	if reserved >= paid || paid <= 0 {
		return 0
	}
	return paid - reserved
}

func historyTime(value *gtime.Time) time.Time {
	if value == nil {
		return time.Time{}
	}
	return value.Time
}

func historyTimePtr(value *gtime.Time) *time.Time {
	if value == nil {
		return nil
	}
	instant := value.Time
	return &instant
}
