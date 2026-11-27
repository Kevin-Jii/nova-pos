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

	"github.com/gogf/gf/v2/errors/gerror"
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
	GetAuthorization(context.Context, string, string) (identity.Authorization, error)
}

// Repository 实现必须按租户和门店限定这两个方法的作用域。CreateOrder 以原子方式处理请求幂等性；
// 若存在开放的用餐会话，则锁定并校验该会话；随后分配订单号并写入聚合和事件。使用不同哈希复用请求 ID
// 会产生冲突。
type Repository interface {
	LoadPublication(context.Context, string, string, string) (*model.MenuPublication, error)
	GetOrder(context.Context, string, string, string) (*model.OrderDetail, error)
	CreateOrder(context.Context, model.OrderCreateCommand) (model.OrderCreateResult, error)
	SetOrderHeld(context.Context, model.OrderHeldCommand) (model.OrderHeldResult, error)
	TransitionOrder(context.Context, model.OrderTransitionCommand) (model.OrderTransitionResult, error)
	LoadOrderModificationContext(context.Context, string, string, string) (*model.OrderModificationContext, error)
	AddOrderItems(context.Context, model.OrderAddItemsCommand) (model.OrderAddItemsResult, error)
	ReturnOrderItem(context.Context, model.OrderReturnItemCommand) (model.OrderReturnItemResult, error)
}

type Port interface {
	GetOrder(context.Context, Actor, string, string) (model.OrderDetail, error)
	CreateOrder(context.Context, Actor, string, string, CreateOrderInput) (model.OrderCreateResult, error)
	SetOrderHeld(context.Context, Actor, string, string, bool) (model.OrderHeldResult, error)
	TransitionOrder(context.Context, Actor, string, string, string) (model.OrderTransitionResult, error)
	AddOrderItems(context.Context, Actor, string, string, string, []CreateOrderItemInput) (model.OrderAddItemsResult, error)
	ReturnOrderItem(context.Context, Actor, string, string, string, uint, string, string) (model.OrderReturnItemResult, error)
}

type Service struct {
	repository    Repository
	authorization AuthorizationProvider
	now           func() time.Time
	newID         func() string
}

var _ Port = (*Service)(nil)

func NewService(repository Repository, authorization AuthorizationProvider) (*Service, error) {
	if repository == nil || authorization == nil {
		return nil, gerror.New("订单存储库和授权提供方不能为空")
	}
	return &Service{repository: repository, authorization: authorization, now: time.Now, newID: func() string { return ulid.Make().String() }}, nil
}

func (s *Service) GetOrder(ctx context.Context, actor Actor, storeID, orderID string) (model.OrderDetail, error) {
	if err := s.authorizePermission(ctx, actor, storeID, PermissionRead); err != nil {
		return model.OrderDetail{}, err
	}
	orderID = strings.TrimSpace(orderID)
	if orderID == "" || utf8.RuneCountInString(orderID) > 26 {
		return model.OrderDetail{}, gerror.NewCode(consts.CodeInvalidRequest, "订单编号无效")
	}
	detail, err := s.repository.GetOrder(ctx, actor.TenantID, storeID, orderID)
	if err != nil {
		return model.OrderDetail{}, preserveCode(err, "查询订单")
	}
	if detail == nil {
		return model.OrderDetail{}, gerror.NewCode(consts.CodeNotFound, "未找到订单")
	}
	if detail.Items == nil {
		detail.Items = []model.OrderLine{}
	}
	return *detail, nil
}

