package order

import (
	"context"
	"strings"

	"api-server/api/order/v1"
	"api-server/internal/consts"
	appMiddleware "api-server/internal/service/middleware"
	orderService "api-server/internal/service/order"
)

// ListOrders 校验已选门店后分页查询历史订单。
func (c *ControllerV1) ListOrders(ctx context.Context, req *v1.ListOrdersReq) (*v1.ListOrdersRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	held, err := optionalHeld(req.Held)
	if err != nil {
		return nil, err
	}
	result, err := c.service.ListOrders(ctx, actor, req.StoreID, orderService.ListOrdersInput{
		OrderNo: req.OrderNo, CreatedFrom: req.CreatedFrom, CreatedTo: req.CreatedTo, BusinessDay: req.BusinessDay,
		Status: req.Status, Payment: req.Payment, CashierID: req.CashierID, TableID: req.TableID, SessionID: req.SessionID, Source: req.Source, Acceptance: req.Acceptance,
		Incomplete: req.Incomplete, Held: held, Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	response := v1.ListOrdersRes(result)
	return &response, nil
}

// optionalHeld 把挂单查询参数解析成可选布尔值。空值表示不按挂单筛选。
func optionalHeld(value string) (*bool, error) {
	switch strings.TrimSpace(value) {
	case "":
		return nil, nil
	case "true", "1":
		held := true
		return &held, nil
	case "false", "0":
		held := false
		return &held, nil
	default:
		return nil, fail(consts.CodeInvalidRequest, "挂单筛选无效")
	}
}

// GetOrder 校验已选门店后查询订单详情。
func (c *ControllerV1) GetOrder(ctx context.Context, req *v1.GetOrderReq) (*v1.GetOrderRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.GetOrder(ctx, actor, req.StoreID, req.OrderID)
	if err != nil {
		return nil, err
	}
	response := v1.GetOrderRes(result)
	return &response, nil
}

// CreateOrder 校验已选门店后按幂等键创建订单。
func (c *ControllerV1) CreateOrder(ctx context.Context, req *v1.CreateOrderReq) (*v1.CreateOrderRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	items := mapOrderItems(req.Items)
	result, err := c.service.CreateOrder(ctx, actor, req.StoreID, req.IdempotencyKey, orderService.CreateOrderInput{OrderType: req.OrderType, SessionID: req.SessionID, PublicationID: req.PublicationID, GuestCount: req.GuestCount, Note: req.Note, Items: items})
	if err != nil {
		return nil, err
	}
	response := v1.CreateOrderRes(result)
	return &response, nil
}

// AddOrderItems 校验已选门店后按幂等键为订单加菜。
func (c *ControllerV1) AddOrderItems(ctx context.Context, req *v1.AddOrderItemsReq) (*v1.AddOrderItemsRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.AddOrderItems(ctx, actor, req.StoreID, req.OrderID, req.IdempotencyKey, mapOrderItems(req.Items))
	if err != nil {
		return nil, err
	}
	response := v1.AddOrderItemsRes(result)
	return &response, nil
}

// ReturnOrderItem 校验已选门店后按幂等键退回订单中的指定菜品。
func (c *ControllerV1) ReturnOrderItem(ctx context.Context, req *v1.ReturnOrderItemReq) (*v1.ReturnOrderItemRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.ReturnOrderItem(ctx, actor, req.StoreID, req.OrderID, req.ItemID, req.Quantity, req.Reason, req.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	response := v1.ReturnOrderItemRes(result)
	return &response, nil
}

// QuoteOrder 校验已选门店后按已发布菜单试算成交价，不创建订单、不收款。
func (c *ControllerV1) QuoteOrder(ctx context.Context, req *v1.QuoteOrderReq) (*v1.QuoteOrderRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.QuoteOrder(ctx, actor, req.StoreID, orderService.QuoteOrderInput{OrderType: req.OrderType, PublicationID: req.PublicationID, OrderID: req.OrderID, Items: mapOrderItems(req.Items)})
	if err != nil {
		return nil, err
	}
	response := v1.QuoteOrderRes(result)
	return &response, nil
}

// mapOrderItems 把接口中的菜品、加料和套餐选项转换成服务层输入。
func mapOrderItems(source []v1.CreateOrderItem) []orderService.CreateOrderItemInput {
	items := make([]orderService.CreateOrderItemInput, len(source))
	for i, item := range source {
		modifiers := make([]orderService.ModifierSelectionInput, len(item.Modifiers))
		for j, selection := range item.Modifiers {
			modifiers[j] = orderService.ModifierSelectionInput{GroupID: selection.GroupID, ModifierID: selection.ModifierID, Quantity: selection.Quantity}
		}
		combo := make([]orderService.ComboSelectionInput, len(item.Combo))
		for j, selection := range item.Combo {
			combo[j] = orderService.ComboSelectionInput{GroupID: selection.GroupID, OptionID: selection.OptionID, Quantity: selection.Quantity}
		}
		items[i] = orderService.CreateOrderItemInput{SKUID: item.SKUID, Quantity: item.Quantity, Note: item.Note, Modifiers: modifiers, Combo: combo}
	}
	return items
}

// DecideOrderAcceptance 校验已选门店后接单或拒单。租户和门店来自登录身份。
func (c *ControllerV1) DecideOrderAcceptance(ctx context.Context, req *v1.DecideOrderAcceptanceReq) (*v1.DecideOrderAcceptanceRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.DecideOrderAcceptance(ctx, actor, req.StoreID, req.OrderID, req.Decision, req.Reason, req.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	response := v1.DecideOrderAcceptanceRes(result)
	return &response, nil
}

// TransitionOrder 校验已选门店后将订单流转到目标状态。
func (c *ControllerV1) TransitionOrder(ctx context.Context, req *v1.TransitionOrderReq) (*v1.TransitionOrderRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.TransitionOrder(ctx, actor, req.StoreID, req.OrderID, req.Status)
	if err != nil {
		return nil, err
	}
	response := v1.TransitionOrderRes(result)
	return &response, nil
}

// ListHeldOrders 校验已选门店后返回草稿挂单，供收银台取单。
func (c *ControllerV1) ListHeldOrders(ctx context.Context, req *v1.ListHeldOrdersReq) (*v1.ListHeldOrdersRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.ListHeldOrders(ctx, actor, req.StoreID)
	if err != nil {
		return nil, err
	}
	response := v1.ListHeldOrdersRes(result)
	return &response, nil
}

// SetOrderHeld 校验已选门店后设置或取消挂单；held 为空时返回参数错误。
func (c *ControllerV1) SetOrderHeld(ctx context.Context, req *v1.SetOrderHeldReq) (*v1.SetOrderHeldRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	if req.Held == nil {
		return nil, fail(consts.CodeInvalidRequest, "held 不能为空")
	}
	result, err := c.service.SetOrderHeld(ctx, actor, req.StoreID, req.OrderID, *req.Held)
	if err != nil {
		return nil, err
	}
	response := v1.SetOrderHeldRes(result)
	return &response, nil
}

// selectedActor 从上下文取出已登录且已选门店的订单操作者，否则返回未登录或禁止访问。
func selectedActor(ctx context.Context) (orderService.Actor, error) {
	claims, ok := appMiddleware.ClaimsFromContext(ctx)
	if !ok {
		return orderService.Actor{}, fail(consts.CodeUnauthenticated)
	}
	if claims.StoreID == "" {
		return orderService.Actor{}, fail(consts.CodeForbidden, "必须先选择门店")
	}
	return orderService.Actor{TenantID: claims.TenantID, UserID: claims.UserID, StoreID: claims.StoreID}, nil
}
