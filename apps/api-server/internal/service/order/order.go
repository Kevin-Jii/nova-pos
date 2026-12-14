// Package order 实现不涉及持久化细节的订单创建和计价。
package order

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"
	"api-server/internal/service/notify"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/oklog/ulid/v2"
)

const (
	PermissionRead     = "order.read"
	PermissionCreate   = "order.create"
	PermissionModify   = "order.modify"
	PermissionConfirm  = "order.confirm"
	PermissionCancel   = "order.cancel"
	PermissionComplete = "order.complete"
	PermissionReturn   = "order.return"
)

type Actor struct {
	TenantID        string
	UserID          string
	PlatformAdminID string
	StoreID         string
}

type CreateOrderInput struct {
	OrderType     string                 `json:"orderType"`
	SessionID     string                 `json:"sessionId,omitempty"`
	PublicationID string                 `json:"publicationId"`
	GuestCount    uint                   `json:"guestCount"`
	Note          string                 `json:"note"`
	Items         []CreateOrderItemInput `json:"items"`
}

type CreateOrderItemInput struct {
	SKUID     string                   `json:"skuId"`
	Quantity  uint                     `json:"quantity"`
	Note      string                   `json:"note"`
	Modifiers []ModifierSelectionInput `json:"modifiers"`
	Combo     []ComboSelectionInput    `json:"combo"`
}

type ModifierSelectionInput struct {
	GroupID    string `json:"groupId"`
	ModifierID string `json:"modifierId"`
	Quantity   uint   `json:"quantity"`
}

type ComboSelectionInput struct {
	GroupID  string `json:"groupId"`
	OptionID string `json:"optionId"`
	Quantity uint   `json:"quantity"`
}

type AuthorizationProvider interface {
	// GetAuthorization 查询指定用户在租户下的授权结果。
	GetAuthorization(context.Context, string, string) (identity.Authorization, error)
}

// Repository 实现必须按租户和门店限定这两个方法的作用域。CreateOrder 以原子方式处理请求幂等性；
// 若存在开放的用餐会话，则锁定并校验该会话；随后分配订单号并写入聚合和事件。使用不同哈希复用请求 ID
// 会产生冲突。
type Repository interface {
	// LoadPublication 按发布记录 ID 加载门店菜单快照，记录不存在时返回空。
	LoadPublication(context.Context, string, string, string) (*model.MenuPublication, error)
	// LoadStorePricingRules 读取门店服务费、打包费和抹零规则。规则不存在时返回未找到。
	LoadStorePricingRules(context.Context, string, string) (model.StorePricingRules, error)
	// GetOrder 查询订单详情，包含支付、退款和事件。订单不存在时返回空。
	GetOrder(context.Context, string, string, string) (*model.OrderDetail, error)
	// ListOrders 按租户和门店分页查询历史订单。过滤条件已由服务层校验。
	ListOrders(context.Context, string, string, ListOrdersQuery) (model.OrderPage, error)
	// LoadStoreCalendar 读取门店时区与营业日切换时间。门店不存在时返回空。
	LoadStoreCalendar(context.Context, string, string) (*StoreCalendar, error)
	// LoadDiningSession 按会话 ID 读取就餐会话。不存在时返回空，不视为错误。
	LoadDiningSession(context.Context, string, string, string) (*model.DiningSession, error)
	// ListHeldOrders 列出当前门店仍挂起的草稿订单，供收银台取单。
	ListHeldOrders(context.Context, string, string) ([]model.HeldOrder, error)
	// CreateOrder 以平台目标租户身份按幂等键在指定门店创建订单。
	CreateOrder(context.Context, model.OrderCreateCommand) (model.OrderCreateResult, error)
	// SetOrderHeld 以平台目标租户身份设置或取消挂单；held 为空时返回参数错误。
	SetOrderHeld(context.Context, model.OrderHeldCommand) (model.OrderHeldResult, error)
	// TransitionOrder 以平台目标租户身份将订单流转到目标状态。
	TransitionOrder(context.Context, model.OrderTransitionCommand) (model.OrderTransitionResult, error)
	// LoadOrderModificationContext 加载订单改单上下文，包含发布菜单、状态和挂单标记。
	LoadOrderModificationContext(context.Context, string, string, string) (*model.OrderModificationContext, error)
	// AddOrderItems 以平台目标租户身份按幂等键为订单加菜。
	AddOrderItems(context.Context, model.OrderAddItemsCommand) (model.OrderAddItemsResult, error)
	// ReturnOrderItem 以平台目标租户身份按幂等键退回订单中的指定菜品。
	ReturnOrderItem(context.Context, model.OrderReturnItemCommand) (model.OrderReturnItemResult, error)
}

type Port interface {
	// GetOrder 查询订单详情。
	GetOrder(context.Context, Actor, string, string) (model.OrderDetail, error)
	// CreateOrder 以平台目标租户身份按幂等键在指定门店创建订单。
	CreateOrder(context.Context, Actor, string, string, CreateOrderInput) (model.OrderCreateResult, error)
	// SetOrderHeld 以平台目标租户身份设置或取消挂单；held 为空时返回参数错误。
	SetOrderHeld(context.Context, Actor, string, string, bool) (model.OrderHeldResult, error)
	// TransitionOrder 以平台目标租户身份将订单流转到目标状态。
	TransitionOrder(context.Context, Actor, string, string, string) (model.OrderTransitionResult, error)
	// AddOrderItems 以平台目标租户身份按幂等键为订单加菜。
	AddOrderItems(context.Context, Actor, string, string, string, []CreateOrderItemInput) (model.OrderAddItemsResult, error)
	// ReturnOrderItem 以平台目标租户身份按幂等键退回订单中的指定菜品。
	ReturnOrderItem(context.Context, Actor, string, string, string, uint, string, string) (model.OrderReturnItemResult, error)
	// QuoteOrder 按已发布菜单试算成交价，不创建订单、不收款。
	QuoteOrder(context.Context, Actor, string, QuoteOrderInput) (model.OrderQuote, error)
}

