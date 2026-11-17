// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderItemReturns is the golang structure of table order_item_returns for DAO operations like Where/Data.
type OrderItemReturns struct {
	g.Meta             `orm:"table:order_item_returns, do:true"`
	Id                 any         //
	TenantId           any         //
	StoreId            any         //
	OrderId            any         //
	OrderItemId        any         //
	Quantity           any         //
	ReturnAmount       any         // minimum currency unit; a dish return fact, not a payment refund
	Reason             any         //
	ReturnedBy         any         //
	PlatformReturnedBy any         //
	ReturnedAt         *gtime.Time //
	CreatedAt          *gtime.Time //
}
