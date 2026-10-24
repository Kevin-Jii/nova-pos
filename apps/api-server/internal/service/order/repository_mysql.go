package order

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math/big"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"
	"api-server/internal/model/entity"

	mysqlDriver "github.com/go-sql-driver/mysql"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/oklog/ulid/v2"
)

const (
	createOrderOperation     = "order.create"
	addOrderItemsOperation   = "order.add_items"
	returnOrderItemOperation = "order.return_item"
	idempotencyLeaseSeconds  = 30
	idempotencyTTLHours      = 24
	createOrderResponseCode  = 201
)

type MySQLRepository struct{}

func NewMySQLRepository() *MySQLRepository { return &MySQLRepository{} }

var _ Repository = (*MySQLRepository)(nil)

func (r *MySQLRepository) LoadOrderModificationContext(ctx context.Context, tenantID, storeID, orderID string) (*model.OrderModificationContext, error) {
	var row struct {
		ID                string `orm:"id"`
		MenuPublicationID string `orm:"menu_publication_id"`
		Status            string `orm:"status"`
		Held              bool   `orm:"held"`
	}
	err := dao.Orders.Ctx(ctx).Fields("id,menu_publication_id,status,held").Where(do.Orders{TenantId: tenantID, StoreId: storeID, Id: orderID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "query order modification context")
	}
	return &model.OrderModificationContext{OrderID: row.ID, MenuPublicationID: row.MenuPublicationID, Status: row.Status, Held: row.Held}, nil
}

func (r *MySQLRepository) LoadPublication(ctx context.Context, tenantID, storeID, publicationID string) (*model.MenuPublication, error) {
	var row entity.StoreMenuPublications
	err := dao.StoreMenuPublications.Ctx(ctx).Where(do.StoreMenuPublications{TenantId: tenantID, StoreId: storeID, Id: publicationID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "query menu publication")
	}
	out := &model.MenuPublication{ID: row.Id, TenantID: row.TenantId, StoreID: row.StoreId, Version: row.Version, IdempotencyKey: row.IdempotencyKey, Snapshot: []byte(row.Snapshot), SnapshotSHA256: row.SnapshotSha256, PublishedBy: row.PublishedBy}
	if row.PublishedAt != nil {
		out.PublishedAt = row.PublishedAt.Time
	}
	return out, nil
}

type idempotencyRow struct {
	ID             string      `orm:"id"`
	StoreID        string      `orm:"store_id"`
	RequestSHA256  string      `orm:"request_sha256"`
	Status         string      `orm:"status"`
	LeaseOwner     string      `orm:"lease_owner"`
	LeaseExpiresAt *gtime.Time `orm:"lease_expires_at"`
	ResponseCode   *int        `orm:"response_code"`
	ResponseBody   string      `orm:"response_body"`
	LeaseExpired   int         `orm:"lease_expired"`
}

