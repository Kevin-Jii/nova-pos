package order

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math/big"
	"strings"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"
	"api-server/internal/model/entity"

	mysqlDriver "github.com/go-sql-driver/mysql"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/oklog/ulid/v2"
)

const (
	createOrderOperation     = "order.create"
	addOrderItemsOperation   = "order.add_items"
	acceptanceOperation      = "order.acceptance"
	returnOrderItemOperation = "order.return_item"
	idempotencyLeaseSeconds  = 30
	idempotencyTTLHours      = 24
	createOrderResponseCode  = 201
)

type MySQLRepository struct{}

// NewMySQLRepository 构造订单模块的 MySQL 仓储。
func NewMySQLRepository() *MySQLRepository { return &MySQLRepository{} }

var _ Repository = (*MySQLRepository)(nil)

// LoadOrderModificationContext 加载订单改单上下文，包含发布菜单、状态和挂单标记。
func (r *MySQLRepository) LoadOrderModificationContext(ctx context.Context, tenantID, storeID, orderID string) (*model.OrderModificationContext, error) {
	var row struct {
		ID                string `orm:"id"`
		MenuPublicationID string `orm:"menu_publication_id"`
		Status            string `orm:"status"`
		Held              bool   `orm:"held"`
		FulfillmentType   string `orm:"fulfillment_type"`
		SubtotalAmount    int64  `orm:"subtotal_amount"`
		DiscountAmount    int64  `orm:"discount_amount"`
		TaxAmount         int64  `orm:"tax_amount"`
	}
	err := dao.Orders.Ctx(ctx).Fields("id,menu_publication_id,status,held,fulfillment_type,subtotal_amount,discount_amount,tax_amount").Where(do.Orders{TenantId: tenantID, StoreId: storeID, Id: orderID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询订单修改上下文")
	}
	return &model.OrderModificationContext{OrderID: row.ID, MenuPublicationID: row.MenuPublicationID, Status: row.Status, Held: row.Held, FulfillmentType: row.FulfillmentType, SubtotalAmount: row.SubtotalAmount, DiscountAmount: row.DiscountAmount, TaxAmount: row.TaxAmount}, nil
}

// LoadStorePricingRules 读取门店服务费、打包费和抹零规则。
func (r *MySQLRepository) LoadStorePricingRules(ctx context.Context, tenantID, storeID string) (model.StorePricingRules, error) {
	return loadStorePricingRules(ctx, nil, tenantID, storeID)
}

// loadStorePricingRules 在事务内锁定门店行后读取计价规则，事务外则直接读取。
func loadStorePricingRules(ctx context.Context, tx gdb.TX, tenantID, storeID string) (model.StorePricingRules, error) {
	var row struct {
		ID                           string `orm:"id"`
		ServiceChargeRateBasisPoints int    `orm:"service_charge_rate_basis_points"`
		PackagingFeeAmount           int64  `orm:"packaging_fee_amount"`
		RoundingMode                 string `orm:"rounding_mode"`
	}
	query := "SELECT id,service_charge_rate_basis_points,packaging_fee_amount,rounding_mode FROM stores WHERE tenant_id=? AND id=?"
	var err error
	if tx != nil {
		err = tx.Ctx(ctx).GetScan(&row, query+" FOR UPDATE", tenantID, storeID)
	} else {
		err = dao.Orders.DB().GetScan(ctx, &row, query, tenantID, storeID)
	}
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return model.StorePricingRules{}, fail(consts.CodeNotFound, "未找到门店计价规则")
	}
	if err != nil {
		return model.StorePricingRules{}, gerror.Wrap(err, "查询门店计价规则")
	}
	if row.RoundingMode == "" {
		row.RoundingMode = model.StoreRoundingModeNone
	}
	return model.StorePricingRules{ServiceChargeRateBasisPoints: row.ServiceChargeRateBasisPoints, PackagingFeeAmount: row.PackagingFeeAmount, RoundingMode: row.RoundingMode}, nil
}

type orderItemRow struct {
	ID               string `orm:"id"`
	BatchNo          uint   `orm:"batch_no"`
	ProductName      string `orm:"product_name"`
	SKUName          string `orm:"sku_name"`
	Quantity         uint   `orm:"quantity"`
	TotalAmount      int64  `orm:"total_amount"`
	Status           string `orm:"status"`
	Note             string `orm:"note"`
	SpecSnapshot     string `orm:"spec_snapshot"`
	ModifierSnapshot string `orm:"modifier_snapshot"`
	ComboSnapshot    string `orm:"combo_snapshot"`
}

