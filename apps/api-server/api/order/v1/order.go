package v1

import (
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

type CreateOrderReq struct {
	g.Meta         `path:"/stores/{storeId}/orders" tags:"订单管理" method:"post" summary:"创建订单" security:"Bearer"`
	StoreID        string            `json:"storeId" in:"path" v:"required|length:1,26"`
	IdempotencyKey string            `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
	OrderType      string            `json:"orderType" v:"required|in:dine_in,takeaway,quick_sale"`
	SessionID      string            `json:"sessionId" v:"length:0,26"`
	PublicationID  string            `json:"publicationId" v:"required|length:1,26"`
	GuestCount     uint              `json:"guestCount" v:"required|min:1|max:65535"`
	Note           string            `json:"note" v:"length:0,1000"`
	Items          []CreateOrderItem `json:"items" v:"required|min-length:1"`
}

type CreateOrderItem struct {
	SKUID     string              `json:"skuId" v:"required|length:1,26"`
	Quantity  uint                `json:"quantity" v:"required|min:1"`
	Note      string              `json:"note" v:"length:0,500"`
	Modifiers []ModifierSelection `json:"modifiers"`
	Combo     []ComboSelection    `json:"combo"`
}

type ModifierSelection struct {
	GroupID    string `json:"groupId" v:"required|length:1,26"`
	ModifierID string `json:"modifierId" v:"required|length:1,26"`
	Quantity   uint   `json:"quantity" v:"required|min:1"`
}

type ComboSelection struct {
	GroupID  string `json:"groupId" v:"required|length:1,26"`
	OptionID string `json:"optionId" v:"required|length:1,26"`
	Quantity uint   `json:"quantity" v:"required|min:1"`
}

type CreateOrderRes model.OrderCreateResult

type GetOrderReq struct {
	g.Meta  `path:"/stores/{storeId}/orders/{orderId}" tags:"订单管理" method:"get" summary:"查看订单" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID string `json:"orderId" in:"path" v:"required|length:1,26"`
}

type GetOrderRes model.OrderDetail

type ListOrdersReq struct {
	g.Meta      `path:"/stores/{storeId}/orders" tags:"订单管理" method:"get" summary:"分页查询历史订单" security:"Bearer"`
	StoreID     string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderNo     string `json:"orderNo" in:"query" v:"length:0,64"`
	CreatedFrom string `json:"createdFrom" in:"query" v:"length:0,40"`
	CreatedTo   string `json:"createdTo" in:"query" v:"length:0,40"`
	BusinessDay string `json:"businessDay" in:"query" v:"length:0,10"`
	Status      string `json:"status" in:"query" v:"length:0,16"`
	Payment     string `json:"payment" in:"query" v:"length:0,16"`
	CashierID   string `json:"cashierId" in:"query" v:"length:0,26"`
	TableID     string `json:"tableId" in:"query" v:"length:0,26"`
	SessionID   string `json:"sessionId" in:"query" v:"length:0,26"`
	Source      string `json:"source" in:"query" v:"length:0,32"`
	Acceptance  string `json:"acceptance" in:"query" v:"length:0,16"`
	Incomplete  bool   `json:"incomplete" in:"query"`
	Held        string `json:"held" in:"query" v:"in:,true,false,1,0"`
	Page        int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize    int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}

type ListOrdersRes model.OrderPage

type ListHeldOrdersReq struct {
	g.Meta  `path:"/stores/{storeId}/orders/held" tags:"订单管理" method:"get" summary:"查询当前挂单" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
}

type ListHeldOrdersRes model.HeldOrderList

type SetOrderHeldReq struct {
	g.Meta  `path:"/stores/{storeId}/orders/{orderId}/held" tags:"订单管理" method:"patch" summary:"挂起或恢复草稿订单" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID string `json:"orderId" in:"path" v:"required|length:1,26"`
	Held    *bool  `json:"held" v:"required"`
}

type SetOrderHeldRes model.OrderHeldResult

type TransitionOrderReq struct {
	g.Meta  `path:"/stores/{storeId}/orders/{orderId}/status" tags:"订单管理" method:"patch" summary:"变更订单状态" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID string `json:"orderId" in:"path" v:"required|length:1,26"`
	Status  string `json:"status" v:"required|in:confirmed,preparing,ready,completed,canceled"`
}

type TransitionOrderRes model.OrderTransitionResult

// DecideOrderAcceptanceReq 是收银员接单或拒单。拒单必须带原因。幂等键与支付幂等键分开。
type DecideOrderAcceptanceReq struct {
	g.Meta         `path:"/stores/{storeId}/orders/{orderId}/acceptance" tags:"订单管理" method:"post" summary:"接单或拒单" security:"Bearer"`
	StoreID        string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID        string `json:"orderId" in:"path" v:"required|length:1,26"`
	IdempotencyKey string `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
	Decision       string `json:"decision" v:"required|in:accept,reject"`
	Reason         string `json:"reason" v:"length:0,500"`
}

type DecideOrderAcceptanceRes model.OrderAcceptanceResult

type AddOrderItemsReq struct {
	g.Meta         `path:"/stores/{storeId}/orders/{orderId}/items" tags:"订单管理" method:"post" summary:"向订单添加商品" security:"Bearer"`
	StoreID        string            `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID        string            `json:"orderId" in:"path" v:"required|length:1,26"`
	IdempotencyKey string            `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
	Items          []CreateOrderItem `json:"items" v:"required|min-length:1"`
}

type AddOrderItemsRes model.OrderAddItemsResult

type ReturnOrderItemReq struct {
	g.Meta         `path:"/stores/{storeId}/orders/{orderId}/items/{itemId}/returns" tags:"订单管理" method:"post" summary:"退回订单商品数量" security:"Bearer"`
	StoreID        string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID        string `json:"orderId" in:"path" v:"required|length:1,26"`
	ItemID         string `json:"itemId" in:"path" v:"required|length:1,26"`
	IdempotencyKey string `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
	Quantity       uint   `json:"quantity" v:"required|min:1"`
	Reason         string `json:"reason" v:"required|length:1,500"`
}

type ReturnOrderItemRes model.OrderReturnItemResult

type CheckoutTableReq struct {
	g.Meta         `path:"/stores/{storeId}/orders/checkout" tags:"订单管理" method:"post" summary:"桌台一次下单并结账" security:"Bearer"`
	StoreID        string            `json:"storeId" in:"path" v:"required|length:1,26"`
	IdempotencyKey string            `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
	OrderType      string            `json:"orderType" v:"required|in:dine_in,takeaway"`
	SessionID      string            `json:"sessionId" v:"required|length:1,26"`
	PublicationID  string            `json:"publicationId" v:"length:0,26"`
	GuestCount     uint              `json:"guestCount" v:"required|min:1|max:65535"`
	Note           string            `json:"note" v:"length:0,1000"`
	Items          []CreateOrderItem `json:"items"`
	ActiveOrderID  string            `json:"activeOrderId" v:"length:0,26"`
	ShiftID        string            `json:"shiftId" v:"length:0,26"`
	ReceivedAmount int64             `json:"receivedAmount"`
	Pay            bool              `json:"pay"`
}

type CheckoutTableRes model.TableCheckoutResult

type QuoteOrderReq struct {
	g.Meta        `path:"/stores/{storeId}/orders/quote" tags:"订单管理" method:"post" summary:"按已发布菜单试算成交价" security:"Bearer"`
	StoreID       string            `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderType     string            `json:"orderType" v:"length:0,32"`
	PublicationID string            `json:"publicationId" v:"length:0,26"`
	OrderID       string            `json:"orderId" v:"length:0,26"`
	Items         []CreateOrderItem `json:"items" v:"required|min-length:1"`
}

type QuoteOrderRes model.OrderQuote
