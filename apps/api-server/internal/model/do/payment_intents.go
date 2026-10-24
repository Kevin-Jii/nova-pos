// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// PaymentIntents is the golang structure of table payment_intents for DAO operations like Where/Data.
type PaymentIntents struct {
	g.Meta          `orm:"table:payment_intents, do:true"`
	Id              any         //
	TenantId        any         //
	StoreId         any         //
	OrderId         any         //
	Channel         any         // phase 1 only: cash
	RequestedAmount any         //
	Status          any         // pending, succeeded, canceled
	CreatedBy       any         //
	SucceededAt     *gtime.Time //
	CanceledAt      *gtime.Time //
	CreatedAt       *gtime.Time //
	UpdatedAt       *gtime.Time //
}