type returnedLine struct {
	OrderItemID string `orm:"order_item_id"`
	Quantity    uint   `orm:"quantity"`
	Amount      int64  `orm:"amount"`
}

// payableOrderLines 过滤已取消和已退菜的订单行，只保留仍需计费的行。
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
			return nil, fail(consts.CodeConflict, "订单商品的已退数量或金额无效")
		}
		remainingQty := row.Quantity - back.Quantity
		remainingAmount := row.TotalAmount - back.Amount
		if remainingQty == 0 {
			continue
		}
		summary, summaryErr := selectionSummaryFromSnapshots(row.SpecSnapshot, row.ModifierSnapshot, row.ComboSnapshot)
		if summaryErr != nil {
			return nil, summaryErr
		}
		items = append(items, model.OrderLine{ID: row.ID, ProductName: row.ProductName, SKUName: row.SKUName, Quantity: remainingQty, Amount: remainingAmount, Note: row.Note, SelectionSummary: summary, BatchNo: row.BatchNo})
	}
	return items, nil
}

// selectionSummaryFromSnapshots 解析订单行快照并生成规格、加料和套餐说明。
func selectionSummaryFromSnapshots(specRaw, modifierRaw, comboRaw string) (string, error) {
	var specs []model.OrderItemSpec
	var modifiers []model.OrderItemModifierGroup
	var combos []model.OrderItemComboGroup
	if err := decodeOrderSnapshot(specRaw, &specs); err != nil {
		return "", gerror.WrapCode(consts.CodeConflict, err, "订单规格快照无效")
	}
	if err := decodeOrderSnapshot(modifierRaw, &modifiers); err != nil {
		return "", gerror.WrapCode(consts.CodeConflict, err, "订单加料快照无效")
	}
	if err := decodeOrderSnapshot(comboRaw, &combos); err != nil {
		return "", gerror.WrapCode(consts.CodeConflict, err, "订单套餐快照无效")
	}
	return FormatSelectionSummary(specs, modifiers, combos), nil
}

func decodeOrderSnapshot(raw string, dest any) error {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return nil
	}
	return json.Unmarshal([]byte(raw), dest)
}

// GetOrder 查询订单头、仍需结账的明细，以及支付、退款、退菜和事件。订单不存在时返回空。
func (r *MySQLRepository) GetOrder(ctx context.Context, tenantID, storeID, orderID string) (*model.OrderDetail, error) {
	var header historyOrderHeader
	err := g.DB().GetScan(ctx, &header, historyOrderSelectSQL, tenantID, storeID, orderID)
	if errors.Is(err, sql.ErrNoRows) || header.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询订单")
	}
	var rows []orderItemRow
	err = dao.OrderItems.Ctx(ctx).Fields("id,product_name,sku_name,quantity,total_amount,status,note,spec_snapshot,modifier_snapshot,combo_snapshot,batch_no").Where(do.OrderItems{TenantId: tenantID, StoreId: storeID, OrderId: orderID}).OrderAsc("line_no").Scan(&rows)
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
	detail := header.toDetail(items)
	if detail.Payment.Payments, err = loadOrderPayments(ctx, tenantID, storeID, orderID); err != nil {
		return nil, err
	}
	if detail.Refund.Refunds, detail.Refund.CompletedAmount, detail.Refund.ReservedAmount, err = loadOrderRefunds(ctx, tenantID, storeID, orderID); err != nil {
		return nil, err
	}
	detail.Payment.PaidAmount = succeededPaymentAmount(detail.Payment.Payments)
	detail.Payment.RefundedAmount = detail.Refund.CompletedAmount
	detail.Refund.RefundableAmount = refundableAmount(detail.Payment.PaidAmount, detail.Refund.ReservedAmount)
	if detail.Events, err = loadOrderEvents(ctx, tenantID, storeID, orderID); err != nil {
		return nil, err
	}
	if detail.Returns, err = loadOrderReturns(ctx, tenantID, storeID, orderID); err != nil {
		return nil, err
	}
	return &detail, nil
}