type persistedFailure struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (r *MySQLRepository) ReturnOrderItem(ctx context.Context, command model.OrderReturnItemCommand) (out model.OrderReturnItemResult, err error) {
	owner := ulid.Make().String()
	err = dao.Orders.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		idemID := ulid.Make().String()
		_, e := tx.Ctx(ctx).Exec("INSERT INTO idempotency_requests (id,tenant_id,store_id,operation,request_id,request_sha256,status,lease_owner,lease_expires_at,expires_at) VALUES (?,?,?,?,?,?,'processing',?,DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? SECOND),DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR)) ON DUPLICATE KEY UPDATE id=id", idemID, command.TenantID, command.StoreID, returnOrderItemOperation, command.RequestID, command.RequestSHA256, owner, idempotencyLeaseSeconds, idempotencyTTLHours)
		if e != nil {
			return orderWriteError(e, "claim return-item request")
		}
		var idem idempotencyRow
		e = tx.Ctx(ctx).GetScan(&idem, "SELECT id,store_id,request_sha256,status,lease_owner,response_body FROM idempotency_requests WHERE tenant_id=? AND operation=? AND request_id=? FOR UPDATE", command.TenantID, returnOrderItemOperation, command.RequestID)
		if e != nil {
			return gerror.Wrap(e, "lock return-item request")
		}
		if idem.StoreID != command.StoreID || idem.RequestSHA256 != command.RequestSHA256 {
			return gerror.NewCode(consts.CodeConflict, "idempotency key was already used for another request")
		}
		if idem.Status == "completed" {
			if e = json.Unmarshal([]byte(idem.ResponseBody), &out); e != nil {
				return gerror.WrapCode(consts.CodeInternal, e, "decode return-item replay")
			}
			out.Idempotent = true
			return nil
		}
		if idem.Status != "processing" || idem.LeaseOwner != owner {
			return gerror.NewCode(consts.CodeConflict, "return-item request is still processing")
		}
		var orderRow struct {
			ID             string `orm:"id"`
			Status         string `orm:"status"`
			Held           bool   `orm:"held"`
			SubtotalAmount int64  `orm:"subtotal_amount"`
			TotalAmount    int64  `orm:"total_amount"`
		}
		e = tx.Ctx(ctx).GetScan(&orderRow, "SELECT id,status,held,subtotal_amount,total_amount FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if errors.Is(e, sql.ErrNoRows) || orderRow.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "order not found")
		}
		if e != nil {
			return gerror.Wrap(e, "lock order for item return")
		}
		if orderRow.Held || (orderRow.Status != model.OrderStatusConfirmed && orderRow.Status != model.OrderStatusPreparing && orderRow.Status != model.OrderStatusReady) {
			return gerror.NewCode(consts.CodeConflict, "order does not allow item returns")
		}
		var item struct {
			ID          string `orm:"id"`
			Quantity    uint   `orm:"quantity"`
			TotalAmount int64  `orm:"total_amount"`
			Status      string `orm:"status"`
		}
		e = tx.Ctx(ctx).GetScan(&item, "SELECT id,quantity,total_amount,status FROM order_items WHERE tenant_id=? AND store_id=? AND order_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID, command.OrderItemID)
		if errors.Is(e, sql.ErrNoRows) || item.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "order item not found")
		}
		if e != nil {
			return gerror.Wrap(e, "lock returned order item")
		}
		if item.Status != model.OrderItemStatusActive && item.Status != "partially_returned" {
			return gerror.NewCode(consts.CodeConflict, "order item does not allow returns")
		}
		var returned struct {
			Quantity uint  `orm:"quantity"`
			Amount   int64 `orm:"amount"`
		}
		e = tx.Ctx(ctx).GetScan(&returned, "SELECT COALESCE(SUM(quantity),0) quantity,COALESCE(SUM(return_amount),0) amount FROM order_item_returns WHERE tenant_id=? AND store_id=? AND order_id=? AND order_item_id=?", command.TenantID, command.StoreID, command.OrderID, command.OrderItemID)
		if e != nil {
			return gerror.Wrap(e, "sum prior order item returns")
		}
		cumulative := uint64(returned.Quantity) + uint64(command.Quantity)
		if cumulative > uint64(item.Quantity) {
			return gerror.NewCode(consts.CodeConflict, "returned quantity exceeds ordered quantity")
		}
		targetAmount, e := proportionalAmount(item.TotalAmount, cumulative, uint64(item.Quantity))
		if e != nil {
			return e
		}
		returnAmount := targetAmount - returned.Amount
		if returnAmount < 0 || returnAmount > orderRow.SubtotalAmount || returnAmount > orderRow.TotalAmount {
			return gerror.NewCode(consts.CodeConflict, "return amount exceeds remaining order amount")
		}
		itemStatus := "partially_returned"
		if cumulative == uint64(item.Quantity) {
			itemStatus = "returned"
		}
		returnID := ulid.Make().String()
		_, e = tx.Model(dao.OrderItemReturns.Table()).Safe().Ctx(ctx).Data(do.OrderItemReturns{Id: returnID, TenantId: command.TenantID, StoreId: command.StoreID, OrderId: command.OrderID, OrderItemId: command.OrderItemID, Quantity: command.Quantity, ReturnAmount: returnAmount, Reason: command.Reason, ReturnedBy: command.ActorID, ReturnedAt: gtime.New(command.ReturnedAt)}).Insert()
		if e != nil {
			return orderWriteError(e, "insert order item return")
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE order_items SET status=? WHERE tenant_id=? AND store_id=? AND order_id=? AND id=?", itemStatus, command.TenantID, command.StoreID, command.OrderID, command.OrderItemID); e != nil {
			return orderWriteError(e, "update returned order item status")
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE orders SET subtotal_amount=?,total_amount=? WHERE tenant_id=? AND store_id=? AND id=?", orderRow.SubtotalAmount-returnAmount, orderRow.TotalAmount-returnAmount, command.TenantID, command.StoreID, command.OrderID); e != nil {
			return orderWriteError(e, "update order totals for item return")
		}
		next, e := nextOrderEventSequence(ctx, tx, command.TenantID, command.StoreID, command.OrderID)
		if e != nil {
			return e
		}
		out = model.OrderReturnItemResult{ReturnID: returnID, OrderID: command.OrderID, OrderItemID: command.OrderItemID, Quantity: command.Quantity, CumulativeQuantity: uint(cumulative), ReturnAmount: returnAmount, ItemStatus: itemStatus}
		payload, e := json.Marshal(out)
		if e != nil {
			return gerror.Wrap(e, "encode returned item event")
		}
		_, e = tx.Model(dao.OrderEvents.Table()).Safe().Ctx(ctx).Data(do.OrderEvents{Id: ulid.Make().String(), TenantId: command.TenantID, StoreId: command.StoreID, OrderId: command.OrderID, SequenceNo: next, EventType: "order.item_returned", FromStatus: orderRow.Status, ToStatus: orderRow.Status, ActorUserId: command.ActorID, RequestId: command.RequestID, Payload: string(payload)}).Insert()
		if e != nil {
			return orderWriteError(e, "append returned item event")
		}
		body, e := json.Marshal(out)
		if e != nil {
			return gerror.Wrap(e, "encode return-item response")
		}
		res, e := tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET status='completed',lease_owner=NULL,lease_expires_at=NULL,resource_type='order_item_return',resource_id=?,response_code=200,response_body=? WHERE id=? AND status='processing' AND lease_owner=?", returnID, string(body), idem.ID, owner)
		if e != nil {
			return orderWriteError(e, "complete return-item request")
		}
		if n, rowsErr := res.RowsAffected(); rowsErr != nil || n != 1 {
			return gerror.NewCode(consts.CodeConflict, "return-item request completion was lost")
		}
		return nil
	})
	return
}

