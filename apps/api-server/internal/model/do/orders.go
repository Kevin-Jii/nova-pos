// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Orders is the golang structure of table orders for DAO operations like Where/Data.
type Orders struct {
	g.Meta              `orm:"table:orders, do:true"`
	Id                  any         //
	TenantId            any         //
	StoreId             any         //
	OrderNo             any         //
	OrderType           any         // dine_in, takeaway, quick_sale
	FulfillmentType     any         // dine_in, takeaway
	DiningSessionId     any         //
	MenuPublicationId   any         // immutable menu snapshot used to price the order
	Status              any         // draft, confirmed, preparing, ready, completed, canceled
	Held                any         // parked/held marker, independent from lifecycle status
	GuestCount          any         //
	SubtotalAmount      any         //
	DiscountAmount      any         //
	ServiceChargeAmount any         //
	PackagingFeeAmount  any         // 打包费，单位分
	TaxAmount           any         //
	RoundingAmount      any         // minimum currency unit; may be negative
	TotalAmount         any         //
	Note                any         //
	CreatedBy           any         //
	PlatformCreatedBy   any         //
	ConfirmedAt         *gtime.Time //
	CompletedAt         *gtime.Time //
	CanceledAt          *gtime.Time //
	CreatedAt           *gtime.Time //
	UpdatedAt           *gtime.Time //
}
