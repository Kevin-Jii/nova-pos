package platformorder

import (
	"context"

	"api-server/api/platform/order/v1"
	"api-server/internal/consts"
	appMiddleware "api-server/internal/service/middleware"
	orderService "api-server/internal/service/order"

	"github.com/gogf/gf/v2/frame/g"
)

// CreateOrder 以平台目标租户身份按幂等键在指定门店创建订单。
func (c *ControllerV1) CreateOrder(ctx context.Context, req *v1.CreateOrderReq) (*v1.CreateOrderRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.CreateOrder(ctx, actor, req.StoreID, req.IdempotencyKey, orderService.CreateOrderInput{OrderType: req.OrderType, SessionID: req.SessionID, PublicationID: req.PublicationID, GuestCount: req.GuestCount, Note: req.Note, Items: mapOrderItems(req.Items)})
	if err != nil {
		return nil, err
	}
	response := v1.CreateOrderRes(result)
	return &response, nil
}

// SetOrderHeld 以平台目标租户身份设置或取消挂单；held 为空时返回参数错误。
func (c *ControllerV1) SetOrderHeld(ctx context.Context, req *v1.SetOrderHeldReq) (*v1.SetOrderHeldRes, error) {
	actor, err := c.selectedActor(ctx)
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

// TransitionOrder 以平台目标租户身份将订单流转到目标状态。
func (c *ControllerV1) TransitionOrder(ctx context.Context, req *v1.TransitionOrderReq) (*v1.TransitionOrderRes, error) {
	actor, err := c.selectedActor(ctx)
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

// AddOrderItems 以平台目标租户身份按幂等键为订单加菜。
func (c *ControllerV1) AddOrderItems(ctx context.Context, req *v1.AddOrderItemsReq) (*v1.AddOrderItemsRes, error) {
	actor, err := c.selectedActor(ctx)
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

// ReturnOrderItem 以平台目标租户身份按幂等键退回订单中的指定菜品。
func (c *ControllerV1) ReturnOrderItem(ctx context.Context, req *v1.ReturnOrderItemReq) (*v1.ReturnOrderItemRes, error) {
	actor, err := c.selectedActor(ctx)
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

// selectedActor 从平台管理员与已启用的目标租户上下文解析可操作的门店执行者；门店无效时拒绝。
func (c *ControllerV1) selectedActor(ctx context.Context) (orderService.Actor, error) {
	claims, ok := appMiddleware.PlatformClaimsFromContext(ctx)
	if !ok {
		return orderService.Actor{}, fail(consts.CodeUnauthenticated)
	}
	tenant, ok := appMiddleware.TargetTenantFromContext(ctx)
	if !ok || tenant.ID == "" || tenant.Status != 1 {
		return orderService.Actor{}, fail(consts.CodeForbidden, "未建立可信目标租户上下文")
	}
	storeID := g.RequestFromCtx(ctx).GetRouter("storeId").String()
	store, err := c.management.ResolveActiveStore(ctx, tenant.ID, storeID)
	if err != nil {
		return orderService.Actor{}, err
	}
	return orderService.Actor{TenantID: tenant.ID, PlatformAdminID: claims.PlatformAdminID, StoreID: store.ID}, nil
}
