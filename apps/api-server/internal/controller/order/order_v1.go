package order

import (
	"context"

	"api-server/api/order/v1"
	"api-server/internal/consts"
	appMiddleware "api-server/internal/service/middleware"
	orderService "api-server/internal/service/order"

	"github.com/gogf/gf/v2/errors/gerror"
)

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

func (c *ControllerV1) SetOrderHeld(ctx context.Context, req *v1.SetOrderHeldReq) (*v1.SetOrderHeldRes, error) {
	actor, err := selectedActor(ctx)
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

func selectedActor(ctx context.Context) (orderService.Actor, error) {
	claims, ok := appMiddleware.ClaimsFromContext(ctx)
	if !ok {
		return orderService.Actor{}, gerror.NewCode(consts.CodeUnauthenticated)
	}
	if claims.StoreID == "" {
		return orderService.Actor{}, gerror.NewCode(consts.CodeForbidden, "必须先选择门店")
	}
	return orderService.Actor{TenantID: claims.TenantID, UserID: claims.UserID, StoreID: claims.StoreID}, nil
}
