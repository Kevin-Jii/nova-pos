package v1

import (
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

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

type CreateOrderReq struct {
	TenantID       string `json:"tenantId" in:"path" v:"required|length:26,26"`
	g.Meta         `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/orders" tags:"平台订单管理" method:"post" summary:"跨租户创建订单" security:"Bearer"`
	StoreID        string            `json:"storeId" in:"path" v:"required|length:1,26"`
	IdempotencyKey string            `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
	OrderType      string            `json:"orderType" v:"required|in:dine_in,takeaway,quick_sale"`
	SessionID      string            `json:"sessionId" v:"length:0,26"`
	PublicationID  string            `json:"publicationId" v:"required|length:1,26"`
	GuestCount     uint              `json:"guestCount" v:"required|min:1|max:65535"`
	Note           string            `json:"note" v:"length:0,1000"`
	Items          []CreateOrderItem `json:"items" v:"required|min-length:1"`
}
type CreateOrderRes model.OrderCreateResult

type SetOrderHeldReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/orders/{orderId}/held" tags:"平台订单管理" method:"patch" summary:"跨租户挂起或恢复草稿订单" security:"Bearer"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID  string `json:"orderId" in:"path" v:"required|length:1,26"`
	Held     *bool  `json:"held" v:"required"`
}
type SetOrderHeldRes model.OrderHeldResult

type TransitionOrderReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/orders/{orderId}/status" tags:"平台订单管理" method:"patch" summary:"跨租户变更订单状态" security:"Bearer"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID  string `json:"orderId" in:"path" v:"required|length:1,26"`
	Status   string `json:"status" v:"required|in:confirmed,preparing,ready,completed,canceled"`
}
type TransitionOrderRes model.OrderTransitionResult

type AddOrderItemsReq struct {
	TenantID       string `json:"tenantId" in:"path" v:"required|length:26,26"`
	g.Meta         `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/orders/{orderId}/items" tags:"平台订单管理" method:"post" summary:"跨租户向订单添加商品" security:"Bearer"`
	StoreID        string            `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID        string            `json:"orderId" in:"path" v:"required|length:1,26"`
	IdempotencyKey string            `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
	Items          []CreateOrderItem `json:"items" v:"required|min-length:1"`
}
type AddOrderItemsRes model.OrderAddItemsResult

type ReturnOrderItemReq struct {
	TenantID       string `json:"tenantId" in:"path" v:"required|length:26,26"`
	g.Meta         `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/orders/{orderId}/items/{itemId}/returns" tags:"平台订单管理" method:"post" summary:"跨租户退回订单商品数量" security:"Bearer"`
	StoreID        string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID        string `json:"orderId" in:"path" v:"required|length:1,26"`
	ItemID         string `json:"itemId" in:"path" v:"required|length:1,26"`
	IdempotencyKey string `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
	Quantity       uint   `json:"quantity" v:"required|min:1"`
	Reason         string `json:"reason" v:"required|length:1,500"`
}
type ReturnOrderItemRes model.OrderReturnItemResult
