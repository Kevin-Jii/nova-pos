package order

import (
	"context"

	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

// CreatePublicOrderReq 是顾客扫码下单请求：免登录，桌码 qrToken 即凭证；
// 控制器先按 token 校验路径租户/门店与请求体桌台的一致性后才进入下单。
// 金额不由请求提供，一律按门店最新已发布菜单在服务端定价。
type CreatePublicOrderReq struct {
	g.Meta         `path:"/public/tenants/{tenantId}/stores/{storeId}/orders" tags:"公开点餐" method:"post" summary:"顾客扫码下单"`
	TenantID       string                  `json:"tenantId" in:"path" v:"required|length:1,26"`
	StoreID        string                  `json:"storeId" in:"path" v:"required|length:1,26"`
	IdempotencyKey string                  `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
	TableID        string                  `json:"tableId" v:"required|length:1,26"`
	QRToken        string                  `json:"qrToken" v:"required|length:1,64"`
	GuestCount     uint                    `json:"guestCount" v:"required|min:1|max:65535"`
	Remark         string                  `json:"remark" v:"length:0,1000"`
	PayNow         bool                    `json:"payNow" dc:"提交并支付：支付成功后才打印菜品单，取消支付不打"`
	Items          []CreatePublicOrderItem `json:"items" v:"required|min-length:1"`
}

// CreatePublicOrderItem 是顾客下单行：productId 仅作归属校验，定价按 skuId；
// modifierItemIds 是顾客选中的加料项 ID 平铺列表，分组归属由服务端按快照还原。
type CreatePublicOrderItem struct {
	ProductID       string   `json:"productId" v:"length:0,26"`
	SKUID           string   `json:"skuId" v:"required|length:1,26"`
	Qty             uint     `json:"qty" v:"required|min:1|max:999"`
	ModifierItemIDs []string `json:"modifierItemIds"`
}

type CreatePublicOrderRes model.PublicOrder

// GetPublicOrderReq 是顾客订单查询：免登录，凭 X-Table-Token 头（桌码 token）
// 校验订单归属该桌台，路径租户/门店必须与 token 解析结果一致。
type GetPublicOrderReq struct {
	g.Meta     `path:"/public/tenants/{tenantId}/stores/{storeId}/orders/{orderId}" tags:"公开点餐" method:"get" summary:"顾客查询订单"`
	TenantID   string `json:"tenantId" in:"path" v:"required|length:1,26"`
	StoreID    string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID    string `json:"orderId" in:"path" v:"required|length:1,26"`
	TableToken string `json:"X-Table-Token" in:"header" v:"required|length:1,64"`
}

type GetPublicOrderRes model.PublicOrder

// PrintPublicReceiptReq 是顾客按需打印结账小票：免登录，凭 X-Table-Token
// 校验订单归属该桌台且已结清后，打到前台打印机。
type PrintPublicReceiptReq struct {
	g.Meta     `path:"/public/tenants/{tenantId}/stores/{storeId}/orders/{orderId}/print-receipt" tags:"公开点餐" method:"post" summary:"顾客按需打印结账小票"`
	TenantID   string `json:"tenantId" in:"path" v:"required|length:1,26"`
	StoreID    string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID    string `json:"orderId" in:"path" v:"required|length:1,26"`
	TableToken string `json:"X-Table-Token" in:"header" v:"required|length:1,64"`
}

type PrintPublicReceiptRes struct{}

type IOrderPublicV1 interface {
	// CreatePublicOrder 顾客扫码下单（服务端定价、幂等落单）。
	CreatePublicOrder(context.Context, *CreatePublicOrderReq) (*CreatePublicOrderRes, error)
	// GetPublicOrder 顾客凭桌码查询订单详情。
	GetPublicOrder(context.Context, *GetPublicOrderReq) (*GetPublicOrderRes, error)
	// PrintPublicReceipt 顾客凭桌码按需打印结账小票。
	PrintPublicReceipt(context.Context, *PrintPublicReceiptReq) (*PrintPublicReceiptRes, error)
}