// LoadDiningSession 按租户和门店读取就餐会话。记录不存在时返回空。
func (r *MySQLRepository) LoadDiningSession(ctx context.Context, tenantID, storeID, sessionID string) (*model.DiningSession, error) {
	var row struct {
		ID          string `orm:"id"`
		TableID     string `orm:"table_id"`
		Status      string `orm:"status"`
		ServiceMode string `orm:"service_mode"`
	}
	err := dao.DiningSessions.Ctx(ctx).Fields("id,table_id,status,service_mode").Where(do.DiningSessions{TenantId: tenantID, StoreId: storeID, Id: sessionID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询就餐会话")
	}
	return &model.DiningSession{ID: row.ID, TableID: row.TableID, Status: row.Status, ServiceMode: row.ServiceMode}, nil
}

// ListHeldOrders 查询当前门店仍挂起的草稿订单，并带上绑定桌台的编号。
func (r *MySQLRepository) ListHeldOrders(ctx context.Context, tenantID, storeID string) ([]model.HeldOrder, error) {
	type row struct {
		ID              string      `orm:"id"`
		OrderNo         string      `orm:"order_no"`
		OrderType       string      `orm:"order_type"`
		DiningSessionID string      `orm:"dining_session_id"`
		TableID         string      `orm:"table_id"`
		TableCode       string      `orm:"table_code"`
		GuestCount      uint        `orm:"guest_count"`
		ItemCount       uint        `orm:"item_count"`
		TotalAmount     int64       `orm:"total_amount"`
		Note            string      `orm:"note"`
		CreatedAt       *gtime.Time `orm:"created_at"`
	}
	var rows []row
	query := "SELECT o.id,o.order_no,o.order_type,IFNULL(o.dining_session_id,'') dining_session_id,IFNULL(s.table_id,'') table_id,IFNULL(t.code,'') table_code,o.guest_count,o.total_amount,o.note,o.created_at," +
		"(SELECT COUNT(*) FROM order_items i WHERE i.tenant_id=o.tenant_id AND i.store_id=o.store_id AND i.order_id=o.id) item_count " +
		"FROM orders o " +
		"LEFT JOIN dining_sessions s ON s.tenant_id=o.tenant_id AND s.store_id=o.store_id AND s.id=o.dining_session_id " +
		"LEFT JOIN dining_tables t ON t.tenant_id=o.tenant_id AND t.store_id=o.store_id AND t.id=s.table_id " +
		"WHERE o.tenant_id=? AND o.store_id=? AND o.held=1 AND o.status=? " +
		"ORDER BY o.created_at ASC,o.id ASC LIMIT 100"
	if err := g.DB().GetScan(ctx, &rows, query, tenantID, storeID, model.OrderStatusDraft); err != nil {
		return nil, gerror.Wrap(err, "查询挂单")
	}
	out := make([]model.HeldOrder, 0, len(rows))
	for _, item := range rows {
		held := model.HeldOrder{ID: item.ID, OrderNo: item.OrderNo, OrderType: item.OrderType, DiningSessionID: item.DiningSessionID, TableID: item.TableID, TableCode: item.TableCode, GuestCount: item.GuestCount, ItemCount: item.ItemCount, TotalAmount: item.TotalAmount, Note: item.Note}
		if item.CreatedAt != nil {
			held.CreatedAt = item.CreatedAt.Time
		}
		out = append(out, held)
	}
	return out, nil
}

// LoadPublication 按发布记录 ID 加载门店菜单快照，记录不存在时返回空。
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

// ReturnOrderItem 在事务中占用幂等键，按原明细成交价记录退菜，再用同一门店公式重算订单头。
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
			return fail(consts.CodeConflict, "幂等键已被其他请求使用")
		}
		if idem.Status == "completed" {
			if e = json.Unmarshal([]byte(idem.ResponseBody), &out); e != nil {
				return gerror.WrapCode(consts.CodeInternal, e, "解码退菜重放响应")
			}
			out.Idempotent = true
			return nil
		}
		if idem.Status != "processing" || idem.LeaseOwner != owner {
			return fail(consts.CodeConflict, "退菜请求仍在处理中")
		}
		var orderRow struct {
			ID              string `orm:"id"`
			Status          string `orm:"status"`
			Held            bool   `orm:"held"`
			FulfillmentType string `orm:"fulfillment_type"`
			SubtotalAmount  int64  `orm:"subtotal_amount"`
			DiscountAmount  int64  `orm:"discount_amount"`
			TaxAmount       int64  `orm:"tax_amount"`
			TotalAmount     int64  `orm:"total_amount"`
		}
		e = tx.Ctx(ctx).GetScan(&orderRow, "SELECT id,status,held,fulfillment_type,subtotal_amount,discount_amount,tax_amount,total_amount FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if errors.Is(e, sql.ErrNoRows) || orderRow.ID == "" {
			return fail(consts.CodeNotFound, "未找到订单")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定退菜订单")
		}
		if orderRow.Held || (orderRow.Status != model.OrderStatusConfirmed && orderRow.Status != model.OrderStatusPreparing && orderRow.Status != model.OrderStatusReady) {
			return fail(consts.CodeConflict, "订单当前不允许退菜")
		}
		var item struct {
			ID          string `orm:"id"`
			Quantity    uint   `orm:"quantity"`
			TotalAmount int64  `orm:"total_amount"`
			Status      string `orm:"status"`
		}
		e = tx.Ctx(ctx).GetScan(&item, "SELECT id,quantity,total_amount,status FROM order_items WHERE tenant_id=? AND store_id=? AND order_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID, command.OrderItemID)
		if errors.Is(e, sql.ErrNoRows) || item.ID == "" {
			return fail(consts.CodeNotFound, "未找到订单项")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定退菜订单项")
		}
		if item.Status != model.OrderItemStatusActive && item.Status != "partially_returned" {
			return fail(consts.CodeConflict, "订单项当前不允许退菜")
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
			return fail(consts.CodeConflict, "退菜数量超过已点数量")
		}
		targetAmount, e := proportionalAmount(item.TotalAmount, cumulative, uint64(item.Quantity))
		if e != nil {
			return e
		}
		returnAmount := targetAmount - returned.Amount
		rules, e := loadStorePricingRules(ctx, tx, command.TenantID, command.StoreID)
		if e != nil {
			return e
		}
		charges, e := chargesAfterItemReturn(orderRow.SubtotalAmount, orderRow.DiscountAmount, orderRow.TaxAmount, returnAmount, orderRow.FulfillmentType, rules)
		if e != nil {
			return e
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
		if _, e = tx.Ctx(ctx).Exec("UPDATE orders SET subtotal_amount=?,discount_amount=?,service_charge_amount=?,packaging_fee_amount=?,tax_amount=?,rounding_amount=?,total_amount=? WHERE tenant_id=? AND store_id=? AND id=?", charges.SubtotalAmount, charges.DiscountAmount, charges.ServiceChargeAmount, charges.PackagingFeeAmount, charges.TaxAmount, charges.RoundingAmount, charges.TotalAmount, command.TenantID, command.StoreID, command.OrderID); e != nil {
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
			return fail(consts.CodeConflict, "退菜请求完成状态丢失")
		}
		return nil
	})
	return
}

