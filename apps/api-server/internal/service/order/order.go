// Package order implements order creation and pricing without persistence details.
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
	PermissionCreate   = "order.create"
	PermissionModify   = "order.modify"
	PermissionConfirm  = "order.confirm"
	PermissionCancel   = "order.cancel"
	PermissionComplete = "order.complete"
	PermissionReturn   = "order.return"
)

type Actor struct{ TenantID, UserID, StoreID string }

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

// Repository implementations must scope both methods by tenant and store.
// CreateOrder atomically handles request idempotency, locks/validates an open
// dining session when present, allocates the order number, and writes the
// aggregate and event. A reused request ID with a different hash is a conflict.
type Repository interface {
	LoadPublication(context.Context, string, string, string) (*model.MenuPublication, error)
	CreateOrder(context.Context, model.OrderCreateCommand) (model.OrderCreateResult, error)
	SetOrderHeld(context.Context, model.OrderHeldCommand) (model.OrderHeldResult, error)
	TransitionOrder(context.Context, model.OrderTransitionCommand) (model.OrderTransitionResult, error)
	LoadOrderModificationContext(context.Context, string, string, string) (*model.OrderModificationContext, error)
	AddOrderItems(context.Context, model.OrderAddItemsCommand) (model.OrderAddItemsResult, error)
	ReturnOrderItem(context.Context, model.OrderReturnItemCommand) (model.OrderReturnItemResult, error)
}

type Port interface {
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
		return nil, gerror.New("order repository and authorization provider are required")
	}
	return &Service{repository: repository, authorization: authorization, now: time.Now, newID: func() string { return ulid.Make().String() }}, nil
}

func (s *Service) ReturnOrderItem(ctx context.Context, actor Actor, storeID, orderID, itemID string, quantity uint, reason, requestID string) (model.OrderReturnItemResult, error) {
	if err := s.authorizePermission(ctx, actor, storeID, PermissionReturn); err != nil {
		return model.OrderReturnItemResult{}, err
	}
	orderID, itemID, reason, requestID = strings.TrimSpace(orderID), strings.TrimSpace(itemID), strings.TrimSpace(reason), strings.TrimSpace(requestID)
	if orderID == "" || itemID == "" || utf8.RuneCountInString(orderID) > 26 || utf8.RuneCountInString(itemID) > 26 || quantity == 0 || uint64(quantity) > math.MaxUint32 || reason == "" || utf8.RuneCountInString(reason) > 500 || requestID == "" || utf8.RuneCountInString(requestID) > 128 {
		return model.OrderReturnItemResult{}, gerror.NewCode(consts.CodeInvalidRequest, "orderId, itemId, quantity, reason and requestId must fit their limits")
	}
	canonical := struct {
		TenantID string `json:"tenantId"`
		StoreID  string `json:"storeId"`
		OrderID  string `json:"orderId"`
		ItemID   string `json:"itemId"`
		Quantity uint   `json:"quantity"`
		Reason   string `json:"reason"`
	}{actor.TenantID, storeID, orderID, itemID, quantity, reason}
	encoded, err := json.Marshal(canonical)
	if err != nil {
		return model.OrderReturnItemResult{}, gerror.WrapCode(consts.CodeInternal, err, "hash normalized return request")
	}
	digest := sha256.Sum256(encoded)
	result, err := s.repository.ReturnOrderItem(ctx, model.OrderReturnItemCommand{TenantID: actor.TenantID, StoreID: storeID, OrderID: orderID, OrderItemID: itemID, Quantity: quantity, Reason: reason, ActorID: actor.UserID, RequestID: requestID, RequestSHA256: hex.EncodeToString(digest[:]), ReturnedAt: s.now().UTC()})
	if err != nil {
		return model.OrderReturnItemResult{}, preserveCode(err, "return order item")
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
		return model.OrderAddItemsResult{}, gerror.NewCode(consts.CodeInvalidRequest, "invalid orderId")
	}
	if err := validateInput(requestID, input); err != nil {
		return model.OrderAddItemsResult{}, err
	}
	orderContext, err := s.repository.LoadOrderModificationContext(ctx, actor.TenantID, storeID, orderID)
	if err != nil {
		return model.OrderAddItemsResult{}, preserveCode(err, "load order modification context")
	}
	if orderContext == nil {
		return model.OrderAddItemsResult{}, gerror.NewCode(consts.CodeNotFound, "order not found")
	}
	if orderContext.Held || (orderContext.Status != model.OrderStatusDraft && orderContext.Status != model.OrderStatusConfirmed) {
		return model.OrderAddItemsResult{}, gerror.NewCode(consts.CodeConflict, "order does not allow added items")
	}
	publication, err := s.repository.LoadPublication(ctx, actor.TenantID, storeID, orderContext.MenuPublicationID)
	if err != nil {
		return model.OrderAddItemsResult{}, preserveCode(err, "load order menu publication")
	}
	if publication == nil {
		return model.OrderAddItemsResult{}, gerror.NewCode(consts.CodeNotFound, "menu publication not found")
	}
	var snapshot model.MenuSnapshot
	if err = json.Unmarshal(publication.Snapshot, &snapshot); err != nil {
		return model.OrderAddItemsResult{}, gerror.WrapCode(consts.CodeInternal, err, "decode menu publication")
	}
	if snapshot.SchemaVersion != 2 || snapshot.StoreID != storeID || publication.ID != orderContext.MenuPublicationID || publication.StoreID != storeID || publication.TenantID != actor.TenantID {
		return model.OrderAddItemsResult{}, gerror.NewCode(consts.CodeConflict, "order menu publication does not match the requested store or schema")
	}
	input.PublicationID = publication.ID
	priced, err := s.price(actor, storeID, publication.ID, input, snapshot)
	if err != nil {
		return model.OrderAddItemsResult{}, err
	}
	hashInput := struct {
		TenantID string                 `json:"tenantId"`
		StoreID  string                 `json:"storeId"`
		OrderID  string                 `json:"orderId"`
		Items    []CreateOrderItemInput `json:"items"`
	}{actor.TenantID, storeID, orderID, input.Items}
	encoded, err := json.Marshal(hashInput)
	if err != nil {
		return model.OrderAddItemsResult{}, gerror.WrapCode(consts.CodeInternal, err, "hash normalized add-items request")
	}
	digest := sha256.Sum256(encoded)
	result, err := s.repository.AddOrderItems(ctx, model.OrderAddItemsCommand{TenantID: actor.TenantID, StoreID: storeID, OrderID: orderID, ActorID: actor.UserID, RequestID: requestID, RequestSHA256: hex.EncodeToString(digest[:]), Items: priced.Items})
	if err != nil {
		return model.OrderAddItemsResult{}, preserveCode(err, "add order items")
	}
	return result, nil
}

