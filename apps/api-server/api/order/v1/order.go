package v1

import (
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

type CreateOrderReq struct {
	g.Meta         `path:"/api/v1/stores/{storeId}/orders" tags:"Orders" method:"post" summary:"Create an order" security:"Bearer"`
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

type SetOrderHeldReq struct {
	g.Meta  `path:"/api/v1/stores/{storeId}/orders/{orderId}/held" tags:"Orders" method:"patch" summary:"Hold or resume a draft order" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID string `json:"orderId" in:"path" v:"required|length:1,26"`
	Held    *bool  `json:"held" v:"required"`
}

type SetOrderHeldRes model.OrderHeldResult

type TransitionOrderReq struct {
	g.Meta  `path:"/api/v1/stores/{storeId}/orders/{orderId}/status" tags:"Orders" method:"patch" summary:"Transition an order status" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID string `json:"orderId" in:"path" v:"required|length:1,26"`
	Status  string `json:"status" v:"required|in:confirmed,preparing,ready,completed,canceled"`
}

type TransitionOrderRes model.OrderTransitionResult

type AddOrderItemsReq struct {
	g.Meta         `path:"/api/v1/stores/{storeId}/orders/{orderId}/items" tags:"Orders" method:"post" summary:"Add items to an order" security:"Bearer"`
	StoreID        string            `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID        string            `json:"orderId" in:"path" v:"required|length:1,26"`
	IdempotencyKey string            `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
	Items          []CreateOrderItem `json:"items" v:"required|min-length:1"`
}

type AddOrderItemsRes model.OrderAddItemsResult

type ReturnOrderItemReq struct {
	g.Meta         `path:"/api/v1/stores/{storeId}/orders/{orderId}/items/{itemId}/returns" tags:"Orders" method:"post" summary:"Return an order item quantity" security:"Bearer"`
	StoreID        string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID        string `json:"orderId" in:"path" v:"required|length:1,26"`
	ItemID         string `json:"itemId" in:"path" v:"required|length:1,26"`
	IdempotencyKey string `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
	Quantity       uint   `json:"quantity" v:"required|min:1"`
	Reason         string `json:"reason" v:"required|length:1,500"`
}

type ReturnOrderItemRes model.OrderReturnItemResult
