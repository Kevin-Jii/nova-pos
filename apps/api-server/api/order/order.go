package order

import (
	"context"

	"api-server/api/order/v1"
)

type IOrderV1 interface {
	// GetOrder 查询指定订单的详情。
	GetOrder(context.Context, *v1.GetOrderReq) (*v1.GetOrderRes, error)
	// ListOrders 分页查询当前门店的历史订单。
	ListOrders(context.Context, *v1.ListOrdersReq) (*v1.ListOrdersRes, error)
	// CreateOrder 按幂等键创建订单。
	CreateOrder(context.Context, *v1.CreateOrderReq) (*v1.CreateOrderRes, error)
	// ListHeldOrders 查询当前门店的草稿挂单。
	ListHeldOrders(context.Context, *v1.ListHeldOrdersReq) (*v1.ListHeldOrdersRes, error)
	// SetOrderHeld 设置或取消订单挂起。
	SetOrderHeld(context.Context, *v1.SetOrderHeldReq) (*v1.SetOrderHeldRes, error)
	// TransitionOrder 将订单流转到目标状态。
	TransitionOrder(context.Context, *v1.TransitionOrderReq) (*v1.TransitionOrderRes, error)
	// DecideOrderAcceptance 接单或拒单。拒单必须填写原因。
	DecideOrderAcceptance(context.Context, *v1.DecideOrderAcceptanceReq) (*v1.DecideOrderAcceptanceRes, error)
	// AddOrderItems 按幂等键为订单加菜。
	AddOrderItems(context.Context, *v1.AddOrderItemsReq) (*v1.AddOrderItemsRes, error)
	// ReturnOrderItem 按幂等键退回订单中的指定菜品。
	ReturnOrderItem(context.Context, *v1.ReturnOrderItemReq) (*v1.ReturnOrderItemRes, error)
	// CheckoutTable 为桌台订单结账，可按请求决定是否立即现金收款。
	CheckoutTable(context.Context, *v1.CheckoutTableReq) (*v1.CheckoutTableRes, error)
	// QuoteOrder 按已发布菜单试算成交价，不创建订单、不收款。
	QuoteOrder(context.Context, *v1.QuoteOrderReq) (*v1.QuoteOrderRes, error)
}