func (s *Service) TransitionOrder(ctx context.Context, actor Actor, storeID, orderID, toStatus string) (model.OrderTransitionResult, error) {
	orderID, toStatus = strings.TrimSpace(orderID), strings.TrimSpace(toStatus)
	if orderID == "" || utf8.RuneCountInString(orderID) > 26 {
		return model.OrderTransitionResult{}, gerror.NewCode(consts.CodeInvalidRequest, "invalid orderId")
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
		return model.OrderTransitionResult{}, gerror.NewCode(consts.CodeInvalidRequest, "invalid target order status")
	}
	if err := s.authorizePermission(ctx, actor, storeID, permission); err != nil {
		return model.OrderTransitionResult{}, err
	}
	result, err := s.repository.TransitionOrder(ctx, model.OrderTransitionCommand{TenantID: actor.TenantID, StoreID: storeID, OrderID: orderID, ToStatus: toStatus, ActorID: actor.UserID, RequestID: ulid.Make().String(), ChangedAt: s.now().UTC()})
	if err != nil {
		return model.OrderTransitionResult{}, preserveCode(err, "transition order")
	}
	return result, nil
}

func (s *Service) SetOrderHeld(ctx context.Context, actor Actor, storeID, orderID string, held bool) (model.OrderHeldResult, error) {
	if err := s.authorizePermission(ctx, actor, storeID, PermissionModify); err != nil {
		return model.OrderHeldResult{}, err
	}
	orderID = strings.TrimSpace(orderID)
	if orderID == "" || utf8.RuneCountInString(orderID) > 26 {
		return model.OrderHeldResult{}, gerror.NewCode(consts.CodeInvalidRequest, "invalid orderId")
	}
	result, err := s.repository.SetOrderHeld(ctx, model.OrderHeldCommand{TenantID: actor.TenantID, StoreID: storeID, OrderID: orderID, Held: held, ActorID: actor.UserID, RequestID: ulid.Make().String()})
	if err != nil {
		return model.OrderHeldResult{}, preserveCode(err, "set order held state")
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
		return model.OrderCreateResult{}, preserveCode(err, "load menu publication")
	}
	if publication == nil {
		return model.OrderCreateResult{}, gerror.NewCode(consts.CodeNotFound, "menu publication not found")
	}
	var snapshot model.MenuSnapshot
	if err = json.Unmarshal(publication.Snapshot, &snapshot); err != nil {
		return model.OrderCreateResult{}, gerror.WrapCode(consts.CodeInternal, err, "decode menu publication")
	}
	if snapshot.SchemaVersion != 2 || snapshot.StoreID != storeID || publication.ID != input.PublicationID || publication.StoreID != storeID || publication.TenantID != actor.TenantID {
		return model.OrderCreateResult{}, gerror.NewCode(consts.CodeConflict, "menu publication does not match the requested store or schema")
	}
	order, err := s.price(actor, storeID, publication.ID, input, snapshot)
	if err != nil {
		return model.OrderCreateResult{}, err
	}
	hash, err := requestHash(actor.TenantID, storeID, input)
	if err != nil {
		return model.OrderCreateResult{}, gerror.WrapCode(consts.CodeInternal, err, "hash normalized order request")
	}
	result, err := s.repository.CreateOrder(ctx, model.OrderCreateCommand{RequestID: requestID, RequestSHA256: hash, Order: order})
	if err != nil {
		return model.OrderCreateResult{}, preserveCode(err, "create order")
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
		return gerror.NewCode(consts.CodeInvalidRequest, "requestId, publicationId, guestCount, items and note must fit their limits")
	}
	switch in.OrderType {
	case model.OrderTypeDineIn:
		if in.SessionID == "" || utf8.RuneCountInString(in.SessionID) > 26 {
			return gerror.NewCode(consts.CodeInvalidRequest, "dine-in orders require a valid sessionId")
		}
	case model.OrderTypeTakeaway, model.OrderTypeQuickSale:
		if in.SessionID != "" {
			return gerror.NewCode(consts.CodeInvalidRequest, "only dine-in orders may specify sessionId")
		}
	default:
		return gerror.NewCode(consts.CodeInvalidRequest, "invalid orderType")
	}
	for _, item := range in.Items {
		if item.SKUID == "" || utf8.RuneCountInString(item.SKUID) > 26 || item.Quantity == 0 || uint64(item.Quantity) > math.MaxUint32 || utf8.RuneCountInString(item.Note) > 500 {
			return gerror.NewCode(consts.CodeInvalidRequest, "each item requires a valid skuId, positive quantity and valid note")
		}
		seenModifiers, seenCombo := map[string]struct{}{}, map[string]struct{}{}
		for _, selection := range item.Modifiers {
			key := selection.GroupID + "\x00" + selection.ModifierID
			if selection.GroupID == "" || selection.ModifierID == "" || selection.Quantity == 0 || uint64(selection.Quantity) > math.MaxUint32 || utf8.RuneCountInString(selection.GroupID) > 26 || utf8.RuneCountInString(selection.ModifierID) > 26 {
				return gerror.NewCode(consts.CodeInvalidRequest, "invalid modifier selection")
			}
			if _, exists := seenModifiers[key]; exists {
				return gerror.NewCode(consts.CodeInvalidRequest, "duplicate modifier selection")
			}
			seenModifiers[key] = struct{}{}
		}
		for _, selection := range item.Combo {
			key := selection.GroupID + "\x00" + selection.OptionID
			if selection.GroupID == "" || selection.OptionID == "" || selection.Quantity == 0 || uint64(selection.Quantity) > math.MaxUint32 || utf8.RuneCountInString(selection.GroupID) > 26 || utf8.RuneCountInString(selection.OptionID) > 26 {
				return gerror.NewCode(consts.CodeInvalidRequest, "invalid combo selection")
			}
			if _, exists := seenCombo[key]; exists {
				return gerror.NewCode(consts.CodeInvalidRequest, "duplicate combo selection")
			}
			seenCombo[key] = struct{}{}
		}
	}
	return nil
}

