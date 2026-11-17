// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderItemReturns is the golang structure for table order_item_returns.
type OrderItemReturns struct {
	Id                 string      `json:"id"           orm:"id"            `              //
	TenantId           string      `json:"tenantId"     orm:"tenant_id"     `              //
	StoreId            string      `json:"storeId"      orm:"store_id"      `              //
	OrderId            string      `json:"orderId"      orm:"order_id"      `              //
	OrderItemId        string      `json:"orderItemId"  orm:"order_item_id" `              //
	Quantity           uint        `json:"quantity"     orm:"quantity"      `              //
	ReturnAmount       int64       `json:"returnAmount" orm:"return_amount" `              // minimum currency unit; a dish return fact, not a payment refund
	Reason             string      `json:"reason"       orm:"reason"        `              //
	ReturnedBy         string      `json:"returnedBy"        orm:"returned_by"          `  //
	PlatformReturnedBy string      `json:"platformReturnedBy" orm:"platform_returned_by" ` //
	ReturnedAt         *gtime.Time `json:"returnedAt"   orm:"returned_at"   `              //
	CreatedAt          *gtime.Time `json:"createdAt"    orm:"created_at"    `              //
}
