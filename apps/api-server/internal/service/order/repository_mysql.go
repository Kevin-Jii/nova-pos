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
		return nil, gerror.Wrap(err, "查询订单修改上下文")
	}
	return &model.OrderModificationContext{OrderID: row.ID, MenuPublicationID: row.MenuPublicationID, Status: row.Status, Held: row.Held}, nil
}

type orderItemRow struct {
	ID          string `orm:"id"`
	ProductName string `orm:"product_name"`
	SKUName     string `orm:"sku_name"`
	Quantity    uint   `orm:"quantity"`
	TotalAmount int64  `orm:"total_amount"`
	Status      string `orm:"status"`
	Note        string `orm:"note"`
}

type returnedLine struct {
	OrderItemID string `orm:"order_item_id"`
	Quantity    uint   `orm:"quantity"`
	Amount      int64  `orm:"amount"`
}

func payableOrderLines(rows []orderItemRow, returned []returnedLine) ([]model.OrderLine, error) {
	byItem := make(map[string]returnedLine, len(returned))
	for _, line := range returned {
		byItem[line.OrderItemID] = line
	}
	items := make([]model.OrderLine, 0, len(rows))
	for _, row := range rows {
		if row.Status == "canceled" || row.Status == "returned" {
			continue
		}
		back := byItem[row.ID]
		if uint64(back.Quantity) > uint64(row.Quantity) || back.Amount > row.TotalAmount || back.Amount < 0 || row.TotalAmount < 0 {
			return nil, gerror.NewCode(consts.CodeConflict, "订单商品的已退数量或金额无效")
		}
		remainingQty := row.Quantity - back.Quantity
		remainingAmount := row.TotalAmount - back.Amount
		if remainingQty == 0 {
			continue
		}
		items = append(items, model.OrderLine{ID: row.ID, ProductName: row.ProductName, SKUName: row.SKUName, Quantity: remainingQty, Amount: remainingAmount, Note: row.Note})
	}
	return items, nil
}

func (r *MySQLRepository) GetOrder(ctx context.Context, tenantID, storeID, orderID string) (*model.OrderDetail, error) {
	var header struct {
		ID          string `orm:"id"`
		OrderNo     string `orm:"order_no"`
		Status      string `orm:"status"`
		TotalAmount int64  `orm:"total_amount"`
	}
	err := dao.Orders.Ctx(ctx).Where(do.Orders{TenantId: tenantID, StoreId: storeID, Id: orderID}).Scan(&header)
	if errors.Is(err, sql.ErrNoRows) || header.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询订单")
	}
	var rows []orderItemRow
	err = dao.OrderItems.Ctx(ctx).Fields("id,product_name,sku_name,quantity,total_amount,status,note").Where(do.OrderItems{TenantId: tenantID, StoreId: storeID, OrderId: orderID}).OrderAsc("line_no").Scan(&rows)
	if err != nil {
		return nil, gerror.Wrap(err, "查询订单商品")
	}
	var returned []returnedLine
	err = dao.OrderItemReturns.Ctx(ctx).Fields("order_item_id, COALESCE(SUM(quantity),0) quantity, COALESCE(SUM(return_amount),0) amount").Where(do.OrderItemReturns{TenantId: tenantID, StoreId: storeID, OrderId: orderID}).Group("order_item_id").Scan(&returned)
	if err != nil {
		return nil, gerror.Wrap(err, "查询已退商品")
	}
	items, err := payableOrderLines(rows, returned)
	if err != nil {
		return nil, err
	}
	return &model.OrderDetail{ID: header.ID, OrderNo: header.OrderNo, Status: header.Status, TotalAmount: header.TotalAmount, Items: items}, nil
}

