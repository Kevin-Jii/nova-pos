// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CashMovements is the golang structure of table cash_movements for DAO operations like Where/Data.
type CashMovements struct {
	g.Meta               `orm:"table:cash_movements, do:true"`
	Id                   any         //
	TenantId             any         //
	StoreId              any         //
	ShiftId              any         //
	SequenceNo           any         //
	MovementType         any         // opening_float, cash_sale, cash_refund, cash_in, cash_out, cash_drop, closing_adjustment
	Amount               any         // signed minimum currency units; positive adds cash, negative removes cash
	PaymentTransactionId any         //
	RefundTransactionId  any         //
	Reason               any         //
	ActorUserId          any         //
	RequestId            any         //
	OccurredAt           *gtime.Time //
	CreatedAt            *gtime.Time //
}