func (s *Service) ReturnOrderItem(ctx context.Context, actor Actor, storeID, orderID, itemID string, quantity uint, reason, requestID string) (model.OrderReturnItemResult, error) {
	if err := s.authorizePermission(ctx, actor, storeID, PermissionReturn); err != nil {
		return model.OrderReturnItemResult{}, err
	}
	orderID, itemID, reason, requestID = strings.TrimSpace(orderID), strings.TrimSpace(itemID), strings.TrimSpace(reason), strings.TrimSpace(requestID)
	if orderID == "" || itemID == "" || utf8.RuneCountInString(orderID) > 26 || utf8.RuneCountInString(itemID) > 26 || quantity == 0 || uint64(quantity) > math.MaxUint32 || reason == "" || utf8.RuneCountInString(reason) > 500 || requestID == "" || utf8.RuneCountInString(requestID) > 128 {
		return model.OrderReturnItemResult{}, gerror.NewCode(consts.CodeInvalidRequest, "orderId、itemId、数量、原因和 requestId 必须符合限制")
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
	return result, nil
}

func (s *Service) AddOrderItems(ctx context.Context, actor Actor, storeID, orderID, requestID string, items []CreateOrderItemInput) (model.OrderAddItemsResult, error) {
	if err := s.authorizePermission(ctx, actor, storeID, PermissionModify); err != nil {
		return model.OrderAddItemsResult{}, err
	}
	orderID, requestID = strings.TrimSpace(orderID), strings.TrimSpace(requestID)
	input := CreateOrderInput{OrderType: model.OrderTypeTakeaway, PublicationID: "placeholder", GuestCount: 1, Items: items}
	normalizeInput(&input)
	if orderID == "" || utf8.RuneCountInString(orderID) > 26 {
		return model.OrderAddItemsResult{}, gerror.NewCode(consts.CodeInvalidRequest, "orderId 无效")
	}
	if err := validateInput(requestID, input); err != nil {
		return model.OrderAddItemsResult{}, err
	}
	orderContext, err := s.repository.LoadOrderModificationContext(ctx, actor.TenantID, storeID, orderID)
	if err != nil {
		return model.OrderAddItemsResult{}, preserveCode(err, "加载订单修改上下文")
	}
	if orderContext == nil {
		return model.OrderAddItemsResult{}, gerror.NewCode(consts.CodeNotFound, "未找到订单")
	}
	if orderContext.Held || (orderContext.Status != model.OrderStatusDraft && orderContext.Status != model.OrderStatusConfirmed) {
		return model.OrderAddItemsResult{}, gerror.NewCode(consts.CodeConflict, "订单当前不允许加菜")
	}
	publication, err := s.repository.LoadPublication(ctx, actor.TenantID, storeID, orderContext.MenuPublicationID)
	if err != nil {
		return model.OrderAddItemsResult{}, preserveCode(err, "加载订单菜单发布记录")
	}
	if publication == nil {
		return model.OrderAddItemsResult{}, gerror.NewCode(consts.CodeNotFound, "未找到菜单发布记录")
	}
	var snapshot model.MenuSnapshot
	if err = json.Unmarshal(publication.Snapshot, &snapshot); err != nil {
		return model.OrderAddItemsResult{}, gerror.WrapCode(consts.CodeInternal, err, "解码菜单发布记录")
	}
	if snapshot.SchemaVersion != 2 || snapshot.StoreID != storeID || publication.ID != orderContext.MenuPublicationID || publication.StoreID != storeID || publication.TenantID != actor.TenantID {
		return model.OrderAddItemsResult{}, gerror.NewCode(consts.CodeConflict, "订单菜单发布记录与请求的门店或数据结构不匹配")
	}
	input.PublicationID = publication.ID
	priced, err := s.price(actor, storeID, publication.ID, input, snapshot)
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
	result, err := s.repository.AddOrderItems(ctx, model.OrderAddItemsCommand{TenantID: actor.TenantID, StoreID: storeID, OrderID: orderID, ActorID: actor.UserID, PlatformActorID: actor.PlatformAdminID, RequestID: requestID, RequestSHA256: hex.EncodeToString(digest[:]), Items: priced.Items})
	if err != nil {
		return model.OrderAddItemsResult{}, preserveCode(err, "添加订单项")
	}
	return result, nil
}

func (s *Service) TransitionOrder(ctx context.Context, actor Actor, storeID, orderID, toStatus string) (model.OrderTransitionResult, error) {
	orderID, toStatus = strings.TrimSpace(orderID), strings.TrimSpace(toStatus)
	if orderID == "" || utf8.RuneCountInString(orderID) > 26 {
		return model.OrderTransitionResult{}, gerror.NewCode(consts.CodeInvalidRequest, "orderId 无效")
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
		return model.OrderTransitionResult{}, gerror.NewCode(consts.CodeInvalidRequest, "目标订单状态无效")
	}
	if err := s.authorizePermission(ctx, actor, storeID, permission); err != nil {
		return model.OrderTransitionResult{}, err
	}
	result, err := s.repository.TransitionOrder(ctx, model.OrderTransitionCommand{TenantID: actor.TenantID, StoreID: storeID, OrderID: orderID, ToStatus: toStatus, ActorID: actor.UserID, PlatformActorID: actor.PlatformAdminID, RequestID: ulid.Make().String(), ChangedAt: s.now().UTC()})
	if err != nil {
		return model.OrderTransitionResult{}, preserveCode(err, "流转订单状态")
	}
	return result, nil
}

func (s *Service) SetOrderHeld(ctx context.Context, actor Actor, storeID, orderID string, held bool) (model.OrderHeldResult, error) {
	if err := s.authorizePermission(ctx, actor, storeID, PermissionModify); err != nil {
		return model.OrderHeldResult{}, err
	}
	orderID = strings.TrimSpace(orderID)
	if orderID == "" || utf8.RuneCountInString(orderID) > 26 {
		return model.OrderHeldResult{}, gerror.NewCode(consts.CodeInvalidRequest, "orderId 无效")
	}
	result, err := s.repository.SetOrderHeld(ctx, model.OrderHeldCommand{TenantID: actor.TenantID, StoreID: storeID, OrderID: orderID, Held: held, ActorID: actor.UserID, PlatformActorID: actor.PlatformAdminID, RequestID: ulid.Make().String()})
	if err != nil {
		return model.OrderHeldResult{}, preserveCode(err, "设置订单挂起状态")
	}
	return result, nil
}

func (s *Service) CreateOrder(ctx context.Context, actor Actor, storeID, requestID string, input CreateOrderInput) (model.OrderCreateResult, error) {
	if err := s.authorize(ctx, actor, storeID); err != nil {
		return model.OrderCreateResult{}, err
	}
	requestID = strings.TrimSpace(requestID)
	normalizeInput(&input)
	if err := validateInput(requestID, input); err != nil {
		return model.OrderCreateResult{}, err
	}
	publication, err := s.repository.LoadPublication(ctx, actor.TenantID, storeID, input.PublicationID)
	if err != nil {
		return model.OrderCreateResult{}, preserveCode(err, "加载菜单发布记录")
	}
	if publication == nil {
		return model.OrderCreateResult{}, gerror.NewCode(consts.CodeNotFound, "未找到菜单发布记录")
	}
	var snapshot model.MenuSnapshot
	if err = json.Unmarshal(publication.Snapshot, &snapshot); err != nil {
		return model.OrderCreateResult{}, gerror.WrapCode(consts.CodeInternal, err, "解码菜单发布记录")
	}
	if snapshot.SchemaVersion != 2 || snapshot.StoreID != storeID || publication.ID != input.PublicationID || publication.StoreID != storeID || publication.TenantID != actor.TenantID {
		return model.OrderCreateResult{}, gerror.NewCode(consts.CodeConflict, "菜单发布记录与请求的门店或数据结构不匹配")
	}
	order, err := s.price(actor, storeID, publication.ID, input, snapshot)
	if err != nil {
		return model.OrderCreateResult{}, err
	}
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

func validateInput(requestID string, in CreateOrderInput) error {
	requestID = strings.TrimSpace(requestID)
	if requestID == "" || utf8.RuneCountInString(requestID) > 128 || in.PublicationID == "" || utf8.RuneCountInString(in.PublicationID) > 26 || len(in.Items) == 0 || utf8.RuneCountInString(in.Note) > 1000 || in.GuestCount == 0 || in.GuestCount > 65535 {
		return gerror.NewCode(consts.CodeInvalidRequest, "requestId、publicationId、guestCount、订单项和备注必须符合限制")
	}
	switch in.OrderType {
	case model.OrderTypeDineIn:
		if in.SessionID == "" || utf8.RuneCountInString(in.SessionID) > 26 {
			return gerror.NewCode(consts.CodeInvalidRequest, "堂食订单必须提供有效的 sessionId")
		}
	case model.OrderTypeTakeaway:
		if utf8.RuneCountInString(in.SessionID) > 26 {
			return gerror.NewCode(consts.CodeInvalidRequest, "打包订单的 sessionId 无效")
		}
	case model.OrderTypeQuickSale:
		if in.SessionID != "" {
			return gerror.NewCode(consts.CodeInvalidRequest, "快餐订单不能指定 sessionId")
		}
	default:
		return gerror.NewCode(consts.CodeInvalidRequest, "orderType 无效")
	}
	for _, item := range in.Items {
		if item.SKUID == "" || utf8.RuneCountInString(item.SKUID) > 26 || item.Quantity == 0 || uint64(item.Quantity) > math.MaxUint32 || utf8.RuneCountInString(item.Note) > 500 {
			return gerror.NewCode(consts.CodeInvalidRequest, "每个订单项都必须包含有效的 skuId、正数数量和有效备注")
		}
		seenModifiers, seenCombo := map[string]struct{}{}, map[string]struct{}{}
		for _, selection := range item.Modifiers {
			key := selection.GroupID + "\x00" + selection.ModifierID
			if selection.GroupID == "" || selection.ModifierID == "" || selection.Quantity == 0 || uint64(selection.Quantity) > math.MaxUint32 || utf8.RuneCountInString(selection.GroupID) > 26 || utf8.RuneCountInString(selection.ModifierID) > 26 {
				return gerror.NewCode(consts.CodeInvalidRequest, "加料选择无效")
			}
			if _, exists := seenModifiers[key]; exists {
				return gerror.NewCode(consts.CodeInvalidRequest, "加料选项重复")
			}
			seenModifiers[key] = struct{}{}
		}
		for _, selection := range item.Combo {
			key := selection.GroupID + "\x00" + selection.OptionID
			if selection.GroupID == "" || selection.OptionID == "" || selection.Quantity == 0 || uint64(selection.Quantity) > math.MaxUint32 || utf8.RuneCountInString(selection.GroupID) > 26 || utf8.RuneCountInString(selection.OptionID) > 26 {
				return gerror.NewCode(consts.CodeInvalidRequest, "套餐选择无效")
			}
			if _, exists := seenCombo[key]; exists {
				return gerror.NewCode(consts.CodeInvalidRequest, "套餐选项重复")
			}
			seenCombo[key] = struct{}{}
		}
	}
	return nil
}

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

func (s *Service) price(actor Actor, storeID, publicationID string, in CreateOrderInput, snapshot model.MenuSnapshot) (model.Order, error) {
	catalog := make(map[string]pricedSKU)
	for _, category := range snapshot.Categories {
		for _, product := range category.Products {
			for _, sku := range product.SKUs {
				if _, duplicate := catalog[sku.ID]; duplicate {
					return model.Order{}, gerror.NewCode(consts.CodeConflict, "发布菜单包含重复 SKU")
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
			return model.Order{}, gerror.NewCode(consts.CodeInvalidRequest, "发布菜单中不存在该 SKU")
		}
		product, sku := priced.product, priced.sku
		if !sku.Available {
			return model.Order{}, gerror.NewCode(consts.CodeInvalidRequest, "SKU 不可用")
		}
		if sku.FinalPriceAmount < 0 {
			return model.Order{}, gerror.NewCode(consts.CodeConflict, "发布菜单包含负数 SKU 价格")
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
			return model.Order{}, gerror.NewCode(consts.CodeInvalidRequest, "订单项总额不能为负数")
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
			return nil, gerror.NewCode(consts.CodeConflict, "发布菜单中的 SKU 引用了未知规格值")
		}
		result = append(result, value)
	}
	return result, nil
}

func buildModifiers(product model.DraftMenuProduct, requested []ModifierSelectionInput) ([]model.OrderItemModifierGroup, int64, error) {
	byGroup := make(map[string][]ModifierSelectionInput)
	groups := make(map[string]model.DraftMenuModifierGroup)
	for _, group := range product.ModifierGroups {
		groups[group.ID] = group
	}
	for _, selection := range requested {
		if _, ok := groups[selection.GroupID]; !ok {
			return nil, 0, gerror.NewCode(consts.CodeInvalidRequest, "加料组不适用于该商品")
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
				return nil, 0, gerror.NewCode(consts.CodeInvalidRequest, "加料项不属于该分组")
			}
			if !group.AllowRepeat && selection.Quantity != 1 {
				return nil, 0, gerror.NewCode(consts.CodeInvalidRequest, "加料组不允许重复选择")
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
			return nil, 0, gerror.NewCode(consts.CodeInvalidRequest, "加料选择数量超出分组限制")
		}
		if len(snapshot.Selections) > 0 {
			result = append(result, snapshot)
		}
	}
	return result, total, nil
}

func buildCombo(product model.DraftMenuProduct, requested []ComboSelectionInput) ([]model.OrderItemComboGroup, int64, error) {
	if product.ProductType != "combo" {
		if len(requested) != 0 {
			return nil, 0, gerror.NewCode(consts.CodeInvalidRequest, "非套餐商品不能包含套餐选择")
		}
		return []model.OrderItemComboGroup{}, 0, nil
	}
	if product.Combo == nil {
		return nil, 0, gerror.NewCode(consts.CodeConflict, "套餐商品没有套餐定义")
	}
	byGroup := make(map[string][]ComboSelectionInput)
	groups := make(map[string]model.DraftMenuComboGroup)
	for _, group := range product.Combo.Groups {
		groups[group.ID] = group
	}
	for _, selection := range requested {
		if _, ok := groups[selection.GroupID]; !ok {
			return nil, 0, gerror.NewCode(consts.CodeInvalidRequest, "套餐组不适用于该商品")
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
				return nil, 0, gerror.NewCode(consts.CodeInvalidRequest, "套餐选项无效或不可用")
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
			return nil, 0, gerror.NewCode(consts.CodeInvalidRequest, "套餐选择数量超出分组限制")
		}
		result = append(result, snapshot)
	}
	return result, total, nil
}

func (s *Service) authorize(ctx context.Context, actor Actor, storeID string) error {
	return s.authorizePermission(ctx, actor, storeID, PermissionCreate)
}

func (s *Service) authorizePermission(ctx context.Context, actor Actor, storeID, requiredPermission string) error {
	if actor.TenantID == "" {
		return gerror.NewCode(consts.CodeUnauthenticated)
	}
	isTenantUser := actor.UserID != "" && actor.PlatformAdminID == ""
	isPlatformAdmin := actor.UserID == "" && len(actor.PlatformAdminID) == 26
	if !isTenantUser && !isPlatformAdmin {
		return gerror.NewCode(consts.CodeForbidden, "订单操作身份无效")
	}
	if actor.StoreID == "" || storeID == "" || actor.StoreID != storeID {
		return gerror.NewCode(consts.CodeForbidden, "当前选择的门店与请求门店不一致")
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
		return gerror.NewCode(consts.CodeForbidden)
	}
	return nil
}

func safeAdd(a, b int64) (int64, bool) {
	if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
		return 0, false
	}
	return a + b, true
}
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
func amountOverflow() error {
	return gerror.NewCode(consts.CodeInvalidRequest, "金额超出支持范围")
}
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