func (r *MySQLRepository) LoadPublication(ctx context.Context, tenantID, storeID, publicationID string) (*model.MenuPublication, error) {
	var row entity.StoreMenuPublications
	err := dao.StoreMenuPublications.Ctx(ctx).Where(do.StoreMenuPublications{TenantId: tenantID, StoreId: storeID, Id: publicationID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询菜单发布记录")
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
			return orderWriteError(e, "占用退菜请求")
		}
		var idem idempotencyRow
		e = tx.Ctx(ctx).GetScan(&idem, "SELECT id,store_id,request_sha256,status,lease_owner,response_body FROM idempotency_requests WHERE tenant_id=? AND operation=? AND request_id=? FOR UPDATE", command.TenantID, returnOrderItemOperation, command.RequestID)
		if e != nil {
			return gerror.Wrap(e, "锁定退菜请求")
		}
		if idem.StoreID != command.StoreID || idem.RequestSHA256 != command.RequestSHA256 {
			return gerror.NewCode(consts.CodeConflict, "幂等键已被其他请求使用")
		}
		if idem.Status == "completed" {
			if e = json.Unmarshal([]byte(idem.ResponseBody), &out); e != nil {
				return gerror.WrapCode(consts.CodeInternal, e, "解码退菜重放响应")
			}
			out.Idempotent = true
			return nil
		}
		if idem.Status != "processing" || idem.LeaseOwner != owner {
			return gerror.NewCode(consts.CodeConflict, "退菜请求仍在处理中")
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
			return gerror.NewCode(consts.CodeNotFound, "未找到订单")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定退菜订单")
		}
		if orderRow.Held || (orderRow.Status != model.OrderStatusConfirmed && orderRow.Status != model.OrderStatusPreparing && orderRow.Status != model.OrderStatusReady) {
			return gerror.NewCode(consts.CodeConflict, "订单当前不允许退菜")
		}
		var item struct {
			ID          string `orm:"id"`
			Quantity    uint   `orm:"quantity"`
			TotalAmount int64  `orm:"total_amount"`
			Status      string `orm:"status"`
		}
		e = tx.Ctx(ctx).GetScan(&item, "SELECT id,quantity,total_amount,status FROM order_items WHERE tenant_id=? AND store_id=? AND order_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID, command.OrderItemID)
		if errors.Is(e, sql.ErrNoRows) || item.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "未找到订单项")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定退菜订单项")
		}
		if item.Status != model.OrderItemStatusActive && item.Status != "partially_returned" {
			return gerror.NewCode(consts.CodeConflict, "订单项当前不允许退菜")
		}
		var returned struct {
			Quantity uint  `orm:"quantity"`
			Amount   int64 `orm:"amount"`
		}
		e = tx.Ctx(ctx).GetScan(&returned, "SELECT COALESCE(SUM(quantity),0) quantity,COALESCE(SUM(return_amount),0) amount FROM order_item_returns WHERE tenant_id=? AND store_id=? AND order_id=? AND order_item_id=?", command.TenantID, command.StoreID, command.OrderID, command.OrderItemID)
		if e != nil {
			return gerror.Wrap(e, "汇总历史退菜记录")
		}
		cumulative := uint64(returned.Quantity) + uint64(command.Quantity)
		if cumulative > uint64(item.Quantity) {
			return gerror.NewCode(consts.CodeConflict, "退菜数量超过已点数量")
		}
		targetAmount, e := proportionalAmount(item.TotalAmount, cumulative, uint64(item.Quantity))
		if e != nil {
			return e
		}
		returnAmount := targetAmount - returned.Amount
		if returnAmount < 0 || returnAmount > orderRow.SubtotalAmount || returnAmount > orderRow.TotalAmount {
			return gerror.NewCode(consts.CodeConflict, "退菜金额超过订单剩余金额")
		}
		itemStatus := "partially_returned"
		if cumulative == uint64(item.Quantity) {
			itemStatus = "returned"
		}
		returnID := ulid.Make().String()
		_, e = tx.Model(dao.OrderItemReturns.Table()).Safe().Ctx(ctx).Data(do.OrderItemReturns{Id: returnID, TenantId: command.TenantID, StoreId: command.StoreID, OrderId: command.OrderID, OrderItemId: command.OrderItemID, Quantity: command.Quantity, ReturnAmount: returnAmount, Reason: command.Reason, ReturnedBy: nullableOrderActor(command.ActorID), PlatformReturnedBy: nullableOrderActor(command.PlatformActorID), ReturnedAt: gtime.New(command.ReturnedAt)}).Insert()
		if e != nil {
			return orderWriteError(e, "写入退菜记录")
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE order_items SET status=? WHERE tenant_id=? AND store_id=? AND order_id=? AND id=?", itemStatus, command.TenantID, command.StoreID, command.OrderID, command.OrderItemID); e != nil {
			return orderWriteError(e, "更新退菜订单项状态")
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE orders SET subtotal_amount=?,total_amount=? WHERE tenant_id=? AND store_id=? AND id=?", orderRow.SubtotalAmount-returnAmount, orderRow.TotalAmount-returnAmount, command.TenantID, command.StoreID, command.OrderID); e != nil {
			return orderWriteError(e, "更新退菜后的订单金额")
		}
		next, e := nextOrderEventSequence(ctx, tx, command.TenantID, command.StoreID, command.OrderID)
		if e != nil {
			return e
		}
		out = model.OrderReturnItemResult{ReturnID: returnID, OrderID: command.OrderID, OrderItemID: command.OrderItemID, Quantity: command.Quantity, CumulativeQuantity: uint(cumulative), ReturnAmount: returnAmount, ItemStatus: itemStatus}
		payload, e := json.Marshal(out)
		if e != nil {
			return gerror.Wrap(e, "编码退菜事件")
		}
		_, e = tx.Model(dao.OrderEvents.Table()).Safe().Ctx(ctx).Data(do.OrderEvents{Id: ulid.Make().String(), TenantId: command.TenantID, StoreId: command.StoreID, OrderId: command.OrderID, SequenceNo: next, EventType: "order.item_returned", FromStatus: orderRow.Status, ToStatus: orderRow.Status, ActorUserId: nullableOrderActor(command.ActorID), PlatformActorId: nullableOrderActor(command.PlatformActorID), RequestId: command.RequestID, Payload: string(payload)}).Insert()
		if e != nil {
			return orderWriteError(e, "追加退菜事件")
		}
		if e = insertPlatformOrderAudit(ctx, tx, command.PlatformActorID, command.TenantID, "order.item.return", "order_item_return", returnID, command.RequestID, command.StoreID); e != nil {
			return e
		}
		body, e := json.Marshal(out)
		if e != nil {
			return gerror.Wrap(e, "编码退菜响应")
		}
		res, e := tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET status='completed',lease_owner=NULL,lease_expires_at=NULL,resource_type='order_item_return',resource_id=?,response_code=200,response_body=? WHERE id=? AND status='processing' AND lease_owner=?", returnID, string(body), idem.ID, owner)
		if e != nil {
			return orderWriteError(e, "完成退菜请求")
		}
		if n, rowsErr := res.RowsAffected(); rowsErr != nil || n != 1 {
			return gerror.NewCode(consts.CodeConflict, "退菜请求完成状态丢失")
		}
		return nil
	})
	return
}