func proportionalAmount(total int64, cumulative, quantity uint64) (int64, error) {
	if total < 0 || quantity == 0 || cumulative > quantity {
		return 0, gerror.NewCode(consts.CodeConflict, "invalid return amount basis")
	}
	value := new(big.Int).Mul(big.NewInt(total), new(big.Int).SetUint64(cumulative))
	value.Quo(value, new(big.Int).SetUint64(quantity))
	if !value.IsInt64() {
		return 0, amountOverflow()
	}
	return value.Int64(), nil
}

func (r *MySQLRepository) AddOrderItems(ctx context.Context, command model.OrderAddItemsCommand) (out model.OrderAddItemsResult, err error) {
	owner := ulid.Make().String()
	err = dao.Orders.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		idemID := ulid.Make().String()
		_, e := tx.Ctx(ctx).Exec("INSERT INTO idempotency_requests (id,tenant_id,store_id,operation,request_id,request_sha256,status,lease_owner,lease_expires_at,expires_at) VALUES (?,?,?,?,?,?,'processing',?,DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? SECOND),DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR)) ON DUPLICATE KEY UPDATE id=id", idemID, command.TenantID, command.StoreID, addOrderItemsOperation, command.RequestID, command.RequestSHA256, owner, idempotencyLeaseSeconds, idempotencyTTLHours)
		if e != nil {
			return orderWriteError(e, "claim add-items request")
		}
		var idem idempotencyRow
		e = tx.Ctx(ctx).GetScan(&idem, "SELECT id,store_id,request_sha256,status,lease_owner,response_body FROM idempotency_requests WHERE tenant_id=? AND operation=? AND request_id=? FOR UPDATE", command.TenantID, addOrderItemsOperation, command.RequestID)
		if e != nil {
			return gerror.Wrap(e, "lock add-items request")
		}
		if idem.StoreID != command.StoreID || idem.RequestSHA256 != command.RequestSHA256 {
			return gerror.NewCode(consts.CodeConflict, "idempotency key was already used for another request")
		}
		if idem.Status == "completed" {
			if e = json.Unmarshal([]byte(idem.ResponseBody), &out); e != nil {
				return gerror.WrapCode(consts.CodeInternal, e, "decode add-items replay")
			}
			out.Idempotent = true
			return nil
		}
		if idem.Status != "processing" || idem.LeaseOwner != owner {
			return gerror.NewCode(consts.CodeConflict, "add-items request is still processing")
		}
		var orderRow struct {
			ID             string `orm:"id"`
			Status         string `orm:"status"`
			Held           bool   `orm:"held"`
			SubtotalAmount int64  `orm:"subtotal_amount"`
			TotalAmount    int64  `orm:"total_amount"`
		}
		e = tx.Ctx(ctx).GetScan(&orderRow, "SELECT id,status,held,subtotal_amount,total_amount FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if errors.Is(e, sql.ErrNoRows) || orderRow.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "order not found")
		}
		if e != nil {
			return gerror.Wrap(e, "lock order for added items")
		}
		if orderRow.Held || (orderRow.Status != model.OrderStatusDraft && orderRow.Status != model.OrderStatusConfirmed) {
			return gerror.NewCode(consts.CodeConflict, "order does not allow added items")
		}
		var numbering struct {
			BatchNo uint `orm:"batch_no"`
			LineNo  uint `orm:"line_no"`
		}
		if e = tx.Ctx(ctx).GetScan(&numbering, "SELECT COALESCE(MAX(batch_no),0)+1 batch_no,COALESCE(MAX(line_no),0) line_no FROM order_items WHERE tenant_id=? AND store_id=? AND order_id=?", command.TenantID, command.StoreID, command.OrderID); e != nil {
			return gerror.Wrap(e, "allocate added item numbering")
		}
		var addedAmount int64
		items := make([]model.OrderItem, len(command.Items))
		for i, item := range command.Items {
			item.LineNo = numbering.LineNo + uint(i) + 1
			items[i] = item
			var ok bool
			addedAmount, ok = safeAdd(addedAmount, item.TotalAmount)
			if !ok {
				return amountOverflow()
			}
			if e = insertOrderItem(ctx, tx, command.TenantID, command.StoreID, command.OrderID, numbering.BatchNo, item); e != nil {
				return e
			}
		}
		subtotal, ok := safeAdd(orderRow.SubtotalAmount, addedAmount)
		if !ok {
			return amountOverflow()
		}
		total, ok := safeAdd(orderRow.TotalAmount, addedAmount)
		if !ok {
			return amountOverflow()
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE orders SET subtotal_amount=?,total_amount=? WHERE tenant_id=? AND store_id=? AND id=?", subtotal, total, command.TenantID, command.StoreID, command.OrderID); e != nil {
			return orderWriteError(e, "update order totals for added items")
		}
		next, e := nextOrderEventSequence(ctx, tx, command.TenantID, command.StoreID, command.OrderID)
		if e != nil {
			return e
		}
		payload, e := json.Marshal(struct {
			BatchNo uint              `json:"batchNo"`
			Items   []model.OrderItem `json:"items"`
		}{numbering.BatchNo, items})
		if e != nil {
			return gerror.Wrap(e, "encode added items event")
		}
		_, e = tx.Model(dao.OrderEvents.Table()).Safe().Ctx(ctx).Data(do.OrderEvents{Id: ulid.Make().String(), TenantId: command.TenantID, StoreId: command.StoreID, OrderId: command.OrderID, SequenceNo: next, EventType: "order.items_added", FromStatus: orderRow.Status, ToStatus: orderRow.Status, ActorUserId: command.ActorID, RequestId: command.RequestID, Payload: string(payload)}).Insert()
		if e != nil {
			return orderWriteError(e, "append added items event")
		}
		out = model.OrderAddItemsResult{OrderID: command.OrderID, BatchNo: numbering.BatchNo, AddedItems: items, SubtotalAmount: subtotal, TotalAmount: total}
		body, e := json.Marshal(out)
		if e != nil {
			return gerror.Wrap(e, "encode add-items response")
		}
		res, e := tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET status='completed',lease_owner=NULL,lease_expires_at=NULL,resource_type='order',resource_id=?,response_code=200,response_body=? WHERE id=? AND status='processing' AND lease_owner=?", command.OrderID, string(body), idem.ID, owner)
		if e != nil {
			return orderWriteError(e, "complete add-items request")
		}
		if n, rowsErr := res.RowsAffected(); rowsErr != nil || n != 1 {
			return gerror.NewCode(consts.CodeConflict, "add-items request completion was lost")
		}
		return nil
	})
	return
}

