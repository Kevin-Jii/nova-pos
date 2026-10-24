// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// PaymentTransactions is the golang structure of table payment_transactions for DAO operations like Where/Data.
type PaymentTransactions struct {
	g.Meta           `orm:"table:payment_transactions, do:true"`
	Id               any         //
	TenantId         any         //
	StoreId          any         //
	OrderId          any         //
	PaymentIntentId  any         //
	PaymentAttemptId any         //
	ShiftId          any         //
	TransactionNo    any         //
	Channel          any         // phase 1 only: cash
	Amount           any         //
	ReceivedAmount   any         //
	ChangeAmount     any         //
	Status           any         // succeeded, voided
	CashierUserId    any         //
	PaidAt           *gtime.Time //
	VoidedAt         *gtime.Time //
	CreatedAt        *gtime.Time //
}
