// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderItems is the golang structure of table order_items for DAO operations like Where/Data.
type OrderItems struct {
	g.Meta            `orm:"table:order_items, do:true"`
	Id                any         //
	TenantId          any         //
	StoreId           any         //
	OrderId           any         //
	BatchNo           any         // incremented when dishes are added later
	LineNo            any         //
	SkuId             any         // catalog trace only; snapshots remain authoritative
	ProductCode       any         //
	ProductName       any         //
	SkuCode           any         //
	SkuName           any         //
	SpecSnapshot      any         //
	ModifierSnapshot  any         //
	ComboSnapshot     any         //
	Quantity          any         //
	UnitPriceAmount   any         //
	ModifierAmount    any         //
	ComboDeltaAmount  any         // minimum currency unit; may be negative
	DiscountAmount    any         //
	TotalAmount       any         //
	Status            any         // active, partially_returned, returned, canceled
	Note              any         //
	CreatedBy         any         //
	PlatformCreatedBy any         //
	CreatedAt         *gtime.Time //
	UpdatedAt         *gtime.Time //
}