func insertOrderItem(ctx context.Context, tx gdb.TX, tenantID, storeID, orderID string, batchNo uint, item model.OrderItem) error {
	spec, err := json.Marshal(item.SpecSnapshot)
	if err != nil {
		return gerror.Wrap(err, "encode order item specification snapshot")
	}
	modifiers, err := json.Marshal(item.ModifierSnapshot)
	if err != nil {
		return gerror.Wrap(err, "encode order item modifier snapshot")
	}
	combo, err := json.Marshal(item.ComboSnapshot)
	if err != nil {
		return gerror.Wrap(err, "encode order item combo snapshot")
	}
	_, err = tx.Model(dao.OrderItems.Table()).Safe().Ctx(ctx).Data(do.OrderItems{Id: item.ID, TenantId: tenantID, StoreId: storeID, OrderId: orderID, BatchNo: batchNo, LineNo: item.LineNo, SkuId: item.SKUID, ProductCode: item.ProductCode, ProductName: item.ProductName, SkuCode: item.SKUCode, SkuName: item.SKUName, SpecSnapshot: string(spec), ModifierSnapshot: string(modifiers), ComboSnapshot: string(combo), Quantity: item.Quantity, UnitPriceAmount: item.UnitPriceAmount, ModifierAmount: item.ModifierAmount, ComboDeltaAmount: item.ComboDeltaAmount, DiscountAmount: item.DiscountAmount, TotalAmount: item.TotalAmount, Status: item.Status, Note: item.Note, CreatedBy: item.CreatedBy}).Insert()
	return orderWriteError(err, "insert order item")
}