// proportionalAmount 按累计数量占总数量的比例分摊金额，基数无效或溢出时返回错误。
func proportionalAmount(total int64, cumulative, quantity uint64) (int64, error) {
	if total < 0 || quantity == 0 || cumulative > quantity {
		return 0, fail(consts.CodeConflict, "退菜金额计算基数无效")
	}
	value := new(big.Int).Mul(big.NewInt(total), new(big.Int).SetUint64(cumulative))
	value.Quo(value, new(big.Int).SetUint64(quantity))
	if !value.IsInt64() {
		return 0, amountOverflow()
	}
	return value.Int64(), nil
}

// AddOrderItems 在事务中占用幂等键，向已有订单追加菜品并更新金额。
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
			return fail(consts.CodeConflict, "幂等键已被其他请求使用")
		}
		if idem.Status == "completed" {
			if e = json.Unmarshal([]byte(idem.ResponseBody), &out); e != nil {
				return gerror.WrapCode(consts.CodeInternal, e, "解码加菜重放响应")
			}
			out.Idempotent = true
			return nil
		}
		if idem.Status != "processing" || idem.LeaseOwner != owner {
			return fail(consts.CodeConflict, "加菜请求仍在处理中")
		}
		var orderRow struct {
			ID              string `orm:"id"`
			Status          string `orm:"status"`
			Held            bool   `orm:"held"`
			FulfillmentType string `orm:"fulfillment_type"`
			SubtotalAmount  int64  `orm:"subtotal_amount"`
			DiscountAmount  int64  `orm:"discount_amount"`
			TaxAmount       int64  `orm:"tax_amount"`
		}
		e = tx.Ctx(ctx).GetScan(&orderRow, "SELECT id,status,held,fulfillment_type,subtotal_amount,discount_amount,tax_amount FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if errors.Is(e, sql.ErrNoRows) || orderRow.ID == "" {
			return fail(consts.CodeNotFound, "未找到订单")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定加菜订单")
		}
		if orderRow.Held || (orderRow.Status != model.OrderStatusDraft && orderRow.Status != model.OrderStatusConfirmed) {
			return fail(consts.CodeConflict, "订单当前不允许加菜")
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
		rules, e := loadStorePricingRules(ctx, tx, command.TenantID, command.StoreID)
		if e != nil {
			return e
		}
		charges, e := applyStoreCharges(subtotal, orderRow.DiscountAmount, orderRow.TaxAmount, orderRow.FulfillmentType, rules)
		if e != nil {
			return e
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE orders SET subtotal_amount=?,discount_amount=?,service_charge_amount=?,packaging_fee_amount=?,tax_amount=?,rounding_amount=?,total_amount=? WHERE tenant_id=? AND store_id=? AND id=?", charges.SubtotalAmount, charges.DiscountAmount, charges.ServiceChargeAmount, charges.PackagingFeeAmount, charges.TaxAmount, charges.RoundingAmount, charges.TotalAmount, command.TenantID, command.StoreID, command.OrderID); e != nil {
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
		out = model.OrderAddItemsResult{OrderID: command.OrderID, BatchNo: numbering.BatchNo, AddedItems: items, SubtotalAmount: charges.SubtotalAmount, DiscountAmount: charges.DiscountAmount, ServiceChargeAmount: charges.ServiceChargeAmount, PackagingFeeAmount: charges.PackagingFeeAmount, TaxAmount: charges.TaxAmount, RoundingAmount: charges.RoundingAmount, TotalAmount: charges.TotalAmount}
		body, e := json.Marshal(out)
		if e != nil {
			return gerror.Wrap(e, "编码加菜响应")
		}
		res, e := tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET status='completed',lease_owner=NULL,lease_expires_at=NULL,resource_type='order',resource_id=?,response_code=200,response_body=? WHERE id=? AND status='processing' AND lease_owner=?", command.OrderID, string(body), idem.ID, owner)
		if e != nil {
			return orderWriteError(e, "完成加菜请求")
		}
		if n, rowsErr := res.RowsAffected(); rowsErr != nil || n != 1 {
			return fail(consts.CodeConflict, "加菜请求完成状态丢失")
		}
		return nil
	})
	return
}