func proportionalAmount(total int64, cumulative, quantity uint64) (int64, error) {
	if total < 0 || quantity == 0 || cumulative > quantity {
		return 0, gerror.NewCode(consts.CodeConflict, "退菜金额计算基数无效")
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
			return orderWriteError(e, "占用加菜请求")
		}
		var idem idempotencyRow
		e = tx.Ctx(ctx).GetScan(&idem, "SELECT id,store_id,request_sha256,status,lease_owner,response_body FROM idempotency_requests WHERE tenant_id=? AND operation=? AND request_id=? FOR UPDATE", command.TenantID, addOrderItemsOperation, command.RequestID)
		if e != nil {
			return gerror.Wrap(e, "锁定加菜请求")
		}
		if idem.StoreID != command.StoreID || idem.RequestSHA256 != command.RequestSHA256 {
			return gerror.NewCode(consts.CodeConflict, "幂等键已被其他请求使用")
		}
		if idem.Status == "completed" {
			if e = json.Unmarshal([]byte(idem.ResponseBody), &out); e != nil {
				return gerror.WrapCode(consts.CodeInternal, e, "解码加菜重放响应")
			}
			out.Idempotent = true
			return nil
		}
		if idem.Status != "processing" || idem.LeaseOwner != owner {
			return gerror.NewCode(consts.CodeConflict, "加菜请求仍在处理中")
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
			return gerror.NewCode(consts.CodeNotFound, "未找到订单")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定加菜订单")
		}
		if orderRow.Held || (orderRow.Status != model.OrderStatusDraft && orderRow.Status != model.OrderStatusConfirmed) {
			return gerror.NewCode(consts.CodeConflict, "订单当前不允许加菜")
		}
		var numbering struct {
			BatchNo uint `orm:"batch_no"`
			LineNo  uint `orm:"line_no"`
		}
		if e = tx.Ctx(ctx).GetScan(&numbering, "SELECT COALESCE(MAX(batch_no),0)+1 batch_no,COALESCE(MAX(line_no),0) line_no FROM order_items WHERE tenant_id=? AND store_id=? AND order_id=?", command.TenantID, command.StoreID, command.OrderID); e != nil {
			return gerror.Wrap(e, "分配新增订单项编号")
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
			return orderWriteError(e, "更新加菜后的订单金额")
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
			return gerror.Wrap(e, "编码加菜事件")
		}
		_, e = tx.Model(dao.OrderEvents.Table()).Safe().Ctx(ctx).Data(do.OrderEvents{Id: ulid.Make().String(), TenantId: command.TenantID, StoreId: command.StoreID, OrderId: command.OrderID, SequenceNo: next, EventType: "order.items_added", FromStatus: orderRow.Status, ToStatus: orderRow.Status, ActorUserId: nullableOrderActor(command.ActorID), PlatformActorId: nullableOrderActor(command.PlatformActorID), RequestId: command.RequestID, Payload: string(payload)}).Insert()
		if e != nil {
			return orderWriteError(e, "追加加菜事件")
		}
		if e = insertPlatformOrderAudit(ctx, tx, command.PlatformActorID, command.TenantID, "order.items.add", "order", command.OrderID, command.RequestID, command.StoreID); e != nil {
			return e
		}
		out = model.OrderAddItemsResult{OrderID: command.OrderID, BatchNo: numbering.BatchNo, AddedItems: items, SubtotalAmount: subtotal, TotalAmount: total}
		body, e := json.Marshal(out)
		if e != nil {
			return gerror.Wrap(e, "编码加菜响应")
		}
		res, e := tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET status='completed',lease_owner=NULL,lease_expires_at=NULL,resource_type='order',resource_id=?,response_code=200,response_body=? WHERE id=? AND status='processing' AND lease_owner=?", command.OrderID, string(body), idem.ID, owner)
		if e != nil {
			return orderWriteError(e, "完成加菜请求")
		}
		if n, rowsErr := res.RowsAffected(); rowsErr != nil || n != 1 {
			return gerror.NewCode(consts.CodeConflict, "加菜请求完成状态丢失")
		}
		return nil
	})
	return
}

