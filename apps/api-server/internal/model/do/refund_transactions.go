// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// RefundTransactions is the golang structure of table refund_transactions for DAO operations like Where/Data.
type RefundTransactions struct {
	g.Meta               `orm:"table:refund_transactions, do:true"`
	Id                   any         //
	TenantId             any         //
	StoreId              any         //
	RefundId             any         //
	PaymentTransactionId any         //
	ShiftId              any         //
	TransactionNo        any         //
	Channel              any         // phase 1 only: cash
	Amount               any         //
	Status               any         // succeeded, failed
	HandledBy            any         //
	ProcessedAt          *gtime.Time //
	FailureReason        any         //
	CreatedAt            *gtime.Time //
}