// insertOrderItem 把规格、加料和套餐快照编码后插入一条订单明细。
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

// TransitionOrder 锁定订单后按合法状态图迁移状态，并写入订单事件。
func (r *MySQLRepository) TransitionOrder(ctx context.Context, command model.OrderTransitionCommand) (out model.OrderTransitionResult, err error) {
	err = dao.Orders.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var row struct {
			ID               string `orm:"id"`
			Status           string `orm:"status"`
			Held             bool   `orm:"held"`
			TotalAmount      int64  `orm:"total_amount"`
			DiningSessionID  string `orm:"dining_session_id"`
			AcceptanceStatus string `orm:"acceptance_status"`
		}
		e := tx.Ctx(ctx).GetScan(&row, "SELECT id,status,held,total_amount,COALESCE(dining_session_id,'') dining_session_id,acceptance_status FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if errors.Is(e, sql.ErrNoRows) || row.ID == "" {
			return fail(consts.CodeNotFound, "未找到订单")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定订单")
		}
		if row.Held {
			return fail(consts.CodeConflict, "挂起订单必须恢复后才能流转状态")
		}
		if !validOrderTransition(row.Status, command.ToStatus) {
			return fail(consts.CodeConflict, "订单状态流转无效")
		}
		if acceptanceBlocksKitchen(row.AcceptanceStatus, command.ToStatus) {
			return fail(consts.CodeConflict, "扫码订单需先接单")
		}
		if command.ToStatus == model.OrderStatusCanceled {
			// 已收款的订单不能直接取消，否则钱留在账上无处可退；先走退款再取消。
			var paid struct {
				Count int `orm:"count"`
			}
			e = tx.Ctx(ctx).GetScan(&paid, "SELECT COUNT(*) AS count FROM payment_transactions WHERE tenant_id=? AND store_id=? AND order_id=? AND status='succeeded'", command.TenantID, command.StoreID, command.OrderID)
			if e != nil {
				return gerror.Wrap(e, "检查订单收款状态")
			}
			if paid.Count > 0 {
				return fail(consts.CodeConflict, "订单已收款，不能直接取消，请先办理退款")
			}
		}
		paidAmount := func() (int64, error) {
			var aggregate struct {
				Paid int64 `orm:"paid"`
			}
			e := tx.Ctx(ctx).GetScan(&aggregate, "SELECT COALESCE(SUM(amount),0) paid FROM payment_transactions WHERE tenant_id=? AND store_id=? AND order_id=? AND status='succeeded'", command.TenantID, command.StoreID, command.OrderID)
			if e != nil {
				return 0, gerror.Wrap(e, "汇总订单已付金额")
			}
			return aggregate.Paid, nil
		}
		if command.ToStatus == model.OrderStatusCompleted {
			// 未结清的订单不能完成：正常流程里结清后由系统在收款/出餐时自动完成，这里是兜底校验。
			paid, e := paidAmount()
			if e != nil {
				return e
			}
			if paid < row.TotalAmount {
				return fail(consts.CodeConflict, "订单尚未结清，不能完成订单")
			}
		}
		applyTransition := func(from, to string) error {
			query := "UPDATE orders SET status=?"
			args := []any{to}
			switch to {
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
			if _, e := tx.Ctx(ctx).Exec(query, args...); e != nil {
				return orderWriteError(e, "更新订单状态")
			}
			next, e := nextOrderEventSequence(ctx, tx, command.TenantID, command.StoreID, command.OrderID)
			if e != nil {
				return e
			}
			payload, e := json.Marshal(struct {
				FromStatus string `json:"fromStatus"`
				ToStatus   string `json:"toStatus"`
			}{from, to})
			if e != nil {
				return gerror.Wrap(e, "编码订单状态流转事件")
			}
			_, e = tx.Model(dao.OrderEvents.Table()).Safe().Ctx(ctx).Data(do.OrderEvents{Id: ulid.Make().String(), TenantId: command.TenantID, StoreId: command.StoreID, OrderId: command.OrderID, SequenceNo: next, EventType: "order.status_changed", FromStatus: from, ToStatus: to, ActorUserId: nullableOrderActor(command.ActorID), PlatformActorId: nullableOrderActor(command.PlatformActorID), RequestId: command.RequestID, Payload: string(payload), CreatedAt: gtime.New(command.ChangedAt)}).Insert()
			if e != nil {
				return orderWriteError(e, "追加订单状态流转事件")
			}
			return nil
		}
		if e := applyTransition(row.Status, command.ToStatus); e != nil {
			return e
		}
		finalStatus := command.ToStatus
		if command.ToStatus == model.OrderStatusReady {
			// 已结清的订单出餐即自动完成，不再等人工点完成。
			paid, e := paidAmount()
			if e != nil {
				return e
			}
			if paid >= row.TotalAmount {
				if e := applyTransition(model.OrderStatusReady, model.OrderStatusCompleted); e != nil {
					return e
				}
				finalStatus = model.OrderStatusCompleted
			}
		}
		// 订单取消或完成后，若会话内再无未结清的活动订单，自动关台（计时结束、桌台释放）。
		if (finalStatus == model.OrderStatusCanceled || finalStatus == model.OrderStatusCompleted) && row.DiningSessionID != "" {
			if e := closeSessionIfAllOrdersFinished(ctx, tx, command.TenantID, command.StoreID, row.DiningSessionID, command.ChangedAt); e != nil {
				return e
			}
		}
		if e = insertPlatformOrderAudit(ctx, tx, command.PlatformActorID, command.TenantID, "order.status.transition", "order", command.OrderID, command.RequestID, command.StoreID); e != nil {
			return e
		}
		out = model.OrderTransitionResult{OrderID: command.OrderID, FromStatus: row.Status, ToStatus: finalStatus}
		return nil
	})
	return
}

