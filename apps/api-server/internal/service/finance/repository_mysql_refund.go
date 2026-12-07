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
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/oklog/ulid/v2"
)

const (
	orderRefundRequestOperation   = "refund.order.request"
	wechatRefundCompleteOperation = "refund.wechat.complete"
)

// refundItemAggregate 是菜品行在未拒绝退款单中的已退汇总（数量与金额）。
type refundItemAggregate struct {
	Quantity uint
	Amount   int64
}

// refundLineAmount 按剩余比例计算本次退某行菜品的金额：退满剩余数量时取全部剩余金额，
// 保证同一行分多次退完时合计恰好等于行金额，不产生分币漂移。
func refundLineAmount(totalAmount, refundedAmount int64, quantity, refundedQty, wantQty uint) int64 {
	remainingQty := quantity - refundedQty
	remainingAmount := totalAmount - refundedAmount
	if remainingQty == 0 || remainingAmount <= 0 {
		return 0
	}
	if wantQty >= remainingQty {
		return remainingAmount
	}
	return remainingAmount * int64(wantQty) / int64(remainingQty)
}

// loadOrderItemAggregates 汇总订单各菜品行已被未拒绝退款单占用的数量与金额。
func loadOrderItemAggregates(ctx context.Context, tx gdb.TX, tenantID, orderID string) (map[string]refundItemAggregate, error) {
	var rows []struct {
		OrderItemID string `orm:"order_item_id"`
		Quantity    uint   `orm:"quantity"`
		Amount      int64  `orm:"amount"`
	}
	err := tx.Ctx(ctx).GetScan(&rows, `SELECT ri.order_item_id, SUM(ri.quantity) quantity, SUM(ri.amount) amount
		FROM refund_items ri
		JOIN refunds r ON r.tenant_id = ri.tenant_id AND r.id = ri.refund_id
		WHERE ri.tenant_id = ? AND ri.order_id = ? AND r.status IN ('pending','approved','completed')
		GROUP BY ri.order_item_id`, tenantID, orderID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Wrap(err, "汇总菜品已退数量")
	}
	out := make(map[string]refundItemAggregate, len(rows))
	for _, row := range rows {
		out[row.OrderItemID] = refundItemAggregate{Quantity: row.Quantity, Amount: row.Amount}
	}
	return out, nil
}

type orderItemRow struct {
	ID          string
	ProductName string `orm:"product_name"`
	SKUName     string `orm:"sku_name"`
	Status      string
	Quantity    uint
	TotalAmount int64 `orm:"total_amount"`
}

