package order

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

// PublicOrderRepository 是公开下单所需的可选仓储能力，由 MySQL 仓储实现。
// 与 finance 的 WechatPayRepository、catalog 的 PublicStoreRepository 同一模式：
// 主 Repository 接口不膨胀，未实现该接口的仓储（如测试替身）走公开下单时明确报未启用。
type PublicOrderRepository interface {
	// LoadLatestPublication 返回门店最新一次已发布菜单，不存在时返回空。
	LoadLatestPublication(context.Context, string, string) (*model.MenuPublication, error)
	// EnsureGuestDiningSession 返回桌台当前开放的堂食会话；不存在时以顾客自助
	// 开台方式创建（同桌并发由仓储在事务内锁定桌台行保证只开一台）。
	EnsureGuestDiningSession(context.Context, model.DiningSession) (*model.DiningSession, error)
	// MarkOrderSource 把订单来源标记为扫码点餐（qr_order）。订单创建命令模型
	// 暂无来源字段，先以定向更新补标；失败不影响已创建的订单。
	MarkOrderSource(context.Context, string, string, string) error
	// LookupCompletedOrderID 按幂等键查找已完成的开单或加菜，返回订单 ID。未命中时为空。
	LookupCompletedOrderID(context.Context, string, string, string) (string, error)
	// FindAppendableScanOrder 返回同桌最近一张仍可加菜的扫码订单。没有时为空。
	FindAppendableScanOrder(context.Context, string, string, string) (string, error)
	// MarkScanAcceptancePending 把订单标为待接单，并记下待接单批次。新单可同时标记来源。
	MarkScanAcceptancePending(context.Context, string, string, string, uint, bool) error
	// DecideOrderAcceptance 在事务内接单或拒单，并占用幂等键。
	DecideOrderAcceptance(context.Context, model.OrderAcceptanceCommand) (model.OrderAcceptanceResult, error)
}

// publicRepository 返回公开下单仓储，未实现时返回内部错误。
func (s *Service) publicRepository() (PublicOrderRepository, error) {
	repo, ok := s.repository.(PublicOrderRepository)
	if !ok || repo == nil {
		return nil, fail(consts.CodeInternal, "公开下单仓储未启用")
	}
	return repo, nil
}

// PublicOrderInput 是顾客下单入参（桌码归属校验已在控制器完成，这里只做业务校验）。
type PublicOrderInput struct {
	GuestCount uint
	Note       string
	Items      []PublicOrderItemInput
}

// PublicOrderItemInput 是顾客下单行：加料只带平铺的加料项 ID，分组由服务端按快照还原。
type PublicOrderItemInput struct {
	SKUID           string
	Quantity        uint
	ModifierItemIDs []string
}