type Service struct {
	repository           Repository
	authorization        AuthorizationProvider
	printNotifier        PrintNotifier
	returnRefundNotifier ReturnRefundNotifier
	events               *notify.Hub
	now                  func() time.Time
	newID                func() string
}

// PrintNotifier 是订单自动打印通知（确认后出后厨单）；由打印机服务实现，
// 未注入时订单流程不打印。通知内部异步吞错，调用方无需处理打印失败。
type PrintNotifier interface {
	NotifyOrderConfirmed(ctx context.Context, tenantID, storeID, orderID string)
	NotifyOrderItemsAdded(ctx context.Context, tenantID, storeID, orderID string, batchNo uint)
}

// SetPrintNotifier 注入自动打印通知（cmd 装配时由打印机服务实现）。
func (s *Service) SetPrintNotifier(notifier PrintNotifier) { s.printNotifier = notifier }

// SetEventHub 注入事件中心（cmd 装配），业务变更时推送给收银台刷新楼面。
func (s *Service) SetEventHub(hub *notify.Hub) { s.events = hub }

// publishEvent 发布门店事件，未注入事件中心时静默跳过。
func (s *Service) publishEvent(eventType, tenantID, storeID, orderID string) {
	if s.events != nil {
		s.events.Publish(notify.Event{Type: eventType, TenantID: tenantID, StoreID: storeID, OrderID: orderID})
	}
}

// ReturnRefundNotifier 在退菜成功后联动自动退款（已付订单退菜把超额退回原渠道），
// 由 finance 服务实现。结果只用于提示，退款失败不回滚退菜本身。
type ReturnRefundNotifier interface {
	AutoRefundForItemReturn(ctx context.Context, tenantID, storeID, orderID, actorID, platformActorID string, maxAmount int64, reason, requestID string) (model.AutoRefundResult, error)
}

// SetReturnRefundNotifier 注入退菜联动退款（cmd 装配时由 finance 服务实现）。
func (s *Service) SetReturnRefundNotifier(notifier ReturnRefundNotifier) {
	s.returnRefundNotifier = notifier
}

var _ Port = (*Service)(nil)

// NewService 构造订单服务，注入仓储与授权，并设置默认的当前时间和 ID 生成器。
func NewService(repository Repository, authorization AuthorizationProvider) (*Service, error) {
	if repository == nil || authorization == nil {
		return nil, gerror.New("订单存储库和授权提供方不能为空")
	}
	return &Service{repository: repository, authorization: authorization, now: time.Now, newID: func() string { return ulid.Make().String() }}, nil
}

// GetOrder 校验读权限后查询订单详情，订单不存在时返回未找到。
func (s *Service) GetOrder(ctx context.Context, actor Actor, storeID, orderID string) (model.OrderDetail, error) {
	if err := s.authorizePermission(ctx, actor, storeID, PermissionRead); err != nil {
		return model.OrderDetail{}, err
	}
	orderID = strings.TrimSpace(orderID)
	if orderID == "" || utf8.RuneCountInString(orderID) > 26 {
		return model.OrderDetail{}, fail(consts.CodeInvalidRequest, "订单编号无效")
	}
	detail, err := s.repository.GetOrder(ctx, actor.TenantID, storeID, orderID)
	if err != nil {
		return model.OrderDetail{}, preserveCode(err, "查询订单")
	}
	if detail == nil {
		return model.OrderDetail{}, fail(consts.CodeNotFound, "未找到订单")
	}
	if err = s.decorateOrderDetail(ctx, actor.TenantID, storeID, detail); err != nil {
		return model.OrderDetail{}, err
	}
	return *detail, nil
}

// ReturnOrderItem 校验退菜权限并校验数量与原因后，按原明细成交价退菜。
// 订单头由仓储按与加菜相同的门店公式重算。订单已付清时，退菜产生的已付超额
// 由退菜联动自动退款按原渠道退回（见 ReturnRefundNotifier）。
func (s *Service) ReturnOrderItem(ctx context.Context, actor Actor, storeID, orderID, itemID string, quantity uint, reason, requestID string) (model.OrderReturnItemResult, error) {
	if err := s.authorizePermission(ctx, actor, storeID, PermissionReturn); err != nil {
		return model.OrderReturnItemResult{}, err
	}
	orderID, itemID, reason, requestID = strings.TrimSpace(orderID), strings.TrimSpace(itemID), strings.TrimSpace(reason), strings.TrimSpace(requestID)
	if orderID == "" || itemID == "" || utf8.RuneCountInString(orderID) > 26 || utf8.RuneCountInString(itemID) > 26 || quantity == 0 || uint64(quantity) > math.MaxUint32 || reason == "" || utf8.RuneCountInString(reason) > 500 || requestID == "" || utf8.RuneCountInString(requestID) > 128 {
		return model.OrderReturnItemResult{}, fail(consts.CodeInvalidRequest, "orderId、itemId、数量、原因和 requestId 必须符合限制")
	}
	canonical := struct {
		TenantID        string `json:"tenantId"`
		StoreID         string `json:"storeId"`
		OrderID         string `json:"orderId"`
		ItemID          string `json:"itemId"`
		Quantity        uint   `json:"quantity"`
		Reason          string `json:"reason"`
		ActorID         string `json:"actorId,omitempty"`
		PlatformActorID string `json:"platformActorId,omitempty"`
	}{actor.TenantID, storeID, orderID, itemID, quantity, reason, actor.UserID, actor.PlatformAdminID}
	encoded, err := json.Marshal(canonical)
	if err != nil {
		return model.OrderReturnItemResult{}, gerror.WrapCode(consts.CodeInternal, err, "计算哈希规范化退菜请求")
	}
	digest := sha256.Sum256(encoded)
	result, err := s.repository.ReturnOrderItem(ctx, model.OrderReturnItemCommand{TenantID: actor.TenantID, StoreID: storeID, OrderID: orderID, OrderItemID: itemID, Quantity: quantity, Reason: reason, ActorID: actor.UserID, PlatformActorID: actor.PlatformAdminID, RequestID: requestID, RequestSHA256: hex.EncodeToString(digest[:]), ReturnedAt: s.now().UTC()})
	if err != nil {
		return model.OrderReturnItemResult{}, preserveCode(err, "执行退菜")
	}
	// 已付订单退菜联动自动退款：把已付超额按原渠道退回。只在本次真实执行（非幂等
	// 重放）且退菜金额大于零时触发；失败只记日志并在结果里标注，退菜本身不回滚。
	if s.returnRefundNotifier != nil && !result.Idempotent && result.ReturnAmount > 0 {
		auto, aerr := s.returnRefundNotifier.AutoRefundForItemReturn(ctx, actor.TenantID, storeID, orderID, actor.UserID, actor.PlatformAdminID, result.ReturnAmount, reason, requestID)
		if aerr != nil {
			g.Log().Warningf(ctx, "退菜联动自动退款失败 order=%s err=%v", orderID, aerr)
			result.AutoRefund = &model.AutoRefundResult{Status: "failed", Message: "自动退款失败，请到历史订单手动退款"}
		} else {
			result.AutoRefund = &auto
		}
	}
	return result, nil
}