// GetOrderRefundContext 读取订单全部渠道的已成功支付与菜品可退数量（历史订单退款入口用）。
// 与现金专用上下文的区别：不按渠道过滤支付，并附带每行菜品的已退/可退数量。
func (r *MySQLRepository) GetOrderRefundContext(ctx context.Context, tenantID, storeID, orderID string) (model.OrderRefundContext, error) {
	var order struct {
		ID          string
		OrderNo     string `orm:"order_no"`
		Status      string
		TotalAmount int64 `orm:"total_amount"`
	}
	err := g.DB().GetScan(ctx, &order, "SELECT id,order_no,status,total_amount FROM orders WHERE tenant_id=? AND store_id=? AND id=?", tenantID, storeID, orderID)
	if errors.Is(err, sql.ErrNoRows) || order.ID == "" {
		return model.OrderRefundContext{}, fail(consts.CodeNotFound, "未找到订单")
	}
	if err != nil {
		return model.OrderRefundContext{}, gerror.Wrap(err, "查询退款订单")
	}
	var store struct {
		ID       string
		Required int `orm:"refund_approval_required"`
	}
	err = g.DB().GetScan(ctx, &store, "SELECT id,refund_approval_required FROM stores WHERE tenant_id=? AND id=?", tenantID, storeID)
	if errors.Is(err, sql.ErrNoRows) || store.ID == "" {
		return model.OrderRefundContext{}, fail(consts.CodeNotFound, "未找到门店")
	}
	if err != nil {
		return model.OrderRefundContext{}, gerror.Wrap(err, "查询退款审批配置")
	}
	var payments []struct {
		ID      string
		Channel string
		Amount  int64
	}
	if err = g.DB().Ctx(ctx).Raw("SELECT id,channel,amount FROM payment_transactions WHERE tenant_id=? AND store_id=? AND order_id=? AND status='succeeded' ORDER BY paid_at ASC, id ASC", tenantID, storeID, orderID).Scan(&payments); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return model.OrderRefundContext{}, gerror.Wrap(err, "查询可退支付")
	}
	var refunds []refundRow
	if err = g.DB().Ctx(ctx).Raw(refundSelectSQL+" WHERE tenant_id=? AND store_id=? AND order_id=? ORDER BY requested_at ASC, id ASC", tenantID, storeID, orderID).Scan(&refunds); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return model.OrderRefundContext{}, gerror.Wrap(err, "查询订单退款")
	}
	grouped := make(map[string][]model.CashRefund, len(payments))
	reserved := make(map[string]int64, len(payments))
	for _, row := range refunds {
		grouped[row.PaymentTransactionID] = append(grouped[row.PaymentTransactionID], refundModel(row))
		if row.Status != model.RefundStatusPending && row.Status != model.RefundStatusApproved && row.Status != model.RefundStatusCompleted {
			continue
		}
		next, addErr := addReservedAmount(reserved[row.PaymentTransactionID], row.RequestedAmount)
		if addErr != nil {
			return model.OrderRefundContext{}, addErr
		}
		reserved[row.PaymentTransactionID] = next
	}
	// 合并微信退款渠道状态（现金退款无渠道记录，字段留空）。
	if len(refunds) > 0 {
		var channels []struct {
			RefundID   string `orm:"refund_id"`
			Status     string
			WxRefundID string `orm:"wx_refund_id"`
		}
		if err = g.DB().Ctx(ctx).Raw("SELECT refund_id,status,COALESCE(wx_refund_id,'') wx_refund_id FROM payment_refunds WHERE tenant_id=? AND order_id=?", tenantID, orderID).Scan(&channels); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return model.OrderRefundContext{}, gerror.Wrap(err, "查询微信退款渠道状态")
		}
		type refundChannel struct{ Status, WxRefundID string }
		channelByRefund := make(map[string]refundChannel, len(channels))
		for _, ch := range channels {
			channelByRefund[ch.RefundID] = refundChannel{Status: ch.Status, WxRefundID: ch.WxRefundID}
		}
		for paymentID, items := range grouped {
			for i := range items {
				if ch, ok := channelByRefund[items[i].ID]; ok {
					items[i].ChannelStatus = ch.Status
					items[i].WxRefundID = ch.WxRefundID
				}
			}
			grouped[paymentID] = items
		}
	}
	out := model.OrderRefundContext{OrderID: order.ID, OrderNo: order.OrderNo, Status: order.Status, TotalAmount: order.TotalAmount, RefundApprovalRequired: store.Required != 0, Payments: make([]model.CashRefundablePayment, 0, len(payments)), Items: make([]model.OrderRefundItem, 0)}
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
		out.Payments = append(out.Payments, model.CashRefundablePayment{PaymentTransactionID: payment.ID, Channel: payment.Channel, Amount: payment.Amount, ReservedAmount: held, RefundableAmount: refundable, Refunds: items})
	}
	var itemRows []orderItemRow
	if err = g.DB().Ctx(ctx).Raw("SELECT id,product_name,sku_name,status,quantity,total_amount FROM order_items WHERE tenant_id=? AND store_id=? AND order_id=? AND status<>'canceled' ORDER BY line_no ASC, id ASC", tenantID, storeID, orderID).Scan(&itemRows); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return model.OrderRefundContext{}, gerror.Wrap(err, "查询订单菜品")
	}
	var aggregates []struct {
		OrderItemID string `orm:"order_item_id"`
		Quantity    uint   `orm:"quantity"`
		Amount      int64  `orm:"amount"`
	}
	if err = g.DB().Ctx(ctx).Raw(`SELECT ri.order_item_id, SUM(ri.quantity) quantity, SUM(ri.amount) amount
		FROM refund_items ri
		JOIN refunds r ON r.tenant_id = ri.tenant_id AND r.id = ri.refund_id
		WHERE ri.tenant_id = ? AND ri.order_id = ? AND r.status IN ('pending','approved','completed')
		GROUP BY ri.order_item_id`, tenantID, orderID).Scan(&aggregates); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return model.OrderRefundContext{}, gerror.Wrap(err, "汇总菜品已退数量")
	}
	aggByItem := make(map[string]refundItemAggregate, len(aggregates))
	for _, agg := range aggregates {
		aggByItem[agg.OrderItemID] = refundItemAggregate{Quantity: agg.Quantity, Amount: agg.Amount}
	}
	for _, item := range itemRows {
		agg := aggByItem[item.ID]
		refundableQty := item.Quantity - agg.Quantity
		if agg.Quantity > item.Quantity {
			refundableQty = 0
		}
		out.Items = append(out.Items, model.OrderRefundItem{ID: item.ID, ProductName: item.ProductName, SKUName: item.SKUName, Status: item.Status, Quantity: item.Quantity, TotalAmount: item.TotalAmount, RefundedQuantity: agg.Quantity, RefundedAmount: agg.Amount, RefundableQty: refundableQty})
	}
	return out, nil
}