// CreatePublicOrder 顾客扫码下单：基础入参校验 → 按桌确保堂食会话（未开台自动
// 开台）→ 取门店最新发布菜单 → 把加料平铺 ID 按快照还原为分组选择 → 复用收银台
// 同一条定价/计费/幂等链路落单。同桌已有可加菜的扫码单时追加批次，而不是再开一单。
// 无员工身份：订单 created_by 为空，来源标记 qr_order。
// 顾客提交后订单仍立即确认，支付继续接受 confirmed；接单进度另记为待接单。
func (s *Service) CreatePublicOrder(ctx context.Context, tenantID, storeID, tableID, requestID string, in PublicOrderInput) (*model.PublicOrder, error) {
	// 入参合法性由接口层 CreatePublicOrderReq 的 v 标签校验，服务层只做归一化；
	// 订单内容的结构校验在下方复用收银台同一条 validateInput 链路。
	tenantID, storeID, tableID, requestID = strings.TrimSpace(tenantID), strings.TrimSpace(storeID), strings.TrimSpace(tableID), strings.TrimSpace(requestID)
	repo, err := s.publicRepository()
	if err != nil {
		return nil, err
	}
	if requestID == "" || utf8.RuneCountInString(requestID) > 128 {
		return nil, fail(consts.CodeInvalidRequest, "requestId、publicationId、guestCount、订单项和备注必须符合限制")
	}
	replayID, err := repo.LookupCompletedOrderID(ctx, tenantID, storeID, requestID)
	if err != nil {
		return nil, preserveCode(err, "查询下单幂等记录")
	}
	if replayID != "" {
		return s.publicOrderForTable(ctx, tenantID, storeID, tableID, replayID)
	}
	session, err := repo.EnsureGuestDiningSession(ctx, model.DiningSession{
		ID: s.newID(), TenantID: tenantID, StoreID: storeID, TableID: tableID,
		GuestCount: in.GuestCount, ServiceMode: model.DiningServiceDineIn,
		Status: model.DiningSessionOpen, OpenedAt: s.now(), Note: "顾客扫码自助开台",
	})
	if err != nil {
		return nil, preserveCode(err, "开启就餐会话")
	}
	appendableID, err := repo.FindAppendableScanOrder(ctx, tenantID, storeID, session.ID)
	if err != nil {
		return nil, preserveCode(err, "查询同桌扫码订单")
	}
	if appendableID != "" {
		return s.appendPublicOrder(ctx, repo, tenantID, storeID, tableID, appendableID, requestID, in)
	}
	publication, err := repo.LoadLatestPublication(ctx, tenantID, storeID)
	if err != nil {
		return nil, preserveCode(err, "加载最新发布菜单")
	}
	if publication == nil {
		return nil, fail(consts.CodeNotFound, "门店尚未发布菜单")
	}
	var snapshot model.MenuSnapshot
	if err = json.Unmarshal(publication.Snapshot, &snapshot); err != nil {
		return nil, gerror.WrapCode(consts.CodeInternal, err, "解码菜单发布记录")
	}
	items, err := translatePublicItems(snapshot, in.Items)
	if err != nil {
		return nil, err
	}
	input := CreateOrderInput{
		OrderType: model.OrderTypeDineIn, SessionID: session.ID,
		PublicationID: publication.ID, GuestCount: in.GuestCount,
		Note: in.Note, Items: items,
	}
	normalizeInput(&input)
	if err = validateInput(requestID, input); err != nil {
		return nil, err
	}
	actor := Actor{TenantID: tenantID, StoreID: storeID}
	result, err := s.createFromPublication(ctx, actor, storeID, requestID, input, publication)
	if err != nil {
		return nil, err
	}
	// 顾客提交即确认：扫码订单落单后直接流转到已确认，顾客才能紧接着发起支付
	// （支付只接受 confirmed/preparing/ready）。接单不改变这个状态。
	// 按当前状态判定，幂等重放时已确认的订单不会重复流转。
	detail, err := s.repository.GetOrder(ctx, tenantID, storeID, result.Order.ID)
	if err != nil {
		return nil, preserveCode(err, "读取顾客订单")
	}
	if detail != nil && detail.Status == model.OrderStatusDraft {
		if _, err := s.repository.TransitionOrder(ctx, model.OrderTransitionCommand{
			TenantID: tenantID, StoreID: storeID, OrderID: result.Order.ID,
			ToStatus: model.OrderStatusConfirmed, RequestID: requestID,
			ChangedAt: s.now().UTC(),
		}); err != nil {
			return nil, preserveCode(err, "确认顾客订单")
		}
		if s.printNotifier != nil {
			s.printNotifier.NotifyOrderConfirmed(ctx, tenantID, storeID, result.Order.ID)
		}
	}
	// 来源和待接单标记失败不回滚订单：订单已落库且幂等，标记只是运营区分字段。
	// 只在接单状态仍为 none 时写成待接单，避免幂等重放把已接单打回待接单。
	_ = repo.MarkOrderSource(ctx, tenantID, storeID, result.Order.ID)
	_ = repo.MarkScanAcceptancePending(ctx, tenantID, storeID, result.Order.ID, 1, true)
	if current, readErr := s.publicOrderForTable(ctx, tenantID, storeID, tableID, result.Order.ID); readErr == nil {
		return current, nil
	}
	created := publicOrderFromCreate(result.Order, tableID)
	created.FulfillmentStatus = "pending_accept"
	created.AcceptanceStatus = model.OrderAcceptancePending
	created.PendingBatchNo = 1
	created.LatestBatchNo = 1
	created.PayStatus = "unpaid"
	for i := range created.Items {
		created.Items[i].BatchNo = 1
	}
	return created, nil
}

// appendPublicOrder 把同桌加菜追加到已有扫码订单的新批次，并把该批次标为待接单。
func (s *Service) appendPublicOrder(ctx context.Context, repo PublicOrderRepository, tenantID, storeID, tableID, orderID, requestID string, in PublicOrderInput) (*model.PublicOrder, error) {
	orderContext, err := s.repository.LoadOrderModificationContext(ctx, tenantID, storeID, orderID)
	if err != nil {
		return nil, preserveCode(err, "加载订单修改上下文")
	}
	if orderContext == nil {
		return nil, fail(consts.CodeNotFound, "未找到订单")
	}
	publication, err := s.repository.LoadPublication(ctx, tenantID, storeID, orderContext.MenuPublicationID)
	if err != nil {
		return nil, preserveCode(err, "加载订单菜单发布记录")
	}
	if publication == nil {
		return nil, fail(consts.CodeNotFound, "未找到菜单发布记录")
	}
	var snapshot model.MenuSnapshot
	if err = json.Unmarshal(publication.Snapshot, &snapshot); err != nil {
		return nil, gerror.WrapCode(consts.CodeInternal, err, "解码菜单发布记录")
	}
	items, err := translatePublicItems(snapshot, in.Items)
	if err != nil {
		return nil, err
	}
	result, err := s.appendItems(ctx, Actor{TenantID: tenantID, StoreID: storeID}, storeID, orderID, requestID, items)
	if err != nil {
		return nil, err
	}
	_ = repo.MarkScanAcceptancePending(ctx, tenantID, storeID, orderID, result.BatchNo, false)
	return s.publicOrderForTable(ctx, tenantID, storeID, tableID, orderID)
}

