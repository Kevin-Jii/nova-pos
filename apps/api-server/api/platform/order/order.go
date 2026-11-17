package order

import (
	"context"

	"api-server/api/platform/order/v1"
)

type IOrderV1 interface {
	CreateOrder(context.Context, *v1.CreateOrderReq) (*v1.CreateOrderRes, error)
	SetOrderHeld(context.Context, *v1.SetOrderHeldReq) (*v1.SetOrderHeldRes, error)
	TransitionOrder(context.Context, *v1.TransitionOrderReq) (*v1.TransitionOrderRes, error)
	AddOrderItems(context.Context, *v1.AddOrderItemsReq) (*v1.AddOrderItemsRes, error)
	ReturnOrderItem(context.Context, *v1.ReturnOrderItemReq) (*v1.ReturnOrderItemRes, error)
}