// RequestOrderRefund 在事务中创建统一退款申请（现金/微信共用）：金额由服务端计算——
// 整单取该笔支付的全部可退余额，部分按所选菜品行的剩余比例合计；明细写入 refund_items 防重复退。
// 订单行先被 FOR UPDATE 锁定，同一订单的退款申请天然串行，跨支付笔也不会重复退同一道菜。
func (r *MySQLRepository) RequestOrderRefund(ctx context.Context, command model.OrderRefundCommand) (out model.CashRefundResult, err error) {
	if command.PlatformActorID != "" {
		return out, fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	err = dao.Refunds.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		idemID, body, replay, e := claimFinanceRequest(ctx, tx, orderRefundRequestOperation, command.RefundID, command.TenantID, command.StoreID, command.RequestID, command.RequestSHA256)
		if e != nil {
			return e
		}
		if replay {
			if e = json.Unmarshal([]byte(body), &out); e != nil {
				return gerror.Wrap(e, "解码退款申请重放响应")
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
		if payment.OrderID != command.OrderID || payment.Status != "succeeded" || (payment.Channel != "cash" && payment.Channel != "wechat_jsapi" && payment.Channel != "wechat_micropay") {
			return fail(consts.CodeConflict, "支付当前不可退款")
		}
		reserved, e := lockRefundAggregate(ctx, tx, command.TenantID, command.StoreID, payment.ID)
		if e != nil {
			return e
		}
		refundable := payment.Amount - reserved
		if refundable < 0 {
			refundable = 0
		}
		var itemRows []orderItemRow
		if e = tx.Ctx(ctx).GetScan(&itemRows, "SELECT id,product_name,sku_name,status,quantity,total_amount FROM order_items WHERE tenant_id=? AND store_id=? AND order_id=? AND status<>'canceled' ORDER BY line_no ASC, id ASC", command.TenantID, command.StoreID, command.OrderID); e != nil && !errors.Is(e, sql.ErrNoRows) {
			return gerror.Wrap(e, "锁定订单菜品")
		}
		aggregates, e := loadOrderItemAggregates(ctx, tx, command.TenantID, command.OrderID)
		if e != nil {
			return e
		}
		itemByID := make(map[string]orderItemRow, len(itemRows))
		for _, item := range itemRows {
			itemByID[item.ID] = item
		}
		var lines []model.RefundItemLine
		var amount int64
		if command.FullRefund {
			amount = refundable
			if amount <= 0 {
				return fail(consts.CodeConflict, "该笔支付已无可退金额")
			}
			for _, item := range itemRows {
				agg := aggregates[item.ID]
				remaining := item.Quantity - agg.Quantity
				if agg.Quantity > item.Quantity {
					remaining = 0
				}
				if remaining == 0 {
					continue
				}
				lines = append(lines, model.RefundItemLine{OrderItemID: item.ID, Quantity: remaining, Amount: refundLineAmount(item.TotalAmount, agg.Amount, item.Quantity, agg.Quantity, remaining)})
			}
		} else if len(command.Items) == 0 {
			// 金额模式（退菜联动自动退款）：金额已由服务层按已付超额算定，这里只封顶校验。
			amount = command.Amount
			if amount <= 0 {
				return fail(consts.CodeInvalidRequest, "退款金额无效")
			}
			if amount > refundable {
				return fail(consts.CodeConflict, "退款金额超过该笔支付的可退金额")
			}
		} else {
			seen := make(map[string]bool, len(command.Items))
			for _, selection := range command.Items {
				item, ok := itemByID[selection.OrderItemID]
				if !ok || seen[selection.OrderItemID] {
					return fail(consts.CodeInvalidRequest, "所选菜品无效或重复")
				}
				seen[selection.OrderItemID] = true
				agg := aggregates[item.ID]
				remaining := item.Quantity - agg.Quantity
				if agg.Quantity > item.Quantity {
					remaining = 0
				}
				if selection.Quantity == 0 || selection.Quantity > remaining {
					return fail(consts.CodeConflict, "所选菜品的可退数量不足")
				}
				lineAmount := refundLineAmount(item.TotalAmount, agg.Amount, item.Quantity, agg.Quantity, selection.Quantity)
				lines = append(lines, model.RefundItemLine{OrderItemID: item.ID, Quantity: selection.Quantity, Amount: lineAmount})
				amount += lineAmount
			}
			if amount <= 0 {
				return fail(consts.CodeInvalidRequest, "所选菜品退款金额为零")
			}
			if amount > refundable {
				return fail(consts.CodeConflict, "退款金额超过该笔支付的可退金额")
			}
		}
		approvalRequired, e := loadRefundApprovalRequired(ctx, tx, command.TenantID, command.StoreID)
		if e != nil {
			return e
		}
		status := initialRefundStatus(approvalRequired, command.ActorID)
		refund := model.CashRefund{ID: command.RefundID, TenantID: command.TenantID, StoreID: command.StoreID, OrderID: command.OrderID, PaymentTransactionID: payment.ID, RefundNo: "R-" + command.RefundID, RequestedAmount: amount, Reason: command.Reason, Status: status, RequestedBy: command.ActorID, RequestedAt: command.At}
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
			return financeWriteError(e, "写入退款申请")
		}
		for _, line := range lines {
			if _, e = tx.Ctx(ctx).Exec("INSERT INTO refund_items (id,tenant_id,store_id,refund_id,order_id,order_item_id,quantity,amount) VALUES (?,?,?,?,?,?,?,?)", ulid.Make().String(), command.TenantID, command.StoreID, refund.ID, command.OrderID, line.OrderItemID, line.Quantity, line.Amount); e != nil {
				return financeWriteError(e, "写入退款菜品明细")
			}
		}
		out = model.CashRefundResult{Refund: refund}
		action := "refund.order.requested"
		if status == model.RefundStatusApproved {
			action = "refund.order.auto_approved"
		}
		if e = insertAudit(ctx, tx, command.TenantID, command.StoreID, command.ActorID, action, "refund", refund.ID, command.RequestID, nil, out); e != nil {
			return e
		}
		return completeFinanceRequest(ctx, tx, idemID, command.RefundID, "refund", refund.ID, out)
	})
	return
}