// AddOrderItems 校验改单权限后按原发布菜单重新计价，并向订单追加菜品。
func (s *Service) AddOrderItems(ctx context.Context, actor Actor, storeID, orderID, requestID string, items []CreateOrderItemInput) (model.OrderAddItemsResult, error) {
	if err := s.authorizePermission(ctx, actor, storeID, PermissionModify); err != nil {
		return model.OrderAddItemsResult{}, err
	}
	return s.appendItems(ctx, actor, storeID, orderID, requestID, items)
}

// appendItems 按订单原发布菜单计价并追加一个批次。员工加菜和顾客同桌加菜共用这条链路。
func (s *Service) appendItems(ctx context.Context, actor Actor, storeID, orderID, requestID string, items []CreateOrderItemInput) (model.OrderAddItemsResult, error) {
	return s.appendItemsDeferred(ctx, actor, storeID, orderID, requestID, items, false)
}

// appendItemsDeferred 同 appendItems；deferPrint 为真时（顾客加菜提交并支付）
// 该批次不落单打印，支付成功结算时由打印机服务逐批补打，取消支付不出票。
func (s *Service) appendItemsDeferred(ctx context.Context, actor Actor, storeID, orderID, requestID string, items []CreateOrderItemInput, deferPrint bool) (model.OrderAddItemsResult, error) {
	orderID, requestID = strings.TrimSpace(orderID), strings.TrimSpace(requestID)
	input := CreateOrderInput{OrderType: model.OrderTypeTakeaway, PublicationID: "placeholder", GuestCount: 1, Items: items}
	normalizeInput(&input)
	if orderID == "" || utf8.RuneCountInString(orderID) > 26 {
		return model.OrderAddItemsResult{}, fail(consts.CodeInvalidRequest, "orderId 无效")
	}
	if err := validateInput(requestID, input); err != nil {
		return model.OrderAddItemsResult{}, err
	}
	orderContext, err := s.repository.LoadOrderModificationContext(ctx, actor.TenantID, storeID, orderID)
	if err != nil {
		return model.OrderAddItemsResult{}, preserveCode(err, "加载订单修改上下文")
	}
	if orderContext == nil {
		return model.OrderAddItemsResult{}, fail(consts.CodeNotFound, "未找到订单")
	}
	if orderContext.Held || (orderContext.Status != model.OrderStatusDraft && orderContext.Status != model.OrderStatusConfirmed) {
		return model.OrderAddItemsResult{}, fail(consts.CodeConflict, "订单当前不允许加菜")
	}
	publication, err := s.repository.LoadPublication(ctx, actor.TenantID, storeID, orderContext.MenuPublicationID)
	if err != nil {
		return model.OrderAddItemsResult{}, preserveCode(err, "加载订单菜单发布记录")
	}
	if publication == nil {
		return model.OrderAddItemsResult{}, fail(consts.CodeNotFound, "未找到菜单发布记录")
	}
	var snapshot model.MenuSnapshot
	if err = json.Unmarshal(publication.Snapshot, &snapshot); err != nil {
		return model.OrderAddItemsResult{}, gerror.WrapCode(consts.CodeInternal, err, "解码菜单发布记录")
	}
	if snapshot.SchemaVersion != 2 || snapshot.StoreID != storeID || publication.ID != orderContext.MenuPublicationID || publication.StoreID != storeID || publication.TenantID != actor.TenantID {
		return model.OrderAddItemsResult{}, fail(consts.CodeConflict, "订单菜单发布记录与请求的门店或数据结构不匹配")
	}
	input.PublicationID = publication.ID
	priced, err := s.price(actor, storeID, publication.ID, input, snapshot)
	if err != nil {
		return model.OrderAddItemsResult{}, err
	}
	var added int64
	for _, item := range priced.Items {
		var ok bool
		added, ok = safeAdd(added, item.TotalAmount)
		if !ok {
			return model.OrderAddItemsResult{}, amountOverflow()
		}
	}
	subtotal, ok := safeAdd(orderContext.SubtotalAmount, added)
	if !ok {
		return model.OrderAddItemsResult{}, amountOverflow()
	}
	rules, err := s.repository.LoadStorePricingRules(ctx, actor.TenantID, storeID)
	if err != nil {
		return model.OrderAddItemsResult{}, preserveCode(err, "加载门店计价规则")
	}
	charges, err := applyStoreCharges(subtotal, orderContext.DiscountAmount, orderContext.TaxAmount, orderContext.FulfillmentType, rules)
	if err != nil {
		return model.OrderAddItemsResult{}, err
	}
	hashInput := struct {
		TenantID        string                 `json:"tenantId"`
		StoreID         string                 `json:"storeId"`
		OrderID         string                 `json:"orderId"`
		ActorID         string                 `json:"actorId,omitempty"`
		PlatformActorID string                 `json:"platformActorId,omitempty"`
		Items           []CreateOrderItemInput `json:"items"`
	}{actor.TenantID, storeID, orderID, actor.UserID, actor.PlatformAdminID, input.Items}
	encoded, err := json.Marshal(hashInput)
	if err != nil {
		return model.OrderAddItemsResult{}, gerror.WrapCode(consts.CodeInternal, err, "计算哈希规范化加菜请求")
	}
	digest := sha256.Sum256(encoded)
	result, err := s.repository.AddOrderItems(ctx, model.OrderAddItemsCommand{
		TenantID: actor.TenantID, StoreID: storeID, OrderID: orderID, ActorID: actor.UserID, PlatformActorID: actor.PlatformAdminID,
		RequestID: requestID, RequestSHA256: hex.EncodeToString(digest[:]), Items: priced.Items,
		SubtotalAmount: charges.SubtotalAmount, DiscountAmount: charges.DiscountAmount,
		ServiceChargeAmount: charges.ServiceChargeAmount, PackagingFeeAmount: charges.PackagingFeeAmount,
		TaxAmount: charges.TaxAmount, RoundingAmount: charges.RoundingAmount, TotalAmount: charges.TotalAmount,
	})
	if err != nil {
		return model.OrderAddItemsResult{}, preserveCode(err, "添加订单项")
	}
	// 加菜批次落单即打印该批次后厨单（收银台加菜与扫码加菜共用）；草稿单未确认不出票，幂等重放不重复出票。
	if s.printNotifier != nil && !result.Idempotent && !deferPrint && orderContext.Status == model.OrderStatusConfirmed {
		s.printNotifier.NotifyOrderItemsAdded(ctx, actor.TenantID, storeID, orderID, result.BatchNo)
	}
	if !result.Idempotent {
		s.publishEvent(notify.EventFloorChanged, actor.TenantID, storeID, orderID)
	}
	return result, nil
}