// publicOrderForTable 读取顾客订单，并核对它仍属于本次桌码对应的桌台。
func (s *Service) publicOrderForTable(ctx context.Context, tenantID, storeID, tableID, orderID string) (*model.PublicOrder, error) {
	order, err := s.GetPublicOrder(ctx, tenantID, storeID, orderID)
	if err != nil {
		return nil, err
	}
	if order.TableID != "" && order.TableID != tableID {
		return nil, fail(consts.CodeConflict, "幂等键已被其他请求使用")
	}
	if order.TableID == "" {
		order.TableID = tableID
	}
	return order, nil
}

// GetPublicOrder 顾客查询订单详情（桌台归属校验在控制器按桌码完成）。
func (s *Service) GetPublicOrder(ctx context.Context, tenantID, storeID, orderID string) (*model.PublicOrder, error) {
	tenantID, storeID, orderID = strings.TrimSpace(tenantID), strings.TrimSpace(storeID), strings.TrimSpace(orderID)
	detail, err := s.repository.GetOrder(ctx, tenantID, storeID, orderID)
	if err != nil {
		return nil, preserveCode(err, "查询订单")
	}
	if detail == nil {
		return nil, fail(consts.CodeNotFound, "未找到订单")
	}
	return publicOrderFromDetail(detail, storeID), nil
}

// translatePublicItems 把顾客平铺的加料项 ID 按发布快照还原为「分组+加料项+数量1」
// 的标准选择；SKU 不在快照内或加料项不属于该商品时按参数错误拒绝（实际定价仍由
// price 按快照完成，这里只做结构还原）。
func translatePublicItems(snapshot model.MenuSnapshot, items []PublicOrderItemInput) ([]CreateOrderItemInput, error) {
	products := make(map[string]model.DraftMenuProduct)
	for _, category := range snapshot.Categories {
		for _, product := range category.Products {
			for _, sku := range product.SKUs {
				products[sku.ID] = product
			}
		}
	}
	out := make([]CreateOrderItemInput, 0, len(items))
	for _, item := range items {
		product, ok := products[item.SKUID]
		if !ok {
			return nil, fail(consts.CodeInvalidRequest, "发布菜单中不存在该 SKU")
		}
		translated := CreateOrderItemInput{SKUID: item.SKUID, Quantity: item.Quantity, Modifiers: []ModifierSelectionInput{}, Combo: []ComboSelectionInput{}}
		if len(item.ModifierItemIDs) > 0 {
			groupOf := make(map[string]string)
			for _, group := range product.ModifierGroups {
				for _, modifier := range group.Modifiers {
					groupOf[modifier.ID] = group.ID
				}
			}
			for _, modifierID := range item.ModifierItemIDs {
				groupID, ok := groupOf[modifierID]
				if !ok {
					return nil, fail(consts.CodeInvalidRequest, "加料项不属于该商品")
				}
				translated.Modifiers = append(translated.Modifiers, ModifierSelectionInput{GroupID: groupID, ModifierID: modifierID, Quantity: 1})
			}
		}
		out = append(out, translated)
	}
	return out, nil
}

// publicOrderFromCreate 把刚创建的订单映射为顾客契约：新单尚未支付，状态恒为待支付。
// productId 取订单行保存的商品编码（落单模型不保存商品 ID，编码是其稳定标识）。
func publicOrderFromCreate(order model.Order, tableID string) *model.PublicOrder {
	items := make([]model.PublicOrderItem, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, model.PublicOrderItem{
			ProductID: item.ProductCode, SKUID: item.SKUID,
			Name: item.ProductName, SKUName: item.SKUName,
			UnitPrice: item.UnitPriceAmount, Qty: item.Quantity,
			Amount: item.TotalAmount, BatchNo: 1, SpecText: orderItemSpecText(item),
		})
	}
	return &model.PublicOrder{
		ID: order.ID, OrderNo: order.OrderNo, StoreID: order.StoreID, TableID: tableID,
		Status: "pending_payment", FulfillmentStatus: "pending_accept",
		AcceptanceStatus: model.OrderAcceptancePending, PendingBatchNo: 1, LatestBatchNo: 1,
		PayStatus: "unpaid", Items: items,
		TotalAmount: order.SubtotalAmount, PayableAmount: order.TotalAmount,
		GuestCount: order.GuestCount, Remark: order.Note, CreatedAt: order.CreatedAt,
	}
}

