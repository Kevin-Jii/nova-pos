package order

import (
	"context"

	"api-server/api/platform/order/v1"
)

type IOrderV1 interface {
	// CreateOrder 以平台管理员身份，按幂等键在目标租户指定门店创建订单。
	CreateOrder(context.Context, *v1.CreateOrderReq) (*v1.CreateOrderRes, error)
	// SetOrderHeld 以平台管理员身份设置或取消目标租户订单的挂起状态。
	SetOrderHeld(context.Context, *v1.SetOrderHeldReq) (*v1.SetOrderHeldRes, error)
	// TransitionOrder 以平台管理员身份将目标租户订单流转到目标状态。
	TransitionOrder(context.Context, *v1.TransitionOrderReq) (*v1.TransitionOrderRes, error)
	// AddOrderItems 以平台管理员身份按幂等键为目标租户订单加菜。
	AddOrderItems(context.Context, *v1.AddOrderItemsReq) (*v1.AddOrderItemsRes, error)
	// ReturnOrderItem 以平台管理员身份按幂等键退回目标租户订单中的指定菜品。
	ReturnOrderItem(context.Context, *v1.ReturnOrderItemReq) (*v1.ReturnOrderItemRes, error)
}