func (r *MySQLRepository) TransitionOrder(ctx context.Context, command model.OrderTransitionCommand) (out model.OrderTransitionResult, err error) {
	err = dao.Orders.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var row struct {
			ID     string `orm:"id"`
			Status string `orm:"status"`
			Held   bool   `orm:"held"`
		}
		e := tx.Ctx(ctx).GetScan(&row, "SELECT id,status,held FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if errors.Is(e, sql.ErrNoRows) || row.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "order not found")
		}
		if e != nil {
			return gerror.Wrap(e, "lock order")
		}
		if row.Held {
			return gerror.NewCode(consts.CodeConflict, "held order must be resumed before transition")
		}
		if !validOrderTransition(row.Status, command.ToStatus) {
			return gerror.NewCode(consts.CodeConflict, "invalid order status transition")
		}
		query := "UPDATE orders SET status=?"
		args := []any{command.ToStatus}
		switch command.ToStatus {
		case model.OrderStatusConfirmed:
			query += ",confirmed_at=?"
			args = append(args, command.ChangedAt)
		case model.OrderStatusCompleted:
			query += ",completed_at=?"
			args = append(args, command.ChangedAt)
		case model.OrderStatusCanceled:
			query += ",canceled_at=?"
			args = append(args, command.ChangedAt)
		}
		query += " WHERE tenant_id=? AND store_id=? AND id=?"
		args = append(args, command.TenantID, command.StoreID, command.OrderID)
		if _, e = tx.Ctx(ctx).Exec(query, args...); e != nil {
			return orderWriteError(e, "update order status")
		}
		next, e := nextOrderEventSequence(ctx, tx, command.TenantID, command.StoreID, command.OrderID)
		if e != nil {
			return e
		}
		payload, e := json.Marshal(struct {
			FromStatus string `json:"fromStatus"`
			ToStatus   string `json:"toStatus"`
		}{row.Status, command.ToStatus})
		if e != nil {
			return gerror.Wrap(e, "encode order transition event")
		}
		_, e = tx.Model(dao.OrderEvents.Table()).Safe().Ctx(ctx).Data(do.OrderEvents{Id: ulid.Make().String(), TenantId: command.TenantID, StoreId: command.StoreID, OrderId: command.OrderID, SequenceNo: next, EventType: "order.status_changed", FromStatus: row.Status, ToStatus: command.ToStatus, ActorUserId: command.ActorID, RequestId: command.RequestID, Payload: string(payload), CreatedAt: gtime.New(command.ChangedAt)}).Insert()
		if e != nil {
			return orderWriteError(e, "append order transition event")
		}
		out = model.OrderTransitionResult{OrderID: command.OrderID, FromStatus: row.Status, ToStatus: command.ToStatus}
		return nil
	})
	return
}

func validOrderTransition(from, to string) bool {
	switch from {
	case model.OrderStatusDraft:
		return to == model.OrderStatusConfirmed || to == model.OrderStatusCanceled
	case model.OrderStatusConfirmed:
		return to == model.OrderStatusPreparing || to == model.OrderStatusCanceled
	case model.OrderStatusPreparing:
		return to == model.OrderStatusReady
	case model.OrderStatusReady:
		return to == model.OrderStatusCompleted
	default:
		return false
	}
}

func nextOrderEventSequence(ctx context.Context, tx gdb.TX, tenantID, storeID, orderID string) (uint64, error) {
	var next struct {
		Sequence uint64 `orm:"next_sequence"`
	}
	if err := tx.Ctx(ctx).GetScan(&next, "SELECT COALESCE(MAX(sequence_no),0)+1 next_sequence FROM order_events WHERE tenant_id=? AND store_id=? AND order_id=?", tenantID, storeID, orderID); err != nil {
		return 0, gerror.Wrap(err, "allocate order event sequence")
	}
	return next.Sequence, nil
}

func (r *MySQLRepository) SetOrderHeld(ctx context.Context, command model.OrderHeldCommand) (out model.OrderHeldResult, err error) {
	err = dao.Orders.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var row struct {
			ID     string `orm:"id"`
			Status string `orm:"status"`
			Held   bool   `orm:"held"`
		}
		e := tx.Ctx(ctx).GetScan(&row, "SELECT id,status,held FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if errors.Is(e, sql.ErrNoRows) || row.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "order not found")
		}
		if e != nil {
			return gerror.Wrap(e, "lock order")
		}
		if row.Status != model.OrderStatusDraft {
			return gerror.NewCode(consts.CodeConflict, "only draft orders may be held or resumed")
		}
		if row.Held == command.Held {
			return gerror.NewCode(consts.CodeConflict, "order already has the requested held state")
		}
		_, e = tx.Ctx(ctx).Exec("UPDATE orders SET held=? WHERE tenant_id=? AND store_id=? AND id=?", command.Held, command.TenantID, command.StoreID, command.OrderID)
		if e != nil {
			return orderWriteError(e, "update order held state")
		}
		next, e := nextOrderEventSequence(ctx, tx, command.TenantID, command.StoreID, command.OrderID)
		if e != nil {
			return e
		}
		payload, marshalErr := json.Marshal(struct {
			Held bool `json:"held"`
		}{command.Held})
		if marshalErr != nil {
			return gerror.Wrap(marshalErr, "encode order held event")
		}
		eventType := "order.held"
		if !command.Held {
			eventType = "order.resumed"
		}
		_, e = tx.Model(dao.OrderEvents.Table()).Safe().Ctx(ctx).Data(do.OrderEvents{Id: ulid.Make().String(), TenantId: command.TenantID, StoreId: command.StoreID, OrderId: command.OrderID, SequenceNo: next, EventType: eventType, FromStatus: row.Status, ToStatus: row.Status, ActorUserId: command.ActorID, RequestId: command.RequestID, Payload: string(payload)}).Insert()
		if e != nil {
			return orderWriteError(e, "append order held event")
		}
		out = model.OrderHeldResult{OrderID: command.OrderID, Held: command.Held}
		return nil
	})
	return
}