// validOrderTransition 判断订单是否允许从当前状态迁移到目标状态。
func validOrderTransition(from, to string) bool {
	switch from {
	case model.OrderStatusDraft:
		return to == model.OrderStatusConfirmed || to == model.OrderStatusCanceled
	case model.OrderStatusConfirmed:
		return to == model.OrderStatusPreparing || to == model.OrderStatusCanceled
	case model.OrderStatusPreparing:
		return to == model.OrderStatusReady || to == model.OrderStatusCanceled
	case model.OrderStatusReady:
		return to == model.OrderStatusCompleted || to == model.OrderStatusCanceled
	default:
		return false
	}
}

// nextOrderEventSequence 在事务中分配下一个订单事件序号。
func nextOrderEventSequence(ctx context.Context, tx gdb.TX, tenantID, storeID, orderID string) (uint64, error) {
	var next struct {
		Sequence uint64 `orm:"next_sequence"`
	}
	if err := tx.Ctx(ctx).GetScan(&next, "SELECT COALESCE(MAX(sequence_no),0)+1 next_sequence FROM order_events WHERE tenant_id=? AND store_id=? AND order_id=?", tenantID, storeID, orderID); err != nil {
		return 0, gerror.Wrap(err, "分配订单事件序号")
	}
	return next.Sequence, nil
}

