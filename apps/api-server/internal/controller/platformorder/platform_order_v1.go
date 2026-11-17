package platformorder

import (
	"context"

	"api-server/api/platform/order/v1"
	"api-server/internal/consts"
	appMiddleware "api-server/internal/service/middleware"
	orderService "api-server/internal/service/order"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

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

func (c *ControllerV1) SetOrderHeld(ctx context.Context, req *v1.SetOrderHeldReq) (*v1.SetOrderHeldRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	if req.Held == nil {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "held 不能为空")
	}
	result, err := c.service.SetOrderHeld(ctx, actor, req.StoreID, req.OrderID, *req.Held)
	if err != nil {
		return nil, err
	}
	response := v1.SetOrderHeldRes(result)
	return &response, nil
}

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

func (c *ControllerV1) selectedActor(ctx context.Context) (orderService.Actor, error) {
	claims, ok := appMiddleware.PlatformClaimsFromContext(ctx)
	if !ok {
		return orderService.Actor{}, gerror.NewCode(consts.CodeUnauthenticated)
	}
	tenant, ok := appMiddleware.TargetTenantFromContext(ctx)
	if !ok || tenant.ID == "" || tenant.Status != 1 {
		return orderService.Actor{}, gerror.NewCode(consts.CodeForbidden, "未建立可信目标租户上下文")
	}
	storeID := g.RequestFromCtx(ctx).GetRouter("storeId").String()
	store, err := c.management.ResolveActiveStore(ctx, tenant.ID, storeID)
	if err != nil {
		return orderService.Actor{}, err
	}
	return orderService.Actor{TenantID: tenant.ID, PlatformAdminID: claims.PlatformAdminID, StoreID: store.ID}, nil
}