func (r *MySQLRepository) CreateOrder(ctx context.Context, command model.OrderCreateCommand) (model.OrderCreateResult, error) {
	owner := ulid.Make().String()
	claimed, replay, err := r.claim(ctx, command, owner)
	if err != nil {
		return model.OrderCreateResult{}, err
	}
	if !claimed {
		return replay, nil
	}

	result, err := r.complete(ctx, command, owner)
	if err == nil {
		return result, nil
	}
	if isPersistentBusinessError(err) {
		// Best effort only: a lost connection/deadlock while recording the failure
		// leaves the processing lease available for safe takeover after expiry.
		_ = r.markFailed(ctx, command, owner, err)
	}
	return model.OrderCreateResult{}, err
}

func (r *MySQLRepository) claim(ctx context.Context, command model.OrderCreateCommand, owner string) (claimed bool, replay model.OrderCreateResult, err error) {
	id := ulid.Make().String()
	err = dao.IdempotencyRequests.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, e := tx.Ctx(ctx).Exec(
			"INSERT INTO idempotency_requests (id,tenant_id,store_id,operation,request_id,request_sha256,status,lease_owner,lease_expires_at,expires_at) VALUES (?,?,?,?,?,?,'processing',?,DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? SECOND),DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR)) ON DUPLICATE KEY UPDATE id=id",
			id, command.Order.TenantID, command.Order.StoreID, createOrderOperation, command.RequestID, command.RequestSHA256, owner, idempotencyLeaseSeconds, idempotencyTTLHours)
		if e != nil {
			return orderWriteError(e, "claim idempotent order request")
		}
		var row idempotencyRow
		e = tx.Ctx(ctx).GetScan(&row, "SELECT id,store_id,request_sha256,status,lease_owner,lease_expires_at,response_code,response_body,(lease_expires_at<=UTC_TIMESTAMP(3)) lease_expired FROM idempotency_requests WHERE tenant_id=? AND operation=? AND request_id=? FOR UPDATE", command.Order.TenantID, createOrderOperation, command.RequestID)
		if e != nil {
			return gerror.Wrap(e, "lock idempotent order request")
		}
		if row.RequestSHA256 != command.RequestSHA256 || row.StoreID != command.Order.StoreID {
			return gerror.NewCode(consts.CodeConflict, "idempotency key was already used for another request")
		}
		switch row.Status {
		case "completed":
			if e = json.Unmarshal([]byte(row.ResponseBody), &replay); e != nil {
				return gerror.WrapCode(consts.CodeInternal, e, "decode idempotent order response")
			}
			replay.Order.TenantID = command.Order.TenantID
			replay.Idempotent = true
			return nil
		case "failed":
			return decodePersistedFailure(row.ResponseBody)
		case "processing":
			if row.LeaseOwner == owner {
				claimed = true
				return nil
			}
			if row.LeaseExpired == 0 {
				return gerror.NewCode(consts.CodeConflict, "idempotent order request is still processing")
			}
			res, updateErr := tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET lease_owner=?,lease_expires_at=DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? SECOND),expires_at=DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR) WHERE id=? AND status='processing'", owner, idempotencyLeaseSeconds, idempotencyTTLHours, row.ID)
			if updateErr != nil {
				return gerror.Wrap(updateErr, "take over expired idempotent order request")
			}
			n, updateErr := res.RowsAffected()
			if updateErr != nil || n != 1 {
				return gerror.NewCode(consts.CodeConflict, "idempotent order request lease could not be acquired")
			}
			claimed = true
			return nil
		default:
			return gerror.NewCode(consts.CodeInternal, "invalid idempotency request state")
		}
	})
	return
}