// SetOrderHeld 锁定订单后设置或取消挂单标记，并写入相应事件。
func (r *MySQLRepository) SetOrderHeld(ctx context.Context, command model.OrderHeldCommand) (out model.OrderHeldResult, err error) {
	err = dao.Orders.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var row struct {
			ID     string `orm:"id"`
			Status string `orm:"status"`
			Held   bool   `orm:"held"`
		}
		e := tx.Ctx(ctx).GetScan(&row, "SELECT id,status,held FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if errors.Is(e, sql.ErrNoRows) || row.ID == "" {
			return fail(consts.CodeNotFound, "未找到订单")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定订单")
		}
		if row.Status != model.OrderStatusDraft {
			return fail(consts.CodeConflict, "只有草稿订单可以挂起或恢复")
		}
		if row.Held == command.Held {
			return fail(consts.CodeConflict, "订单已经处于请求的挂起状态")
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

// CreateOrder 先占用创建订单的幂等请求，未占用到则回放已有结果，否则落库新订单。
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

// claim 插入或续租创建订单的幂等请求，成功占用则返回可写入，否则返回已有回放结果。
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
			return fail(consts.CodeConflict, "幂等键已被其他请求使用")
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
				return fail(consts.CodeConflict, "幂等订单请求仍在处理中")
			}
			res, updateErr := tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET lease_owner=?,lease_expires_at=DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? SECOND),expires_at=DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR) WHERE id=? AND status='processing'", owner, idempotencyLeaseSeconds, idempotencyTTLHours, row.ID)
			if updateErr != nil {
				return gerror.Wrap(updateErr, "接管已过期的幂等订单请求")
			}
			n, updateErr := res.RowsAffected()
			if updateErr != nil || n != 1 {
				return fail(consts.CodeConflict, "幂等订单请求租约获取失败")
			}
			claimed = true
			return nil
		default:
			return fail(consts.CodeInternal, "幂等请求状态无效")
		}
	})
	return
}