// TransitionOrder 按目标状态选择对应权限，校验后执行订单状态迁移。
func (s *Service) TransitionOrder(ctx context.Context, actor Actor, storeID, orderID, toStatus string) (model.OrderTransitionResult, error) {
	orderID, toStatus = strings.TrimSpace(orderID), strings.TrimSpace(toStatus)
	if orderID == "" || utf8.RuneCountInString(orderID) > 26 {
		return model.OrderTransitionResult{}, fail(consts.CodeInvalidRequest, "orderId 无效")
	}
	permission := ""
	switch toStatus {
	case model.OrderStatusConfirmed, model.OrderStatusPreparing, model.OrderStatusReady:
		permission = PermissionConfirm
	case model.OrderStatusCompleted:
		permission = PermissionComplete
	case model.OrderStatusCanceled:
		permission = PermissionCancel
	default:
		return model.OrderTransitionResult{}, fail(consts.CodeInvalidRequest, "目标订单状态无效")
	}
	if err := s.authorizePermission(ctx, actor, storeID, permission); err != nil {
		return model.OrderTransitionResult{}, err
	}
	current, err := s.repository.GetOrder(ctx, actor.TenantID, storeID, orderID)
	if err != nil {
		return model.OrderTransitionResult{}, preserveCode(err, "读取订单")
	}
	if current == nil {
		return model.OrderTransitionResult{}, fail(consts.CodeNotFound, "未找到订单")
	}
	result, err := s.repository.TransitionOrder(ctx, model.OrderTransitionCommand{TenantID: actor.TenantID, StoreID: storeID, OrderID: orderID, ToStatus: toStatus, ActorID: actor.UserID, PlatformActorID: actor.PlatformAdminID, RequestID: ulid.Make().String(), ChangedAt: s.now().UTC()})
	if err != nil {
		return model.OrderTransitionResult{}, preserveCode(err, "流转订单状态")
	}
	if toStatus == model.OrderStatusConfirmed && s.printNotifier != nil {
		s.printNotifier.NotifyOrderConfirmed(ctx, actor.TenantID, storeID, orderID)
	}
	s.publishEvent(notify.EventFloorChanged, actor.TenantID, storeID, orderID)
	return result, nil
}

// SetOrderHeld 校验改单权限后设置或取消订单挂单。
func (s *Service) SetOrderHeld(ctx context.Context, actor Actor, storeID, orderID string, held bool) (model.OrderHeldResult, error) {
	if err := s.authorizePermission(ctx, actor, storeID, PermissionModify); err != nil {
		return model.OrderHeldResult{}, err
	}
	orderID = strings.TrimSpace(orderID)
	if orderID == "" || utf8.RuneCountInString(orderID) > 26 {
		return model.OrderHeldResult{}, fail(consts.CodeInvalidRequest, "orderId 无效")
	}
	result, err := s.repository.SetOrderHeld(ctx, model.OrderHeldCommand{TenantID: actor.TenantID, StoreID: storeID, OrderID: orderID, Held: held, ActorID: actor.UserID, PlatformActorID: actor.PlatformAdminID, RequestID: ulid.Make().String()})
	if err != nil {
		return model.OrderHeldResult{}, preserveCode(err, "设置订单挂起状态")
	}
	return result, nil
}

// CreateOrder 校验创建权限并规范化入参后，按发布菜单计价并创建订单。
func (s *Service) CreateOrder(ctx context.Context, actor Actor, storeID, requestID string, input CreateOrderInput) (model.OrderCreateResult, error) {
	if err := s.authorize(ctx, actor, storeID); err != nil {
		return model.OrderCreateResult{}, err
	}
	requestID = strings.TrimSpace(requestID)
	normalizeInput(&input)
	if err := validateInput(requestID, input); err != nil {
		return model.OrderCreateResult{}, err
	}
	if err := s.requireDiningBinding(ctx, actor, storeID, input); err != nil {
		return model.OrderCreateResult{}, err
	}
	publication, err := s.repository.LoadPublication(ctx, actor.TenantID, storeID, input.PublicationID)
	if err != nil {
		return model.OrderCreateResult{}, preserveCode(err, "加载菜单发布记录")
	}
	if publication == nil {
		return model.OrderCreateResult{}, fail(consts.CodeNotFound, "未找到菜单发布记录")
	}
	return s.createFromPublication(ctx, actor, storeID, requestID, input, publication)
}