func insertOrderItem(ctx context.Context, tx gdb.TX, tenantID, storeID, orderID string, batchNo uint, item model.OrderItem) error {
	spec, err := json.Marshal(item.SpecSnapshot)
	if err != nil {
		return gerror.Wrap(err, "编码订单项规格快照")
	}
	modifiers, err := json.Marshal(item.ModifierSnapshot)
	if err != nil {
		return gerror.Wrap(err, "编码订单项加料快照")
	}
	combo, err := json.Marshal(item.ComboSnapshot)
	if err != nil {
		return gerror.Wrap(err, "编码订单项套餐快照")
	}
	_, err = tx.Model(dao.OrderItems.Table()).Safe().Ctx(ctx).Data(do.OrderItems{Id: item.ID, TenantId: tenantID, StoreId: storeID, OrderId: orderID, BatchNo: batchNo, LineNo: item.LineNo, SkuId: item.SKUID, ProductCode: item.ProductCode, ProductName: item.ProductName, SkuCode: item.SKUCode, SkuName: item.SKUName, SpecSnapshot: string(spec), ModifierSnapshot: string(modifiers), ComboSnapshot: string(combo), Quantity: item.Quantity, UnitPriceAmount: item.UnitPriceAmount, ModifierAmount: item.ModifierAmount, ComboDeltaAmount: item.ComboDeltaAmount, DiscountAmount: item.DiscountAmount, TotalAmount: item.TotalAmount, Status: item.Status, Note: item.Note, CreatedBy: nullableOrderActor(item.CreatedBy), PlatformCreatedBy: nullableOrderActor(item.PlatformCreatedBy)}).Insert()
	return orderWriteError(err, "写入订单项")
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
			return gerror.NewCode(consts.CodeNotFound, "未找到订单")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定订单")
		}
		if row.Held {
			return gerror.NewCode(consts.CodeConflict, "挂起订单必须恢复后才能流转状态")
		}
		if !validOrderTransition(row.Status, command.ToStatus) {
			return gerror.NewCode(consts.CodeConflict, "订单状态流转无效")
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
			return orderWriteError(e, "更新订单状态")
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
			return gerror.Wrap(e, "编码订单状态流转事件")
		}
		_, e = tx.Model(dao.OrderEvents.Table()).Safe().Ctx(ctx).Data(do.OrderEvents{Id: ulid.Make().String(), TenantId: command.TenantID, StoreId: command.StoreID, OrderId: command.OrderID, SequenceNo: next, EventType: "order.status_changed", FromStatus: row.Status, ToStatus: command.ToStatus, ActorUserId: nullableOrderActor(command.ActorID), PlatformActorId: nullableOrderActor(command.PlatformActorID), RequestId: command.RequestID, Payload: string(payload), CreatedAt: gtime.New(command.ChangedAt)}).Insert()
		if e != nil {
			return orderWriteError(e, "追加订单状态流转事件")
		}
		if e = insertPlatformOrderAudit(ctx, tx, command.PlatformActorID, command.TenantID, "order.status.transition", "order", command.OrderID, command.RequestID, command.StoreID); e != nil {
			return e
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
		return 0, gerror.Wrap(err, "分配订单事件序号")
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
			return gerror.NewCode(consts.CodeNotFound, "未找到订单")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定订单")
		}
		if row.Status != model.OrderStatusDraft {
			return gerror.NewCode(consts.CodeConflict, "只有草稿订单可以挂起或恢复")
		}
		if row.Held == command.Held {
			return gerror.NewCode(consts.CodeConflict, "订单已经处于请求的挂起状态")
		}
		_, e = tx.Ctx(ctx).Exec("UPDATE orders SET held=? WHERE tenant_id=? AND store_id=? AND id=?", command.Held, command.TenantID, command.StoreID, command.OrderID)
		if e != nil {
			return orderWriteError(e, "更新订单挂起状态")
		}
		next, e := nextOrderEventSequence(ctx, tx, command.TenantID, command.StoreID, command.OrderID)
		if e != nil {
			return e
		}
		payload, marshalErr := json.Marshal(struct {
			Held bool `json:"held"`
		}{command.Held})
		if marshalErr != nil {
			return gerror.Wrap(marshalErr, "编码订单挂起事件")
		}
		eventType := "order.held"
		if !command.Held {
			eventType = "order.resumed"
		}
		_, e = tx.Model(dao.OrderEvents.Table()).Safe().Ctx(ctx).Data(do.OrderEvents{Id: ulid.Make().String(), TenantId: command.TenantID, StoreId: command.StoreID, OrderId: command.OrderID, SequenceNo: next, EventType: eventType, FromStatus: row.Status, ToStatus: row.Status, ActorUserId: nullableOrderActor(command.ActorID), PlatformActorId: nullableOrderActor(command.PlatformActorID), RequestId: command.RequestID, Payload: string(payload)}).Insert()
		if e != nil {
			return orderWriteError(e, "追加订单挂起事件")
		}
		action := "order.hold"
		if !command.Held {
			action = "order.resume"
		}
		if e = insertPlatformOrderAudit(ctx, tx, command.PlatformActorID, command.TenantID, action, "order", command.OrderID, command.RequestID, command.StoreID); e != nil {
			return e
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
		// 仅尽力记录：记录失败时若连接丢失或发生死锁，处理租约到期后仍可被安全接管。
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
			return orderWriteError(e, "占用幂等订单请求")
		}
		var row idempotencyRow
		e = tx.Ctx(ctx).GetScan(&row, "SELECT id,store_id,request_sha256,status,lease_owner,lease_expires_at,response_code,response_body,(lease_expires_at<=UTC_TIMESTAMP(3)) lease_expired FROM idempotency_requests WHERE tenant_id=? AND operation=? AND request_id=? FOR UPDATE", command.Order.TenantID, createOrderOperation, command.RequestID)
		if e != nil {
			return gerror.Wrap(e, "锁定幂等订单请求")
		}
		if row.RequestSHA256 != command.RequestSHA256 || row.StoreID != command.Order.StoreID {
			return gerror.NewCode(consts.CodeConflict, "幂等键已被其他请求使用")
		}
		switch row.Status {
		case "completed":
			if e = json.Unmarshal([]byte(row.ResponseBody), &replay); e != nil {
				return gerror.WrapCode(consts.CodeInternal, e, "解码幂等订单响应")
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
				return gerror.NewCode(consts.CodeConflict, "幂等订单请求仍在处理中")
			}
			res, updateErr := tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET lease_owner=?,lease_expires_at=DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? SECOND),expires_at=DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR) WHERE id=? AND status='processing'", owner, idempotencyLeaseSeconds, idempotencyTTLHours, row.ID)
			if updateErr != nil {
				return gerror.Wrap(updateErr, "接管已过期的幂等订单请求")
			}
			n, updateErr := res.RowsAffected()
			if updateErr != nil || n != 1 {
				return gerror.NewCode(consts.CodeConflict, "幂等订单请求租约获取失败")
			}
			claimed = true
			return nil
		default:
			return gerror.NewCode(consts.CodeInternal, "幂等请求状态无效")
		}
	})
	return
}

