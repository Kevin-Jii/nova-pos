// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Refunds is the golang structure of table refunds for DAO operations like Where/Data.
type Refunds struct {
	g.Meta               `orm:"table:refunds, do:true"`
	Id                   any         //
	TenantId             any         //
	StoreId              any         //
	OrderId              any         //
	PaymentTransactionId any         //
	RefundNo             any         //
	RequestedAmount      any         //
	Reason               any         //
	Status               any         // pending, approved, rejected, completed
	RequestedBy          any         //
	RequestedAt          *gtime.Time //
	ApprovedBy           any         //
	ApprovedAt           *gtime.Time //
	RejectedBy           any         //
	RejectedAt           *gtime.Time //
	RejectionReason      any         //
	CompletedAt          *gtime.Time //
	CreatedAt            *gtime.Time //
	UpdatedAt            *gtime.Time //
}