// createFromPublication 是下单的共用落单链路：解码并校验发布快照 → 按快照定价 →
// 叠加门店计费规则 → 按幂等键哈希落库。收银台 CreateOrder 与顾客公开下单
// CreatePublicOrder 只在身份校验、发布与会话来源上不同，落单规则必须一致。
func (s *Service) createFromPublication(ctx context.Context, actor Actor, storeID, requestID string, input CreateOrderInput, publication *model.MenuPublication) (model.OrderCreateResult, error) {
	var snapshot model.MenuSnapshot
	if err := json.Unmarshal(publication.Snapshot, &snapshot); err != nil {
		return model.OrderCreateResult{}, gerror.WrapCode(consts.CodeInternal, err, "解码菜单发布记录")
	}
	if snapshot.SchemaVersion != 2 || snapshot.StoreID != storeID || publication.ID != input.PublicationID || publication.StoreID != storeID || publication.TenantID != actor.TenantID {
		return model.OrderCreateResult{}, fail(consts.CodeConflict, "菜单发布记录与请求的门店或数据结构不匹配")
	}
	order, err := s.price(actor, storeID, publication.ID, input, snapshot)
	if err != nil {
		return model.OrderCreateResult{}, err
	}
	rules, err := s.repository.LoadStorePricingRules(ctx, actor.TenantID, storeID)
	if err != nil {
		return model.OrderCreateResult{}, preserveCode(err, "加载门店计价规则")
	}
	charges, err := applyStoreCharges(order.SubtotalAmount, order.DiscountAmount, order.TaxAmount, order.FulfillmentType, rules)
	if err != nil {
		return model.OrderCreateResult{}, err
	}
	assignCharges(&order, charges)
	hash, err := requestHash(actor, storeID, input)
	if err != nil {
		return model.OrderCreateResult{}, gerror.WrapCode(consts.CodeInternal, err, "计算哈希规范化订单请求")
	}
	result, err := s.repository.CreateOrder(ctx, model.OrderCreateCommand{RequestID: requestID, RequestSHA256: hash, PlatformActorID: actor.PlatformAdminID, Order: order})
	if err != nil {
		return model.OrderCreateResult{}, preserveCode(err, "创建订单")
	}
	return result, nil
}

// ListHeldOrders 校验读权限后返回当前门店的草稿挂单，供收银台取单。
func (s *Service) ListHeldOrders(ctx context.Context, actor Actor, storeID string) (model.HeldOrderList, error) {
	if err := s.authorizePermission(ctx, actor, storeID, PermissionRead); err != nil {
		return model.HeldOrderList{}, err
	}
	items, err := s.repository.ListHeldOrders(ctx, actor.TenantID, storeID)
	if err != nil {
		return model.HeldOrderList{}, preserveCode(err, "查询挂单")
	}
	if items == nil {
		items = []model.HeldOrder{}
	}
	return model.HeldOrderList{Items: items}, nil
}

// requireDiningBinding 要求堂食绑定已开台的堂食桌，外带只有在传入会话时才校验对应的外带开台。
func (s *Service) requireDiningBinding(ctx context.Context, actor Actor, storeID string, in CreateOrderInput) error {
	if in.OrderType == model.OrderTypeQuickSale || (in.OrderType == model.OrderTypeTakeaway && in.SessionID == "") {
		return nil
	}
	if in.OrderType != model.OrderTypeDineIn && in.OrderType != model.OrderTypeTakeaway {
		return nil
	}
	session, err := s.repository.LoadDiningSession(ctx, actor.TenantID, storeID, in.SessionID)
	if err != nil {
		return preserveCode(err, "读取就餐会话")
	}
	if in.OrderType == model.OrderTypeDineIn {
		if session == nil || session.Status != model.DiningSessionOpen || session.TableID == "" || session.ServiceMode != model.DiningServiceDineIn {
			return fail(consts.CodeConflict, "堂食必须绑定已开台桌台")
		}
		return nil
	}
	if session == nil || session.Status != model.DiningSessionOpen || session.TableID == "" || session.ServiceMode != model.DiningServiceTakeaway {
		return fail(consts.CodeConflict, "外带桌台订单必须绑定已开台的外带桌")
	}
	return nil
}

// normalizeInput 去除订单入参空白，并把空的商品、规格、加料和套餐切片初始化为空列表。
func normalizeInput(in *CreateOrderInput) {
	in.OrderType = strings.TrimSpace(in.OrderType)
	in.SessionID = strings.TrimSpace(in.SessionID)
	in.PublicationID = strings.TrimSpace(in.PublicationID)
	if in.Items == nil {
		in.Items = make([]CreateOrderItemInput, 0)
	}
	for i := range in.Items {
		item := &in.Items[i]
		item.SKUID = strings.TrimSpace(item.SKUID)
		if item.Modifiers == nil {
			item.Modifiers = make([]ModifierSelectionInput, 0)
		}
		if item.Combo == nil {
			item.Combo = make([]ComboSelectionInput, 0)
		}
		for j := range item.Modifiers {
			item.Modifiers[j].GroupID = strings.TrimSpace(item.Modifiers[j].GroupID)
			item.Modifiers[j].ModifierID = strings.TrimSpace(item.Modifiers[j].ModifierID)
		}
		for j := range item.Combo {
			item.Combo[j].GroupID = strings.TrimSpace(item.Combo[j].GroupID)
			item.Combo[j].OptionID = strings.TrimSpace(item.Combo[j].OptionID)
		}
		sort.Slice(item.Modifiers, func(a, b int) bool {
			x, y := item.Modifiers[a], item.Modifiers[b]
			if x.GroupID == y.GroupID {
				return x.ModifierID < y.ModifierID
			}
			return x.GroupID < y.GroupID
		})
		sort.Slice(item.Combo, func(a, b int) bool {
			x, y := item.Combo[a], item.Combo[b]
			if x.GroupID == y.GroupID {
				return x.OptionID < y.OptionID
			}
			return x.GroupID < y.GroupID
		})
	}
}