// publicOrderFromDetail 把订单详情映射为顾客契约。详情行（OrderLine）不带 SKU 与
// 单价：skuId 以订单行 ID 兜底（前端仅作列表 key），单价按行总额均摊，行总额与
// 应付总额始终是服务端权威值。
func publicOrderFromDetail(detail *model.OrderDetail, storeID string) *model.PublicOrder {
	items := make([]model.PublicOrderItem, 0, len(detail.Items))
	var latestBatch uint
	for _, line := range detail.Items {
		var unitPrice int64
		if line.Quantity > 0 {
			unitPrice = line.Amount / int64(line.Quantity)
		}
		if line.BatchNo > latestBatch {
			latestBatch = line.BatchNo
		}
		items = append(items, model.PublicOrderItem{
			SKUID: line.ID, Name: line.ProductName, SKUName: line.SKUName,
			UnitPrice: unitPrice, Qty: line.Quantity, Amount: line.Amount,
			BatchNo: line.BatchNo, SpecText: line.SelectionSummary,
		})
	}
	return &model.PublicOrder{
		ID: detail.ID, OrderNo: detail.OrderNo, StoreID: storeID, TableID: detail.TableID,
		Status: publicOrderStatus(detail), FulfillmentStatus: publicFulfillmentStatus(detail),
		AcceptanceStatus: detail.AcceptanceStatus, RejectReason: detail.RejectReason,
		PendingBatchNo: detail.PendingBatchNo, LatestBatchNo: latestBatch,
		PayStatus: publicPayStatus(detail), Items: items,
		TotalAmount: detail.SubtotalAmount, PayableAmount: detail.TotalAmount,
		GuestCount: detail.GuestCount, Remark: detail.Note, CreatedAt: detail.CreatedAt,
	}
}

// publicFulfillmentStatus 把接单进度和履约状态映射成顾客可见进度。
// 支付是否完成不在这里，避免待接单挡住已有的支付状态字段。
func publicFulfillmentStatus(detail *model.OrderDetail) string {
	switch detail.Status {
	case model.OrderStatusCanceled:
		if detail.AcceptanceStatus == model.OrderAcceptanceRejected {
			return "rejected"
		}
		return "cancelled"
	case model.OrderStatusCompleted:
		return "completed"
	case model.OrderStatusReady:
		return "served"
	case model.OrderStatusPreparing:
		return "preparing"
	}
	switch detail.AcceptanceStatus {
	case model.OrderAcceptancePending:
		return "pending_accept"
	case model.OrderAcceptanceAccepted:
		return "accepted"
	case model.OrderAcceptanceRejected:
		return "rejected"
	}
	if detail.TotalAmount > 0 && detail.Payment.PaidAmount >= detail.TotalAmount {
		return "paid"
	}
	return "pending_payment"
}

// publicPayStatus 按实付和应付给出顾客支付进度，与接单进度分开。
func publicPayStatus(detail *model.OrderDetail) string {
	if detail.Payment.PaidAmount <= 0 {
		return "unpaid"
	}
	if detail.TotalAmount > 0 && detail.Payment.PaidAmount < detail.TotalAmount {
		return "partial"
	}
	return "paid"
}

// publicOrderStatus 把内部订单状态与实付金额派生为顾客状态：内部 draft/confirmed
// 区分不出是否已付，按实付是否付清应付判定待支付/已支付。
func publicOrderStatus(detail *model.OrderDetail) string {
	switch detail.Status {
	case model.OrderStatusCanceled:
		return "cancelled"
	case model.OrderStatusCompleted:
		return "completed"
	case model.OrderStatusReady:
		return "served"
	case model.OrderStatusPreparing:
		return "preparing"
	}
	if detail.TotalAmount > 0 && detail.Payment.PaidAmount >= detail.TotalAmount {
		return "paid"
	}
	return "pending_payment"
}

// orderItemSpecText 把规格与加料快照拼成一行展示文本（如「大杯，加珍珠」）。
func orderItemSpecText(item model.OrderItem) string {
	parts := make([]string, 0, len(item.SpecSnapshot))
	for _, spec := range item.SpecSnapshot {
		if spec.ValueName != "" {
			parts = append(parts, spec.ValueName)
		}
	}
	for _, group := range item.ModifierSnapshot {
		for _, selection := range group.Selections {
			if selection.Name != "" {
				parts = append(parts, selection.Name)
			}
		}
	}
	return strings.Join(parts, "，")
}