// PrepareWechatRefund 是微信退款完成的第一阶段（纯落库）：校验退款已获批准且支付为微信渠道，
// 写 payment_refunds（processing）并把 refunds 置 completed。服务层随后调微信退款接口；
// 接口失败时由 RollbackWechatRefund 把状态退回 approved 以便重试（商户退款单号不变，微信侧按单号去重）。
// 退款已 completed 时按既有 payment_refunds 返回，是否还要调接口由 AlreadyDone 区分。
func (r *MySQLRepository) PrepareWechatRefund(ctx context.Context, command model.CashRefundCommand) (prepared model.WechatRefundPrepared, err error) {
	if command.PlatformActorID != "" {
		return prepared, fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	var located struct{ OrderID, PaymentTransactionID string }
	if err = dao.Refunds.Ctx(ctx).Fields("order_id,payment_transaction_id").Where(do.Refunds{TenantId: command.TenantID, StoreId: command.StoreID, Id: command.RefundID}).Scan(&located); err != nil {
		return prepared, gerror.Wrap(err, "定位微信退款记录")
	}
	if located.OrderID == "" {
		return prepared, fail(consts.CodeNotFound, "未找到退款")
	}
	err = dao.Refunds.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		idemID, body, replay, e := claimFinanceRequest(ctx, tx, wechatRefundCompleteOperation, command.TransactionID, command.TenantID, command.StoreID, command.RequestID, command.RequestSHA256)
		if e != nil {
			return e
		}
		if replay {
			if e = json.Unmarshal([]byte(body), &prepared); e != nil {
				return gerror.Wrap(e, "解码微信退款重放响应")
			}
			return nil
		}
		var order struct{ ID string }
		e = tx.Ctx(ctx).GetScan(&order, "SELECT id FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, located.OrderID)
		if e != nil {
			return gerror.Wrap(e, "锁定微信退款关联订单")
		}
		var payment struct {
			ID, OrderID, Status, Channel, PaymentAttemptID string
			Amount                                          int64
		}
		e = tx.Ctx(ctx).GetScan(&payment, "SELECT id,order_id,status,channel,amount,COALESCE(payment_attempt_id,'') payment_attempt_id FROM payment_transactions WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, located.PaymentTransactionID)
		if errors.Is(e, sql.ErrNoRows) || payment.ID == "" {
			return fail(consts.CodeNotFound, "未找到支付交易")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定微信退款关联支付")
		}
		if payment.OrderID != located.OrderID || payment.Status != "succeeded" || (payment.Channel != "wechat_jsapi" && payment.Channel != "wechat_micropay") {
			return fail(consts.CodeConflict, "该笔支付不是可退款的微信支付")
		}
		if _, e = lockRefundAggregate(ctx, tx, command.TenantID, command.StoreID, payment.ID); e != nil {
			return e
		}
		var row refundRow
		e = tx.Ctx(ctx).GetScan(&row, refundSelectSQL+" WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.RefundID)
		if e != nil {
			return gerror.Wrap(e, "锁定微信退款记录")
		}
		if row.OrderID != located.OrderID || row.PaymentTransactionID != located.PaymentTransactionID {
			return fail(consts.CodeConflict, "退款归属已变更")
		}
		var attempt struct {
			OutTradeNo            string `orm:"out_trade_no"`
			ExternalTransactionID string `orm:"external_transaction_id"`
		}
		if payment.PaymentAttemptID != "" {
			if e = tx.Ctx(ctx).GetScan(&attempt, "SELECT COALESCE(out_trade_no,'') out_trade_no, external_transaction_id FROM payment_attempts WHERE tenant_id=? AND id=?", command.TenantID, payment.PaymentAttemptID); e != nil && !errors.Is(e, sql.ErrNoRows) {
				return gerror.Wrap(e, "查询原支付尝试")
			}
		}
		before := refundModel(row)
		prepared = model.WechatRefundPrepared{Refund: before, OutRefundNo: row.RefundNo, OutTradeNo: attempt.OutTradeNo, ExternalTransactionID: attempt.ExternalTransactionID, RefundAmount: row.RequestedAmount, TotalAmount: payment.Amount}
		if row.Status == model.RefundStatusCompleted {
			var existing struct {
			ID, Status, WxRefundID string
		}
			e = tx.Ctx(ctx).GetScan(&existing, "SELECT id,status,wx_refund_id FROM payment_refunds WHERE tenant_id=? AND refund_id=?", command.TenantID, command.RefundID)
			if errors.Is(e, sql.ErrNoRows) || existing.ID == "" {
				return fail(consts.CodeConflict, "退款已完成但缺少微信退款记录")
			}
			if e != nil {
				return gerror.Wrap(e, "查询微信退款记录")
			}
			prepared.RecordID = existing.ID
			prepared.ChannelStatus = existing.Status
			prepared.WxRefundID = existing.WxRefundID
			prepared.AlreadyDone = existing.WxRefundID != "" || existing.Status != "processing"
			return completeFinanceRequest(ctx, tx, idemID, command.TransactionID, "payment_refund", existing.ID, prepared)
		}
		if row.Status != model.RefundStatusApproved {
			return fail(consts.CodeConflict, "退款未获批准")
		}
		// 此前提交失败回滚过的退款会留下一条 closed 的渠道记录，重试时复活它而不是新插一行（唯一键冲突）。
		var priorPR struct{ ID string }
		e = tx.Ctx(ctx).GetScan(&priorPR, "SELECT id FROM payment_refunds WHERE tenant_id=? AND refund_id=?", command.TenantID, command.RefundID)
		if e != nil && !errors.Is(e, sql.ErrNoRows) {
			return gerror.Wrap(e, "查询既有微信退款记录")
		}
		recordID := command.TransactionID
		if priorPR.ID != "" {
			recordID = priorPR.ID
		}
		prepared.RecordID = recordID
		prepared.ChannelStatus = "processing"
		if priorPR.ID != "" {
			_, e = tx.Ctx(ctx).Exec("UPDATE payment_refunds SET status='processing',wx_refund_id='',out_refund_no=?,out_trade_no=?,external_transaction_id=?,refund_amount=?,total_amount=?,reason=? WHERE tenant_id=? AND id=?", row.RefundNo, attempt.OutTradeNo, attempt.ExternalTransactionID, row.RequestedAmount, payment.Amount, row.Reason, command.TenantID, recordID)
		} else {
			_, e = tx.Ctx(ctx).Exec("INSERT INTO payment_refunds (id,tenant_id,store_id,order_id,refund_id,payment_transaction_id,out_refund_no,out_trade_no,external_transaction_id,refund_amount,total_amount,status,reason) VALUES (?,?,?,?,?,?,?,?,?,?,?,'processing',?)", recordID, command.TenantID, command.StoreID, located.OrderID, command.RefundID, payment.ID, row.RefundNo, attempt.OutTradeNo, attempt.ExternalTransactionID, row.RequestedAmount, payment.Amount, row.Reason)
		}
		if e != nil {
			return financeWriteError(e, "写入微信退款记录")
		}
		updateResult, e := tx.Ctx(ctx).Exec("UPDATE refunds SET status='completed',completed_at=? WHERE tenant_id=? AND store_id=? AND id=? AND status='approved'", command.At, command.TenantID, command.StoreID, command.RefundID)
		if e != nil {
			return financeWriteError(e, "完成微信退款单")
		}
		if affected, rowsErr := updateResult.RowsAffected(); rowsErr != nil || affected != 1 {
			return fail(consts.CodeConflict, "退款完成状态更新丢失")
		}
		row.Status = model.RefundStatusCompleted
		row.CompletedAt = gtime.New(command.At)
		prepared.Refund = refundModel(row)
		if e = insertAudit(ctx, tx, command.TenantID, command.StoreID, command.ActorID, "refund.wechat.submitted", "refund", command.RefundID, command.RequestID, before, prepared.Refund); e != nil {
			return e
		}
		return completeFinanceRequest(ctx, tx, idemID, command.TransactionID, "payment_refund", recordID, prepared)
	})
	return
}

// UpdateWechatRefundChannel 按商户退款单号回写微信侧状态（接口应答、退款回调、查单补偿共用）。
// 已进入终态（success/closed/abnormal）的记录只接受 success 覆盖，避免迟到的中间状态回退终态。
// 返回 false 表示该租户下没有这笔退款记录。
func (r *MySQLRepository) UpdateWechatRefundChannel(ctx context.Context, tenantID, outRefundNo, wxRefundID, status, digest string) (bool, error) {
	result, err := g.DB().Exec(ctx, `UPDATE payment_refunds SET wx_refund_id = CASE WHEN ? <> '' THEN ? ELSE wx_refund_id END,
		status = ?, notify_digest = CASE WHEN ? <> '' THEN ? ELSE notify_digest END
		WHERE tenant_id = ? AND out_refund_no = ? AND (status = 'processing' OR ? = 'success' OR (status = 'closed' AND ? <> ''))`, wxRefundID, wxRefundID, status, digest, digest, tenantID, outRefundNo, status, wxRefundID)
	if err != nil {
		return false, gerror.Wrap(err, "回写微信退款状态")
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, gerror.Wrap(err, "确认微信退款状态回写")
	}
	if affected > 0 {
		return true, nil
	}
	var existing struct{ ID string }
	if err = g.DB().GetScan(ctx, &existing, "SELECT id FROM payment_refunds WHERE tenant_id=? AND out_refund_no=?", tenantID, outRefundNo); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, gerror.Wrap(err, "确认微信退款记录存在")
	}
	return existing.ID != "", nil
}

// RollbackWechatRefund 在微信退款接口调用失败时补偿：渠道记录置 closed，退款单退回 approved，
// 让同一退款可以重新点「完成退款」重试（商户退款单号不变，微信侧按单号去重，不会重复退款）。
func (r *MySQLRepository) RollbackWechatRefund(ctx context.Context, tenantID, storeID, refundID, actorID, requestID, reason string) error {
	return dao.Refunds.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, e := tx.Ctx(ctx).Exec("UPDATE payment_refunds SET status='closed' WHERE tenant_id=? AND refund_id=? AND status='processing'", tenantID, refundID); e != nil {
			return financeWriteError(e, "关闭微信退款记录")
		}
		if _, e := tx.Ctx(ctx).Exec("UPDATE refunds SET status='approved',completed_at=NULL WHERE tenant_id=? AND store_id=? AND id=? AND status='completed'", tenantID, storeID, refundID); e != nil {
			return financeWriteError(e, "退回退款单状态")
		}
		return insertAudit(ctx, tx, tenantID, storeID, actorID, "refund.wechat.submit_failed", "refund", refundID, requestID, nil, reason)
	})
}