// validateInput 校验请求 ID、发布记录、订单类型和商品行是否符合长度与必填约束。
func validateInput(requestID string, in CreateOrderInput) error {
	requestID = strings.TrimSpace(requestID)
	if requestID == "" || utf8.RuneCountInString(requestID) > 128 || in.PublicationID == "" || utf8.RuneCountInString(in.PublicationID) > 26 || len(in.Items) == 0 || utf8.RuneCountInString(in.Note) > 1000 || in.GuestCount == 0 || in.GuestCount > 65535 {
		return fail(consts.CodeInvalidRequest, "requestId、publicationId、guestCount、订单项和备注必须符合限制")
	}
	switch in.OrderType {
	case model.OrderTypeDineIn:
		if in.SessionID == "" || utf8.RuneCountInString(in.SessionID) > 26 {
			return fail(consts.CodeInvalidRequest, "堂食必须绑定已开台桌台")
		}
	case model.OrderTypeTakeaway:
		if utf8.RuneCountInString(in.SessionID) > 26 {
			return fail(consts.CodeInvalidRequest, "打包订单的 sessionId 无效")
		}
	case model.OrderTypeQuickSale:
		if in.SessionID != "" {
			return fail(consts.CodeInvalidRequest, "快餐订单不能指定 sessionId")
		}
	default:
		return fail(consts.CodeInvalidRequest, "orderType 无效")
	}
	for _, item := range in.Items {
		if item.SKUID == "" || utf8.RuneCountInString(item.SKUID) > 26 || item.Quantity == 0 || uint64(item.Quantity) > math.MaxUint32 || utf8.RuneCountInString(item.Note) > 500 {
			return fail(consts.CodeInvalidRequest, "每个订单项都必须包含有效的 skuId、正数数量和有效备注")
		}
		if err := validateItemSelections(item); err != nil {
			return err
		}
	}
	return nil
}

// validateItemSelections 校验单行加料和套餐选择，不读取任何客户端金额。
func validateItemSelections(item CreateOrderItemInput) error {
	seenModifiers, seenCombo := map[string]struct{}{}, map[string]struct{}{}
	for _, selection := range item.Modifiers {
		key := selection.GroupID + "\x00" + selection.ModifierID
		if selection.GroupID == "" || selection.ModifierID == "" || selection.Quantity == 0 || uint64(selection.Quantity) > math.MaxUint32 || utf8.RuneCountInString(selection.GroupID) > 26 || utf8.RuneCountInString(selection.ModifierID) > 26 {
			return fail(consts.CodeInvalidRequest, "加料选择无效")
		}
		if _, exists := seenModifiers[key]; exists {
			return fail(consts.CodeInvalidRequest, "加料选项重复")
		}
		seenModifiers[key] = struct{}{}
	}
	for _, selection := range item.Combo {
		key := selection.GroupID + "\x00" + selection.OptionID
		if selection.GroupID == "" || selection.OptionID == "" || selection.Quantity == 0 || uint64(selection.Quantity) > math.MaxUint32 || utf8.RuneCountInString(selection.GroupID) > 26 || utf8.RuneCountInString(selection.OptionID) > 26 {
			return fail(consts.CodeInvalidRequest, "套餐选择无效")
		}
		if _, exists := seenCombo[key]; exists {
			return fail(consts.CodeInvalidRequest, "套餐选项重复")
		}
		seenCombo[key] = struct{}{}
	}
	return nil
}

// requestHash 把规范化后的创建订单请求编码为 SHA-256，用于幂等比对。
func requestHash(actor Actor, storeID string, in CreateOrderInput) (string, error) {
	canonical := struct {
		TenantID        string           `json:"tenantId"`
		StoreID         string           `json:"storeId"`
		ActorID         string           `json:"actorId,omitempty"`
		PlatformActorID string           `json:"platformActorId,omitempty"`
		Input           CreateOrderInput `json:"input"`
	}{actor.TenantID, storeID, actor.UserID, actor.PlatformAdminID, in}
	encoded, err := json.Marshal(canonical)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:]), nil
}

type pricedSKU struct {
	product model.DraftMenuProduct
	sku     model.DraftMenuSKU
}

// price 按发布菜单快照为订单行计价，并生成规格、加料和套餐快照。
func (s *Service) price(actor Actor, storeID, publicationID string, in CreateOrderInput, snapshot model.MenuSnapshot) (model.Order, error) {
	catalog := make(map[string]pricedSKU)
	for _, category := range snapshot.Categories {
		for _, product := range category.Products {
			for _, sku := range product.SKUs {
				if _, duplicate := catalog[sku.ID]; duplicate {
					return model.Order{}, fail(consts.CodeConflict, "发布菜单包含重复 SKU")
				}
				catalog[sku.ID] = pricedSKU{product: product, sku: sku}
			}
		}
	}
	items := make([]model.OrderItem, 0, len(in.Items))
	var subtotal int64
	for index, requested := range in.Items {
		priced, ok := catalog[requested.SKUID]
		if !ok {
			return model.Order{}, fail(consts.CodeInvalidRequest, "发布菜单中不存在该 SKU")
		}
		product, sku := priced.product, priced.sku
		if !sku.Available {
			return model.Order{}, fail(consts.CodeInvalidRequest, "SKU 不可用")
		}
		if sku.FinalPriceAmount < 0 {
			return model.Order{}, fail(consts.CodeConflict, "发布菜单包含负数 SKU 价格")
		}
		specs, err := buildSpecs(product, sku)
		if err != nil {
			return model.Order{}, err
		}
		modifiers, modifierPerUnit, err := buildModifiers(product, requested.Modifiers)
		if err != nil {
			return model.Order{}, err
		}
		combos, comboPerUnit, err := buildCombo(product, requested.Combo)
		if err != nil {
			return model.Order{}, err
		}
		base, ok := safeMul(sku.FinalPriceAmount, int64(requested.Quantity))
		if !ok {
			return model.Order{}, amountOverflow()
		}
		modifierAmount, ok := safeMul(modifierPerUnit, int64(requested.Quantity))
		if !ok {
			return model.Order{}, amountOverflow()
		}
		comboAmount, ok := safeMul(comboPerUnit, int64(requested.Quantity))
		if !ok {
			return model.Order{}, amountOverflow()
		}
		lineTotal, ok := safeAdd(base, modifierAmount)
		if !ok {
			return model.Order{}, amountOverflow()
		}
		lineTotal, ok = safeAdd(lineTotal, comboAmount)
		if !ok || lineTotal < 0 {
			return model.Order{}, fail(consts.CodeInvalidRequest, "订单项总额不能为负数")
		}
		subtotal, ok = safeAdd(subtotal, lineTotal)
		if !ok {
			return model.Order{}, amountOverflow()
		}
		items = append(items, model.OrderItem{ID: s.newID(), LineNo: uint(index + 1), SKUID: sku.ID, ProductCode: product.Code, ProductName: product.Name, SKUCode: sku.Code, SKUName: sku.Name, SpecSnapshot: specs, ModifierSnapshot: modifiers, ComboSnapshot: combos, Quantity: requested.Quantity, UnitPriceAmount: sku.FinalPriceAmount, ModifierAmount: modifierAmount, ComboDeltaAmount: comboAmount, DiscountAmount: 0, TotalAmount: lineTotal, Status: model.OrderItemStatusActive, Note: requested.Note, CreatedBy: actor.UserID, PlatformCreatedBy: actor.PlatformAdminID})
	}
	fulfillment := model.OrderTypeTakeaway
	if in.OrderType == model.OrderTypeDineIn {
		fulfillment = model.OrderTypeDineIn
	}
	return model.Order{ID: s.newID(), TenantID: actor.TenantID, StoreID: storeID, OrderType: in.OrderType, FulfillmentType: fulfillment, DiningSessionID: in.SessionID, MenuPublicationID: publicationID, Status: model.OrderStatusDraft, GuestCount: in.GuestCount, SubtotalAmount: subtotal, TotalAmount: subtotal, Note: in.Note, CreatedBy: actor.UserID, PlatformCreatedBy: actor.PlatformAdminID, CreatedAt: s.now().UTC(), Items: items}, nil
}