// complete 在事务中写入订单、明细和事件，并把幂等请求标记为成功。
func (r *MySQLRepository) complete(ctx context.Context, command model.OrderCreateCommand, owner string) (out model.OrderCreateResult, err error) {
	err = dao.Orders.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var idem idempotencyRow
		e := tx.Ctx(ctx).GetScan(&idem, "SELECT id,store_id,request_sha256,status,lease_owner,response_body FROM idempotency_requests WHERE tenant_id=? AND operation=? AND request_id=? FOR UPDATE", command.Order.TenantID, createOrderOperation, command.RequestID)
		if errors.Is(e, sql.ErrNoRows) || idem.ID == "" {
			return fail(consts.CodeConflict, "幂等订单请求记录丢失")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定已占用订单请求")
		}
		if idem.RequestSHA256 != command.RequestSHA256 || idem.StoreID != command.Order.StoreID {
			return fail(consts.CodeConflict, "幂等订单请求已发生变化")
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
			return fail(consts.CodeConflict, "幂等订单请求租约不属于当前处理方")
		}

		orderValue := command.Order
		orderValue.OrderNo = "O-" + orderValue.ID
		rules, rulesErr := loadStorePricingRules(ctx, tx, orderValue.TenantID, orderValue.StoreID)
		if rulesErr != nil {
			return rulesErr
		}
		charges, rulesErr := applyStoreCharges(orderValue.SubtotalAmount, orderValue.DiscountAmount, orderValue.TaxAmount, orderValue.FulfillmentType, rules)
		if rulesErr != nil {
			return rulesErr
		}
		assignCharges(&orderValue, charges)
		var sessionID any
		if orderValue.DiningSessionID != "" {
			var session struct {
				ID          string
				Status      string
				ServiceMode string `orm:"service_mode"`
			}
			e = tx.Ctx(ctx).GetScan(&session, "SELECT id,status,service_mode FROM dining_sessions WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", orderValue.TenantID, orderValue.StoreID, orderValue.DiningSessionID)
			if errors.Is(e, sql.ErrNoRows) || session.ID == "" {
				return fail(consts.CodeNotFound, "未找到就餐会话")
			}
			if e != nil {
				return gerror.Wrap(e, "锁定就餐会话")
			}
			if session.Status != model.DiningSessionOpen || session.ID == "" {
				if orderValue.OrderType == model.OrderTypeDineIn {
					return fail(consts.CodeConflict, "堂食必须绑定已开台桌台")
				}
				return fail(consts.CodeConflict, "就餐会话未处于开启状态")
			}
			switch orderValue.OrderType {
			case model.OrderTypeDineIn:
				if session.ServiceMode != model.DiningServiceDineIn {
					return fail(consts.CodeConflict, "堂食必须绑定已开台桌台")
				}
			case model.OrderTypeTakeaway:
				if session.ServiceMode != model.DiningServiceTakeaway {
					return fail(consts.CodeConflict, "外带订单必须绑定已开台的外带桌")
				}
			default:
				return fail(consts.CodeInvalidRequest, "该订单类型不能绑定桌台")
			}
			sessionID = orderValue.DiningSessionID
		}
		var publication struct{ ID string }
		e = tx.Ctx(ctx).GetScan(&publication, "SELECT id FROM store_menu_publications WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", orderValue.TenantID, orderValue.StoreID, orderValue.MenuPublicationID)
		if errors.Is(e, sql.ErrNoRows) || publication.ID == "" {
			return fail(consts.CodeNotFound, "未找到菜单发布记录")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定菜单发布记录")
		}

		_, e = tx.Model(dao.Orders.Table()).Safe().Ctx(ctx).Data(do.Orders{Id: orderValue.ID, TenantId: orderValue.TenantID, StoreId: orderValue.StoreID, OrderNo: orderValue.OrderNo, OrderType: orderValue.OrderType, FulfillmentType: orderValue.FulfillmentType, DiningSessionId: sessionID, MenuPublicationId: orderValue.MenuPublicationID, Status: orderValue.Status, Held: orderValue.Held, GuestCount: orderValue.GuestCount, SubtotalAmount: orderValue.SubtotalAmount, DiscountAmount: orderValue.DiscountAmount, ServiceChargeAmount: orderValue.ServiceChargeAmount, PackagingFeeAmount: orderValue.PackagingFeeAmount, TaxAmount: orderValue.TaxAmount, RoundingAmount: orderValue.RoundingAmount, TotalAmount: orderValue.TotalAmount, Note: orderValue.Note, CreatedBy: nullableOrderActor(orderValue.CreatedBy), PlatformCreatedBy: nullableOrderActor(orderValue.PlatformCreatedBy)}).Insert()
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
			return fail(consts.CodeConflict, "幂等订单请求完成状态丢失")
		}
		return nil
	})
	return
}

// markFailed 把可持久化的业务失败写入幂等请求，供后续相同请求回放。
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
		return fail(consts.CodeConflict, "幂等订单请求租约在记录失败结果前丢失")
	}
	return nil
}

// decodePersistedFailure 从已保存的幂等失败响应中还原对应业务错误。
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
	return fail(code, failure.Message)
}

// isPersistentBusinessError 判断错误是否应写入幂等失败；死锁、重复键等瞬时冲突不持久化。
func isPersistentBusinessError(err error) bool {
	// 锁超时、死锁和生成标识符重复均可在租约到期后安全重试，无需使幂等键失效。
	var my *mysqlDriver.MySQLError
	if errors.As(err, &my) && (my.Number == 1062 || my.Number == 1205 || my.Number == 1213) {
		return false
	}
	code := gerror.Code(err).Code()
	return code == consts.CodeInvalidRequest.Code() || code == consts.CodeNotFound.Code() || code == consts.CodeConflict.Code()
}

// nullableOrderActor 空的操作者 ID 转为 SQL NULL，否则返回原值。
func nullableOrderActor(value string) any {
	if value == "" {
		return nil
	}
	return value
}

// insertPlatformOrderAudit 当存在平台管理员 ID 时写入平台订单审计事件，否则跳过。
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

// orderWriteError 把 MySQL 唯一冲突、死锁和锁等待等错误映射为对应业务错误。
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