func (r *MySQLRepository) complete(ctx context.Context, command model.OrderCreateCommand, owner string) (out model.OrderCreateResult, err error) {
	err = dao.Orders.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var idem idempotencyRow
		e := tx.Ctx(ctx).GetScan(&idem, "SELECT id,store_id,request_sha256,status,lease_owner,response_body FROM idempotency_requests WHERE tenant_id=? AND operation=? AND request_id=? FOR UPDATE", command.Order.TenantID, createOrderOperation, command.RequestID)
		if errors.Is(e, sql.ErrNoRows) || idem.ID == "" {
			return gerror.NewCode(consts.CodeConflict, "idempotent order request was lost")
		}
		if e != nil {
			return gerror.Wrap(e, "lock claimed order request")
		}
		if idem.RequestSHA256 != command.RequestSHA256 || idem.StoreID != command.Order.StoreID {
			return gerror.NewCode(consts.CodeConflict, "idempotent order request changed")
		}
		if idem.Status == "completed" {
			if e = json.Unmarshal([]byte(idem.ResponseBody), &out); e != nil {
				return gerror.WrapCode(consts.CodeInternal, e, "decode completed order response")
			}
			out.Order.TenantID = command.Order.TenantID
			out.Idempotent = true
			return nil
		}
		if idem.Status != "processing" || idem.LeaseOwner != owner {
			return gerror.NewCode(consts.CodeConflict, "idempotent order request lease is not owned")
		}

		orderValue := command.Order
		orderValue.OrderNo = "O-" + orderValue.ID
		var sessionID any
		if orderValue.OrderType == model.OrderTypeDineIn {
			var session struct{ ID, Status string }
			e = tx.Ctx(ctx).GetScan(&session, "SELECT id,status FROM dining_sessions WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", orderValue.TenantID, orderValue.StoreID, orderValue.DiningSessionID)
			if errors.Is(e, sql.ErrNoRows) || session.ID == "" {
				return gerror.NewCode(consts.CodeNotFound, "dining session not found")
			}
			if e != nil {
				return gerror.Wrap(e, "lock dining session")
			}
			if session.Status != model.DiningSessionOpen {
				return gerror.NewCode(consts.CodeConflict, "dining session is not open")
			}
			sessionID = orderValue.DiningSessionID
		}
		var publication struct{ ID string }
		e = tx.Ctx(ctx).GetScan(&publication, "SELECT id FROM store_menu_publications WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", orderValue.TenantID, orderValue.StoreID, orderValue.MenuPublicationID)
		if errors.Is(e, sql.ErrNoRows) || publication.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "menu publication not found")
		}
		if e != nil {
			return gerror.Wrap(e, "lock menu publication")
		}

		_, e = tx.Model(dao.Orders.Table()).Safe().Ctx(ctx).Data(do.Orders{Id: orderValue.ID, TenantId: orderValue.TenantID, StoreId: orderValue.StoreID, OrderNo: orderValue.OrderNo, OrderType: orderValue.OrderType, FulfillmentType: orderValue.FulfillmentType, DiningSessionId: sessionID, MenuPublicationId: orderValue.MenuPublicationID, Status: orderValue.Status, Held: orderValue.Held, GuestCount: orderValue.GuestCount, SubtotalAmount: orderValue.SubtotalAmount, DiscountAmount: orderValue.DiscountAmount, ServiceChargeAmount: orderValue.ServiceChargeAmount, TaxAmount: orderValue.TaxAmount, RoundingAmount: orderValue.RoundingAmount, TotalAmount: orderValue.TotalAmount, Note: orderValue.Note, CreatedBy: orderValue.CreatedBy}).Insert()
		if e != nil {
			return orderWriteError(e, "insert order")
		}
		var created struct {
			CreatedAt *gtime.Time `orm:"created_at"`
		}
		if e = tx.Ctx(ctx).GetScan(&created, "SELECT created_at FROM orders WHERE tenant_id=? AND store_id=? AND id=?", orderValue.TenantID, orderValue.StoreID, orderValue.ID); e != nil {
			return gerror.Wrap(e, "read created order timestamp")
		}
		if created.CreatedAt != nil {
			orderValue.CreatedAt = created.CreatedAt.Time
		}
		for _, item := range orderValue.Items {
			spec, marshalErr := json.Marshal(item.SpecSnapshot)
			if marshalErr != nil {
				return gerror.Wrap(marshalErr, "encode order item specification snapshot")
			}
			modifiers, marshalErr := json.Marshal(item.ModifierSnapshot)
			if marshalErr != nil {
				return gerror.Wrap(marshalErr, "encode order item modifier snapshot")
			}
			combo, marshalErr := json.Marshal(item.ComboSnapshot)
			if marshalErr != nil {
				return gerror.Wrap(marshalErr, "encode order item combo snapshot")
			}
			_, e = tx.Model(dao.OrderItems.Table()).Safe().Ctx(ctx).Data(do.OrderItems{Id: item.ID, TenantId: orderValue.TenantID, StoreId: orderValue.StoreID, OrderId: orderValue.ID, BatchNo: 1, LineNo: item.LineNo, SkuId: item.SKUID, ProductCode: item.ProductCode, ProductName: item.ProductName, SkuCode: item.SKUCode, SkuName: item.SKUName, SpecSnapshot: string(spec), ModifierSnapshot: string(modifiers), ComboSnapshot: string(combo), Quantity: item.Quantity, UnitPriceAmount: item.UnitPriceAmount, ModifierAmount: item.ModifierAmount, ComboDeltaAmount: item.ComboDeltaAmount, DiscountAmount: item.DiscountAmount, TotalAmount: item.TotalAmount, Status: item.Status, Note: item.Note, CreatedBy: item.CreatedBy}).Insert()
			if e != nil {
				return orderWriteError(e, "insert order item")
			}
		}
		out = model.OrderCreateResult{Order: orderValue, Idempotent: false}
		payload, e := json.Marshal(struct {
			Order model.Order `json:"order"`
		}{orderValue})
		if e != nil {
			return gerror.Wrap(e, "encode order created event")
		}
		_, e = tx.Model(dao.OrderEvents.Table()).Safe().Ctx(ctx).Data(do.OrderEvents{Id: ulid.Make().String(), TenantId: orderValue.TenantID, StoreId: orderValue.StoreID, OrderId: orderValue.ID, SequenceNo: 1, EventType: "order.created", FromStatus: nil, ToStatus: orderValue.Status, ActorUserId: orderValue.CreatedBy, RequestId: command.RequestID, Payload: string(payload)}).Insert()
		if e != nil {
			return orderWriteError(e, "insert order created event")
		}
		body, e := json.Marshal(out)
		if e != nil {
			return gerror.Wrap(e, "encode idempotent order response")
		}
		res, e := tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET status='completed',lease_owner=NULL,lease_expires_at=NULL,resource_type='order',resource_id=?,response_code=?,response_body=?,expires_at=DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR) WHERE id=? AND status='processing' AND lease_owner=?", orderValue.ID, createOrderResponseCode, string(body), idempotencyTTLHours, idem.ID, owner)
		if e != nil {
			return orderWriteError(e, "complete idempotent order request")
		}
		n, e := res.RowsAffected()
		if e != nil || n != 1 {
			return gerror.NewCode(consts.CodeConflict, "idempotent order request completion was lost")
		}
		return nil
	})
	return
}