// buildSpecs 按 SKU 的规格值 ID 组装订单项规格快照，缺失或重复时返回错误。
func buildSpecs(product model.DraftMenuProduct, sku model.DraftMenuSKU) ([]model.OrderItemSpec, error) {
	values := make(map[string]model.OrderItemSpec)
	for _, group := range product.SpecGroups {
		for _, value := range group.Values {
			values[value.ID] = model.OrderItemSpec{GroupID: group.ID, GroupCode: group.Code, GroupName: group.Name, ValueID: value.ID, ValueCode: value.Code, ValueName: value.Name}
		}
	}
	result := make([]model.OrderItemSpec, 0, len(sku.SpecValueIDs))
	for _, id := range sku.SpecValueIDs {
		value, ok := values[id]
		if !ok {
			return nil, fail(consts.CodeConflict, "发布菜单中的 SKU 引用了未知规格值")
		}
		result = append(result, value)
	}
	return result, nil
}

// buildModifiers 校验加料分组规则后组装加料快照，并计算加料加价。
func buildModifiers(product model.DraftMenuProduct, requested []ModifierSelectionInput) ([]model.OrderItemModifierGroup, int64, error) {
	byGroup := make(map[string][]ModifierSelectionInput)
	groups := make(map[string]model.DraftMenuModifierGroup)
	for _, group := range product.ModifierGroups {
		groups[group.ID] = group
	}
	for _, selection := range requested {
		if _, ok := groups[selection.GroupID]; !ok {
			return nil, 0, fail(consts.CodeInvalidRequest, "加料组不适用于该商品")
		}
		byGroup[selection.GroupID] = append(byGroup[selection.GroupID], selection)
	}
	result := make([]model.OrderItemModifierGroup, 0, len(requested))
	var total int64
	for _, group := range product.ModifierGroups {
		selections := byGroup[group.ID]
		var count uint64
		mods := make(map[string]model.DraftMenuModifier, len(group.Modifiers))
		for _, modifier := range group.Modifiers {
			mods[modifier.ID] = modifier
		}
		snapshot := model.OrderItemModifierGroup{GroupID: group.ID, GroupCode: group.Code, GroupName: group.Name, Selections: make([]model.OrderItemModifier, 0, len(selections))}
		for _, selection := range selections {
			modifier, ok := mods[selection.ModifierID]
			if !ok {
				return nil, 0, fail(consts.CodeInvalidRequest, "加料项不属于该分组")
			}
			if !group.AllowRepeat && selection.Quantity != 1 {
				return nil, 0, fail(consts.CodeInvalidRequest, "加料组不允许重复选择")
			}
			count += uint64(selection.Quantity)
			if count > math.MaxUint32 {
				return nil, 0, amountOverflow()
			}
			amount, ok := safeMul(modifier.PriceAmount, int64(selection.Quantity))
			if !ok || amount < 0 {
				return nil, 0, amountOverflow()
			}
			total, ok = safeAdd(total, amount)
			if !ok {
				return nil, 0, amountOverflow()
			}
			snapshot.Selections = append(snapshot.Selections, model.OrderItemModifier{ModifierID: modifier.ID, Code: modifier.Code, Name: modifier.Name, Quantity: selection.Quantity, PriceAmount: modifier.PriceAmount})
		}
		if count < uint64(group.MinSelect) || count > uint64(group.MaxSelect) {
			return nil, 0, fail(consts.CodeInvalidRequest, "加料选择数量超出分组限制")
		}
		if len(snapshot.Selections) > 0 {
			result = append(result, snapshot)
		}
	}
	return result, total, nil
}

