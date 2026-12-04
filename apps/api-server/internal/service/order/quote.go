package order

import (
	"context"
	"encoding/json"
	"math"
	"strings"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

// QuoteOrderInput 是收银台试算请求。其中没有单价、小计或应付字段，成交价只按已发布菜单计算。
type QuoteOrderInput struct {
	OrderType     string                 `json:"orderType"`
	PublicationID string                 `json:"publicationId,omitempty"`
	OrderID       string                 `json:"orderId,omitempty"`
	Items         []CreateOrderItemInput `json:"items"`
}

// QuoteOrder 按已发布菜单和门店计价公式试算成交价。已有订单时沿用该单的菜单版本、优惠、税额和履约方式。
func (s *Service) QuoteOrder(ctx context.Context, actor Actor, storeID string, in QuoteOrderInput) (model.OrderQuote, error) {
	in.OrderType = strings.TrimSpace(in.OrderType)
	in.PublicationID = strings.TrimSpace(in.PublicationID)
	in.OrderID = strings.TrimSpace(in.OrderID)
	wrapper := CreateOrderInput{Items: in.Items}
	normalizeInput(&wrapper)
	in.Items = wrapper.Items
	if err := validateQuoteItems(in.Items); err != nil {
		return model.OrderQuote{}, err
	}
	if in.OrderID != "" {
		return s.quoteExistingOrder(ctx, actor, storeID, in)
	}
	return s.quoteNewOrder(ctx, actor, storeID, in)
}

// quoteNewOrder 试算一张尚未创建的订单，公式与 CreateOrder 相同。
func (s *Service) quoteNewOrder(ctx context.Context, actor Actor, storeID string, in QuoteOrderInput) (model.OrderQuote, error) {
	if err := s.authorizePermission(ctx, actor, storeID, PermissionCreate); err != nil {
		return model.OrderQuote{}, err
	}
	if in.PublicationID == "" || utf8.RuneCountInString(in.PublicationID) > 26 || !validQuoteOrderType(in.OrderType) {
		return model.OrderQuote{}, fail(consts.CodeInvalidRequest, "publicationId 和 orderType 必须符合限制")
	}
	snapshot, err := s.loadMenuSnapshot(ctx, actor, storeID, in.PublicationID, in.PublicationID)
	if err != nil {
		return model.OrderQuote{}, err
	}
	priced, err := s.price(actor, storeID, in.PublicationID, CreateOrderInput{OrderType: in.OrderType, PublicationID: in.PublicationID, GuestCount: 1, Items: in.Items}, snapshot)
	if err != nil {
		return model.OrderQuote{}, err
	}
	rules, err := s.repository.LoadStorePricingRules(ctx, actor.TenantID, storeID)
	if err != nil {
		return model.OrderQuote{}, preserveCode(err, "加载门店计价规则")
	}
	charges, err := applyStoreCharges(priced.SubtotalAmount, priced.DiscountAmount, priced.TaxAmount, priced.FulfillmentType, rules)
	if err != nil {
		return model.OrderQuote{}, err
	}
	return quoteFromItems(priced.Items, charges), nil
}

// quoteExistingOrder 按加菜同一公式试算追加菜品后的整单金额。
func (s *Service) quoteExistingOrder(ctx context.Context, actor Actor, storeID string, in QuoteOrderInput) (model.OrderQuote, error) {
	if err := s.authorizePermission(ctx, actor, storeID, PermissionModify); err != nil {
		return model.OrderQuote{}, err
	}
	if utf8.RuneCountInString(in.OrderID) > 26 {
		return model.OrderQuote{}, fail(consts.CodeInvalidRequest, "orderId 无效")
	}
	orderContext, err := s.repository.LoadOrderModificationContext(ctx, actor.TenantID, storeID, in.OrderID)
	if err != nil {
		return model.OrderQuote{}, preserveCode(err, "加载订单修改上下文")
	}
	if orderContext == nil {
		return model.OrderQuote{}, fail(consts.CodeNotFound, "未找到订单")
	}
	if orderContext.Held || (orderContext.Status != model.OrderStatusDraft && orderContext.Status != model.OrderStatusConfirmed) {
		return model.OrderQuote{}, fail(consts.CodeConflict, "订单当前不允许加菜")
	}
	if in.PublicationID != "" && in.PublicationID != orderContext.MenuPublicationID {
		return model.OrderQuote{}, fail(consts.CodeConflict, "菜单发布记录与订单不一致")
	}
	snapshot, err := s.loadMenuSnapshot(ctx, actor, storeID, orderContext.MenuPublicationID, orderContext.MenuPublicationID)
	if err != nil {
		return model.OrderQuote{}, err
	}
	orderType := model.OrderTypeTakeaway
	if orderContext.FulfillmentType == model.OrderTypeDineIn {
		orderType = model.OrderTypeDineIn
	}
	priced, err := s.price(actor, storeID, orderContext.MenuPublicationID, CreateOrderInput{OrderType: orderType, PublicationID: orderContext.MenuPublicationID, GuestCount: 1, Items: in.Items}, snapshot)
	if err != nil {
		return model.OrderQuote{}, err
	}
	var added int64
	for _, item := range priced.Items {
		var ok bool
		added, ok = safeAdd(added, item.TotalAmount)
		if !ok {
			return model.OrderQuote{}, amountOverflow()
		}
	}
	subtotal, ok := safeAdd(orderContext.SubtotalAmount, added)
	if !ok {
		return model.OrderQuote{}, amountOverflow()
	}
	rules, err := s.repository.LoadStorePricingRules(ctx, actor.TenantID, storeID)
	if err != nil {
		return model.OrderQuote{}, preserveCode(err, "加载门店计价规则")
	}
	charges, err := applyStoreCharges(subtotal, orderContext.DiscountAmount, orderContext.TaxAmount, orderContext.FulfillmentType, rules)
	if err != nil {
		return model.OrderQuote{}, err
	}
	return quoteFromItems(priced.Items, charges), nil
}

// loadMenuSnapshot 读取并校验门店已发布菜单快照。
func (s *Service) loadMenuSnapshot(ctx context.Context, actor Actor, storeID, publicationID, expectedID string) (model.MenuSnapshot, error) {
	publication, err := s.repository.LoadPublication(ctx, actor.TenantID, storeID, publicationID)
	if err != nil {
		return model.MenuSnapshot{}, preserveCode(err, "加载菜单发布记录")
	}
	if publication == nil {
		return model.MenuSnapshot{}, fail(consts.CodeNotFound, "未找到菜单发布记录")
	}
	var snapshot model.MenuSnapshot
	if err = json.Unmarshal(publication.Snapshot, &snapshot); err != nil {
		return model.MenuSnapshot{}, gerror.WrapCode(consts.CodeInternal, err, "解码菜单发布记录")
	}
	if snapshot.SchemaVersion != 2 || snapshot.StoreID != storeID || publication.ID != expectedID || publication.StoreID != storeID || publication.TenantID != actor.TenantID {
		return model.MenuSnapshot{}, fail(consts.CodeConflict, "菜单发布记录与请求的门店或数据结构不匹配")
	}
	return snapshot, nil
}

// validateQuoteItems 校验试算明细。请求里不允许也不读取成交价。
func validateQuoteItems(items []CreateOrderItemInput) error {
	if len(items) == 0 {
		return fail(consts.CodeInvalidRequest, "请先添加商品")
	}
	for _, item := range items {
		if item.SKUID == "" || utf8.RuneCountInString(item.SKUID) > 26 || item.Quantity == 0 || uint64(item.Quantity) > math.MaxUint32 || utf8.RuneCountInString(item.Note) > 500 {
			return fail(consts.CodeInvalidRequest, "每个订单项都必须包含有效的 skuId、正数数量和有效备注")
		}
		if err := validateItemSelections(item); err != nil {
			return err
		}
	}
	return nil
}

func validQuoteOrderType(orderType string) bool {
	switch orderType {
	case model.OrderTypeDineIn, model.OrderTypeTakeaway, model.OrderTypeQuickSale:
		return true
	default:
		return false
	}
}

// quoteFromItems 把已计价明细和门店费用公式结果组装成试算响应。
func quoteFromItems(items []model.OrderItem, charges orderCharges) model.OrderQuote {
	lines := make([]model.OrderQuoteLine, 0, len(items))
	for _, item := range items {
		specs := item.SpecSnapshot
		if specs == nil {
			specs = []model.OrderItemSpec{}
		}
		modifiers := item.ModifierSnapshot
		if modifiers == nil {
			modifiers = []model.OrderItemModifierGroup{}
		}
		combos := item.ComboSnapshot
		if combos == nil {
			combos = []model.OrderItemComboGroup{}
		}
		lines = append(lines, model.OrderQuoteLine{
			SKUID: item.SKUID, ProductName: item.ProductName, SKUName: item.SKUName, Quantity: item.Quantity,
			UnitPriceAmount: item.UnitPriceAmount, ModifierAmount: item.ModifierAmount, ComboDeltaAmount: item.ComboDeltaAmount,
			TotalAmount: item.TotalAmount, SelectionSummary: FormatSelectionSummary(specs, modifiers, combos),
			SpecSnapshot: specs, ModifierSnapshot: modifiers, ComboSnapshot: combos,
		})
	}
	return model.OrderQuote{
		Lines: lines, SubtotalAmount: charges.SubtotalAmount, DiscountAmount: charges.DiscountAmount,
		ServiceChargeAmount: charges.ServiceChargeAmount, PackagingFeeAmount: charges.PackagingFeeAmount,
		TaxAmount: charges.TaxAmount, RoundingAmount: charges.RoundingAmount, TotalAmount: charges.TotalAmount,
	}
}