func (r *MySQLRepository) complete(ctx context.Context, command model.OrderCreateCommand, owner string) (out model.OrderCreateResult, err error) {
	err = dao.Orders.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var idem idempotencyRow
		e := tx.Ctx(ctx).GetScan(&idem, "SELECT id,store_id,request_sha256,status,lease_owner,response_body FROM idempotency_requests WHERE tenant_id=? AND operation=? AND request_id=? FOR UPDATE", command.Order.TenantID, createOrderOperation, command.RequestID)
		if errors.Is(e, sql.ErrNoRows) || idem.ID == "" {
			return gerror.NewCode(consts.CodeConflict, "幂等订单请求记录丢失")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定已占用订单请求")
		}
		if idem.RequestSHA256 != command.RequestSHA256 || idem.StoreID != command.Order.StoreID {
			return gerror.NewCode(consts.CodeConflict, "幂等订单请求已发生变化")
		}
		if idem.Status == "completed" {
			if e = json.Unmarshal([]byte(idem.ResponseBody), &out); e != nil {
				return gerror.WrapCode(consts.CodeInternal, e, "解码已完成订单响应")
			}
			out.Order.TenantID = command.Order.TenantID
			out.Idempotent = true
			return nil
		}
		if idem.Status != "processing" || idem.LeaseOwner != owner {
			return gerror.NewCode(consts.CodeConflict, "幂等订单请求租约不属于当前处理方")
		}

		orderValue := command.Order
		orderValue.OrderNo = "O-" + orderValue.ID
		var sessionID any
		if orderValue.DiningSessionID != "" {
			var session struct {
				ID          string
				Status      string
				ServiceMode string `orm:"service_mode"`
			}
			e = tx.Ctx(ctx).GetScan(&session, "SELECT id,status,service_mode FROM dining_sessions WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", orderValue.TenantID, orderValue.StoreID, orderValue.DiningSessionID)
			if errors.Is(e, sql.ErrNoRows) || session.ID == "" {
				return gerror.NewCode(consts.CodeNotFound, "未找到就餐会话")
			}
			if e != nil {
				return gerror.Wrap(e, "锁定就餐会话")
			}
			if session.Status != model.DiningSessionOpen {
				return gerror.NewCode(consts.CodeConflict, "就餐会话未处于开启状态")
			}
			switch orderValue.OrderType {
			case model.OrderTypeDineIn:
				if session.ServiceMode != model.DiningServiceDineIn {
					return gerror.NewCode(consts.CodeConflict, "打包桌台不能开堂食订单")
				}
			case model.OrderTypeTakeaway:
				if session.ServiceMode != model.DiningServiceTakeaway {
					return gerror.NewCode(consts.CodeConflict, "堂食桌台不能开打包订单")
				}
			default:
				return gerror.NewCode(consts.CodeInvalidRequest, "该订单类型不能绑定桌台")
			}
			sessionID = orderValue.DiningSessionID
		}
		var publication struct{ ID string }
		e = tx.Ctx(ctx).GetScan(&publication, "SELECT id FROM store_menu_publications WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", orderValue.TenantID, orderValue.StoreID, orderValue.MenuPublicationID)
		if errors.Is(e, sql.ErrNoRows) || publication.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "未找到菜单发布记录")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定菜单发布记录")
		}

		_, e = tx.Model(dao.Orders.Table()).Safe().Ctx(ctx).Data(do.Orders{Id: orderValue.ID, TenantId: orderValue.TenantID, StoreId: orderValue.StoreID, OrderNo: orderValue.OrderNo, OrderType: orderValue.OrderType, FulfillmentType: orderValue.FulfillmentType, DiningSessionId: sessionID, MenuPublicationId: orderValue.MenuPublicationID, Status: orderValue.Status, Held: orderValue.Held, GuestCount: orderValue.GuestCount, SubtotalAmount: orderValue.SubtotalAmount, DiscountAmount: orderValue.DiscountAmount, ServiceChargeAmount: orderValue.ServiceChargeAmount, TaxAmount: orderValue.TaxAmount, RoundingAmount: orderValue.RoundingAmount, TotalAmount: orderValue.TotalAmount, Note: orderValue.Note, CreatedBy: nullableOrderActor(orderValue.CreatedBy), PlatformCreatedBy: nullableOrderActor(orderValue.PlatformCreatedBy)}).Insert()
		if e != nil {
			return orderWriteError(e, "写入订单")
		}
		var created struct {
			CreatedAt *gtime.Time `orm:"created_at"`
		}
		if e = tx.Ctx(ctx).GetScan(&created, "SELECT created_at FROM orders WHERE tenant_id=? AND store_id=? AND id=?", orderValue.TenantID, orderValue.StoreID, orderValue.ID); e != nil {
			return gerror.Wrap(e, "读取已创建订单时间")
		}
		if created.CreatedAt != nil {
			orderValue.CreatedAt = created.CreatedAt.Time
		}
		for _, item := range orderValue.Items {
			spec, marshalErr := json.Marshal(item.SpecSnapshot)
			if marshalErr != nil {
				return gerror.Wrap(marshalErr, "编码订单项规格快照")
			}
			modifiers, marshalErr := json.Marshal(item.ModifierSnapshot)
			if marshalErr != nil {
				return gerror.Wrap(marshalErr, "编码订单项加料快照")
			}
			combo, marshalErr := json.Marshal(item.ComboSnapshot)
			if marshalErr != nil {
				return gerror.Wrap(marshalErr, "编码订单项套餐快照")
			}
			_, e = tx.Model(dao.OrderItems.Table()).Safe().Ctx(ctx).Data(do.OrderItems{Id: item.ID, TenantId: orderValue.TenantID, StoreId: orderValue.StoreID, OrderId: orderValue.ID, BatchNo: 1, LineNo: item.LineNo, SkuId: item.SKUID, ProductCode: item.ProductCode, ProductName: item.ProductName, SkuCode: item.SKUCode, SkuName: item.SKUName, SpecSnapshot: string(spec), ModifierSnapshot: string(modifiers), ComboSnapshot: string(combo), Quantity: item.Quantity, UnitPriceAmount: item.UnitPriceAmount, ModifierAmount: item.ModifierAmount, ComboDeltaAmount: item.ComboDeltaAmount, DiscountAmount: item.DiscountAmount, TotalAmount: item.TotalAmount, Status: item.Status, Note: item.Note, CreatedBy: nullableOrderActor(item.CreatedBy), PlatformCreatedBy: nullableOrderActor(item.PlatformCreatedBy)}).Insert()
			if e != nil {
				return orderWriteError(e, "写入订单项")
			}
		}
		out = model.OrderCreateResult{Order: orderValue, Idempotent: false}
		payload, e := json.Marshal(struct {
			Order model.Order `json:"order"`
		}{orderValue})
		if e != nil {
			return gerror.Wrap(e, "编码订单创建事件")
		}
		_, e = tx.Model(dao.OrderEvents.Table()).Safe().Ctx(ctx).Data(do.OrderEvents{Id: ulid.Make().String(), TenantId: orderValue.TenantID, StoreId: orderValue.StoreID, OrderId: orderValue.ID, SequenceNo: 1, EventType: "order.created", FromStatus: nil, ToStatus: orderValue.Status, ActorUserId: nullableOrderActor(orderValue.CreatedBy), PlatformActorId: nullableOrderActor(command.PlatformActorID), RequestId: command.RequestID, Payload: string(payload)}).Insert()
		if e != nil {
			return orderWriteError(e, "写入订单创建事件")
		}
		if e = insertPlatformOrderAudit(ctx, tx, command.PlatformActorID, orderValue.TenantID, "order.create", "order", orderValue.ID, command.RequestID, orderValue.StoreID); e != nil {
			return e
		}
		body, e := json.Marshal(out)
		if e != nil {
			return gerror.Wrap(e, "编码幂等订单响应")
		}
		res, e := tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET status='completed',lease_owner=NULL,lease_expires_at=NULL,resource_type='order',resource_id=?,response_code=?,response_body=?,expires_at=DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR) WHERE id=? AND status='processing' AND lease_owner=?", orderValue.ID, createOrderResponseCode, string(body), idempotencyTTLHours, idem.ID, owner)
		if e != nil {
			return orderWriteError(e, "完成幂等订单请求")
		}
		n, e := res.RowsAffected()
		if e != nil || n != 1 {
			return gerror.NewCode(consts.CodeConflict, "幂等订单请求完成状态丢失")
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
		return orderWriteError(err, "持久化失败的幂等订单请求")
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return gerror.Wrap(err, "检查失败幂等订单请求更新结果")
	}
	if updated != 1 {
		return gerror.NewCode(consts.CodeConflict, "幂等订单请求租约在记录失败结果前丢失")
	}
	return nil
}