// buildCombo 校验套餐分组选择后组装套餐快照，并计算套餐加价。
func buildCombo(product model.DraftMenuProduct, requested []ComboSelectionInput) ([]model.OrderItemComboGroup, int64, error) {
	if product.ProductType != "combo" {
		if len(requested) != 0 {
			return nil, 0, fail(consts.CodeInvalidRequest, "非套餐商品不能包含套餐选择")
		}
		return []model.OrderItemComboGroup{}, 0, nil
	}
	if product.Combo == nil {
		return nil, 0, fail(consts.CodeConflict, "套餐商品没有套餐定义")
	}
	if len(product.Combo.Items) > 0 {
		return buildFixedCombo(product, requested)
	}
	byGroup := make(map[string][]ComboSelectionInput)
	groups := make(map[string]model.DraftMenuComboGroup)
	for _, group := range product.Combo.Groups {
		groups[group.ID] = group
	}
	for _, selection := range requested {
		if _, ok := groups[selection.GroupID]; !ok {
			return nil, 0, fail(consts.CodeInvalidRequest, "套餐组不适用于该商品")
		}
		byGroup[selection.GroupID] = append(byGroup[selection.GroupID], selection)
	}
	result := make([]model.OrderItemComboGroup, 0, len(product.Combo.Groups))
	var total int64
	for _, group := range product.Combo.Groups {
		options := make(map[string]model.DraftMenuComboOption, len(group.Options))
		for _, option := range group.Options {
			options[option.ID] = option
		}
		selections := byGroup[group.ID]
		var count uint64
		snapshot := model.OrderItemComboGroup{GroupID: group.ID, GroupName: group.Name, Selections: make([]model.OrderItemComboOption, 0, len(selections))}
		for _, selection := range selections {
			option, ok := options[selection.OptionID]
			if !ok || !option.Available {
				return nil, 0, fail(consts.CodeInvalidRequest, "套餐选项无效或不可用")
			}
			count += uint64(selection.Quantity)
			if count > math.MaxUint32 {
				return nil, 0, amountOverflow()
			}
			amount, ok := safeMul(option.PriceDeltaAmount, int64(selection.Quantity))
			if !ok {
				return nil, 0, amountOverflow()
			}
			total, ok = safeAdd(total, amount)
			if !ok {
				return nil, 0, amountOverflow()
			}
			snapshot.Selections = append(snapshot.Selections, model.OrderItemComboOption{OptionID: option.ID, SKUID: option.SKUID, ProductCode: option.ProductCode, ProductName: option.ProductName, SKUCode: option.Code, SKUName: option.Name, Quantity: selection.Quantity, PriceDeltaAmount: option.PriceDeltaAmount})
		}
		if count < uint64(group.MinSelect) || count > uint64(group.MaxSelect) {
			return nil, 0, fail(consts.CodeInvalidRequest, "套餐选择数量超出分组限制")
		}
		result = append(result, snapshot)
	}
	return result, total, nil
}

// buildFixedCombo 组装固定打包套餐的订单快照：价格已包含在承载 SKU 的套餐价中，差价为 0，
// 组成项原样写入快照供小票与历史展示。任一组成项不可售时整单拒绝。
func buildFixedCombo(product model.DraftMenuProduct, requested []ComboSelectionInput) ([]model.OrderItemComboGroup, int64, error) {
	if len(requested) != 0 {
		return nil, 0, fail(consts.CodeInvalidRequest, "固定打包套餐不需要选择套餐选项")
	}
	group := model.OrderItemComboGroup{GroupID: product.Combo.ID, GroupName: "套餐内容", Selections: make([]model.OrderItemComboOption, 0, len(product.Combo.Items))}
	for _, item := range product.Combo.Items {
		if !item.Available {
			return nil, 0, fail(consts.CodeInvalidRequest, "套餐包含不可售的组成商品")
		}
		group.Selections = append(group.Selections, model.OrderItemComboOption{
			OptionID: item.ID, SKUID: item.SKUID, ProductCode: item.ProductCode, ProductName: item.ProductName,
			SKUCode: item.Code, SKUName: item.Name, Quantity: item.Quantity, PriceDeltaAmount: 0,
		})
	}
	return []model.OrderItemComboGroup{group}, 0, nil
}

// authorize 校验创建订单所需的权限。
func (s *Service) authorize(ctx context.Context, actor Actor, storeID string) error {
	return s.authorizePermission(ctx, actor, storeID, PermissionCreate)
}

// authorizePermission 校验门店一致且当前身份具备指定权限；平台管理员直接通过。
func (s *Service) authorizePermission(ctx context.Context, actor Actor, storeID, requiredPermission string) error {
	if actor.TenantID == "" {
		return fail(consts.CodeUnauthenticated)
	}
	isTenantUser := actor.UserID != "" && actor.PlatformAdminID == ""
	isPlatformAdmin := actor.UserID == "" && len(actor.PlatformAdminID) == 26
	if !isTenantUser && !isPlatformAdmin {
		return fail(consts.CodeForbidden, "订单操作身份无效")
	}
	if actor.StoreID == "" || storeID == "" || actor.StoreID != storeID {
		return fail(consts.CodeForbidden, "当前选择的门店与请求门店不一致")
	}
	if isPlatformAdmin {
		return nil
	}
	authorization, err := s.authorization.GetAuthorization(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return preserveCode(err, "加载最新授权信息")
	}
	storeOK := false
	for _, store := range authorization.Stores {
		if store.StoreID == storeID {
			storeOK = true
			break
		}
	}
	permissions := make(map[string]struct{}, len(authorization.Permissions))
	for _, permission := range authorization.Permissions {
		permissions[permission] = struct{}{}
	}
	_, permissionOK := permissions[requiredPermission]
	if !storeOK || !permissionOK {
		return fail(consts.CodeForbidden)
	}
	return nil
}

// safeAdd 安全地将两个整数相加，溢出时返回失败。
func safeAdd(a, b int64) (int64, bool) {
	if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
		return 0, false
	}
	return a + b, true
}

// safeMul 安全地将两个整数相乘，溢出时返回失败。
func safeMul(a, b int64) (int64, bool) {
	if a == 0 || b == 0 {
		return 0, true
	}
	if a == math.MinInt64 && b == -1 || b == math.MinInt64 && a == -1 {
		return 0, false
	}
	v := a * b
	return v, v/b == a
}

// amountOverflow 返回金额超出支持范围的业务错误。
func amountOverflow() error {
	return fail(consts.CodeInvalidRequest, "金额超出支持范围")
}

// preserveCode 包装错误时保留已有业务错误码，其余视为内部错误。
func preserveCode(err error, message string) error {
	if err == nil {
		return nil
	}
	code := gerror.Code(err)
	switch code.Code() {
	case consts.CodeInvalidRequest.Code(), consts.CodeUnauthenticated.Code(), consts.CodeForbidden.Code(), consts.CodeNotFound.Code(), consts.CodeConflict.Code():
		return gerror.WrapCode(code, err, message)
	}
	return gerror.WrapCode(consts.CodeInternal, err, message)
}