func requestHash(tenantID, storeID string, in CreateOrderInput) (string, error) {
	canonical := struct {
		TenantID string           `json:"tenantId"`
		StoreID  string           `json:"storeId"`
		Input    CreateOrderInput `json:"input"`
	}{tenantID, storeID, in}
	encoded, err := json.Marshal(canonical)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:]), nil
}

func (s *Service) price(actor Actor, storeID, publicationID string, in CreateOrderInput, snapshot model.MenuSnapshot) (model.Order, error) {
	products := make(map[string]model.DraftMenuProduct)
	for _, category := range snapshot.Categories {
		for _, product := range category.Products {
			for _, sku := range product.SKUs {
				if _, duplicate := products[sku.ID]; duplicate {
					return model.Order{}, gerror.NewCode(consts.CodeConflict, "publication contains duplicate SKU")
				}
				products[sku.ID] = product
			}
		}
	}
	items := make([]model.OrderItem, 0, len(in.Items))
	var subtotal int64
	for index, requested := range in.Items {
		product, ok := products[requested.SKUID]
		if !ok {
			return model.Order{}, gerror.NewCode(consts.CodeInvalidRequest, "SKU is not present in the publication")
		}
		var sku model.DraftMenuSKU
		for _, candidate := range product.SKUs {
			if candidate.ID == requested.SKUID {
				sku = candidate
				break
			}
		}
		if !sku.Available {
			return model.Order{}, gerror.NewCode(consts.CodeInvalidRequest, "SKU is unavailable")
		}
		if sku.FinalPriceAmount < 0 {
			return model.Order{}, gerror.NewCode(consts.CodeConflict, "publication contains a negative SKU price")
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
			return model.Order{}, gerror.NewCode(consts.CodeInvalidRequest, "item total must not be negative")
		}
		subtotal, ok = safeAdd(subtotal, lineTotal)
		if !ok {
			return model.Order{}, amountOverflow()
		}
		items = append(items, model.OrderItem{ID: s.newID(), LineNo: uint(index + 1), SKUID: sku.ID, ProductCode: product.Code, ProductName: product.Name, SKUCode: sku.Code, SKUName: sku.Name, SpecSnapshot: specs, ModifierSnapshot: modifiers, ComboSnapshot: combos, Quantity: requested.Quantity, UnitPriceAmount: sku.FinalPriceAmount, ModifierAmount: modifierAmount, ComboDeltaAmount: comboAmount, DiscountAmount: 0, TotalAmount: lineTotal, Status: model.OrderItemStatusActive, Note: requested.Note, CreatedBy: actor.UserID})
	}
	fulfillment := model.OrderTypeTakeaway
	if in.OrderType == model.OrderTypeDineIn {
		fulfillment = model.OrderTypeDineIn
	}
	return model.Order{ID: s.newID(), TenantID: actor.TenantID, StoreID: storeID, OrderType: in.OrderType, FulfillmentType: fulfillment, DiningSessionID: in.SessionID, MenuPublicationID: publicationID, Status: model.OrderStatusDraft, GuestCount: in.GuestCount, SubtotalAmount: subtotal, TotalAmount: subtotal, Note: in.Note, CreatedBy: actor.UserID, CreatedAt: s.now().UTC(), Items: items}, nil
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
			return nil, gerror.NewCode(consts.CodeConflict, "publication SKU references an unknown specification value")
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
			return nil, 0, gerror.NewCode(consts.CodeInvalidRequest, "modifier group is not valid for product")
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
				return nil, 0, gerror.NewCode(consts.CodeInvalidRequest, "modifier is not valid for group")
			}
			if !group.AllowRepeat && selection.Quantity != 1 {
				return nil, 0, gerror.NewCode(consts.CodeInvalidRequest, "modifier group does not allow repeats")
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
			return nil, 0, gerror.NewCode(consts.CodeInvalidRequest, "modifier selection count is outside group limits")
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
			return nil, 0, gerror.NewCode(consts.CodeInvalidRequest, "non-combo product cannot have combo selections")
		}
		return []model.OrderItemComboGroup{}, 0, nil
	}
	if product.Combo == nil {
		return nil, 0, gerror.NewCode(consts.CodeConflict, "combo product has no combo definition")
	}
	byGroup := make(map[string][]ComboSelectionInput)
	groups := make(map[string]model.DraftMenuComboGroup)
	for _, group := range product.Combo.Groups {
		groups[group.ID] = group
	}
	for _, selection := range requested {
		if _, ok := groups[selection.GroupID]; !ok {
			return nil, 0, gerror.NewCode(consts.CodeInvalidRequest, "combo group is not valid for product")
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
				return nil, 0, gerror.NewCode(consts.CodeInvalidRequest, "combo option is invalid or unavailable")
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
			return nil, 0, gerror.NewCode(consts.CodeInvalidRequest, "combo selection count is outside group limits")
		}
		result = append(result, snapshot)
	}
	return result, total, nil
}

func (s *Service) authorize(ctx context.Context, actor Actor, storeID string) error {
	return s.authorizePermission(ctx, actor, storeID, PermissionCreate)
}

func (s *Service) authorizePermission(ctx context.Context, actor Actor, storeID, requiredPermission string) error {
	if actor.TenantID == "" || actor.UserID == "" {
		return gerror.NewCode(consts.CodeUnauthenticated)
	}
	if actor.StoreID == "" || storeID == "" || actor.StoreID != storeID {
		return gerror.NewCode(consts.CodeForbidden, "selected store does not match request store")
	}
	authorization, err := s.authorization.GetAuthorization(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return preserveCode(err, "load fresh authorization")
	}
	storeOK, permissionOK := false, false
	for _, store := range authorization.Stores {
		if store.StoreID == storeID {
			storeOK = true
			break
		}
	}
	for _, permission := range authorization.Permissions {
		if permission == requiredPermission {
			permissionOK = true
			break
		}
	}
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
	return gerror.NewCode(consts.CodeInvalidRequest, "amount exceeds supported range")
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