func (r *MySQLRepository) markFailed(ctx context.Context, command model.OrderCreateCommand, owner string, cause error) error {
	failure := persistedFailure{Code: gerror.Code(cause).Code(), Message: cause.Error()}
	body, err := json.Marshal(failure)
	if err != nil {
		return err
	}
	responseCode := 409
	if failure.Code == consts.CodeInvalidRequest.Code() {
		responseCode = 400
	}
	if failure.Code == consts.CodeNotFound.Code() {
		responseCode = 404
	}
	result, err := dao.IdempotencyRequests.DB().Exec(ctx, "UPDATE idempotency_requests SET status='failed',lease_owner=NULL,lease_expires_at=NULL,response_code=?,response_body=? WHERE tenant_id=? AND operation=? AND request_id=? AND status='processing' AND lease_owner=?", responseCode, string(body), command.Order.TenantID, createOrderOperation, command.RequestID, owner)
	if err != nil {
		return orderWriteError(err, "persist failed idempotent order request")
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return gerror.Wrap(err, "inspect failed idempotent order request update")
	}
	if updated != 1 {
		return gerror.NewCode(consts.CodeConflict, "idempotent order request lease was lost before failure could be recorded")
	}
	return nil
}

func decodePersistedFailure(body string) error {
	var failure persistedFailure
	if err := json.Unmarshal([]byte(body), &failure); err != nil {
		return gerror.WrapCode(consts.CodeInternal, err, "decode failed idempotent order response")
	}
	code := consts.CodeInternal
	switch failure.Code {
	case consts.CodeInvalidRequest.Code():
		code = consts.CodeInvalidRequest
	case consts.CodeNotFound.Code():
		code = consts.CodeNotFound
	case consts.CodeConflict.Code():
		code = consts.CodeConflict
	}
	return gerror.NewCode(code, failure.Message)
}

func isPersistentBusinessError(err error) bool {
	// Lock timeouts, deadlocks, and duplicate generated identifiers are safe to
	// retry after lease expiry rather than poisoning the idempotency key.
	var my *mysqlDriver.MySQLError
	if errors.As(err, &my) && (my.Number == 1062 || my.Number == 1205 || my.Number == 1213) {
		return false
	}
	code := gerror.Code(err).Code()
	return code == consts.CodeInvalidRequest.Code() || code == consts.CodeNotFound.Code() || code == consts.CodeConflict.Code()
}

func orderWriteError(err error, message string) error {
	if err == nil {
		return nil
	}
	var my *mysqlDriver.MySQLError
	if errors.As(err, &my) {
		switch my.Number {
		case 1062, 1205, 1213:
			return gerror.WrapCode(consts.CodeConflict, err, message)
		case 1451, 1452:
			return gerror.WrapCode(consts.CodeNotFound, err, message)
		case 3819:
			return gerror.WrapCode(consts.CodeInvalidRequest, err, message)
		}
	}
	return gerror.Wrap(err, message)
}