func decodePersistedFailure(body string) error {
	var failure persistedFailure
	if err := json.Unmarshal([]byte(body), &failure); err != nil {
		return gerror.WrapCode(consts.CodeInternal, err, "解码失败的幂等订单响应")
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
	// 锁超时、死锁和生成标识符重复均可在租约到期后安全重试，无需使幂等键失效。
	var my *mysqlDriver.MySQLError
	if errors.As(err, &my) && (my.Number == 1062 || my.Number == 1205 || my.Number == 1213) {
		return false
	}
	code := gerror.Code(err).Code()
	return code == consts.CodeInvalidRequest.Code() || code == consts.CodeNotFound.Code() || code == consts.CodeConflict.Code()
}

func nullableOrderActor(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func insertPlatformOrderAudit(ctx context.Context, tx gdb.TX, platformAdminID, tenantID, action, resourceType, resourceID, requestID, storeID string) error {
	if platformAdminID == "" {
		return nil
	}
	_, err := tx.Ctx(ctx).Exec(
		"INSERT INTO platform_audit_events (id,platform_admin_id,target_tenant_id,action,resource_type,resource_id,request_id,details) VALUES (?,?,?,?,?,?,?,JSON_OBJECT('storeId',?))",
		ulid.Make().String(), platformAdminID, tenantID, action, resourceType, resourceID, requestID, storeID,
	)
	return orderWriteError(err, "写入平台订单审计")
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