// ListProcessingWechatRefunds 列出仍在处理中且更新时间早于 before 的微信退款（退款查单补偿用）。
func (r *MySQLRepository) ListProcessingWechatRefunds(ctx context.Context, before time.Time, limit int) ([]model.PendingWechatRefund, error) {
	var rows []struct {
		ID          string
		TenantID    string `orm:"tenant_id"`
		OutRefundNo string `orm:"out_refund_no"`
	}
	if err := g.DB().Ctx(ctx).Raw("SELECT id,tenant_id,out_refund_no FROM payment_refunds WHERE status='processing' AND updated_at<? ORDER BY updated_at ASC LIMIT ?", before, limit).Scan(&rows); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Wrap(err, "扫描处理中微信退款")
	}
	out := make([]model.PendingWechatRefund, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.PendingWechatRefund{RecordID: row.ID, TenantID: row.TenantID, OutRefundNo: row.OutRefundNo})
	}
	return out, nil
}

// FindOpenShiftID 返回操作人在该门店当前开启的班次 ID（退菜联动自动退款完成现金退款用），无开启班次时返回空。
func (r *MySQLRepository) FindOpenShiftID(ctx context.Context, tenantID, storeID, userID string) (string, error) {
	var row struct{ ID string }
	err := g.DB().GetScan(ctx, &row, "SELECT id FROM shifts WHERE tenant_id=? AND store_id=? AND opened_by=? AND status='open' ORDER BY opened_at DESC LIMIT 1", tenantID, storeID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", gerror.Wrap(err, "查询操作人开启班次")
	}
	return row.ID, nil
}
