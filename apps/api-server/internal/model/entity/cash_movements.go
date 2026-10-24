// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CashMovements is the golang structure for table cash_movements.
type CashMovements struct {
	Id                   string      `json:"id"                   orm:"id"                     ` //
	TenantId             string      `json:"tenantId"             orm:"tenant_id"              ` //
	StoreId              string      `json:"storeId"              orm:"store_id"               ` //
	ShiftId              string      `json:"shiftId"              orm:"shift_id"               ` //
	SequenceNo           uint64      `json:"sequenceNo"           orm:"sequence_no"            ` //
	MovementType         string      `json:"movementType"         orm:"movement_type"          ` // opening_float, cash_sale, cash_refund, cash_in, cash_out, cash_drop, closing_adjustment
	Amount               int64       `json:"amount"               orm:"amount"                 ` // signed minimum currency units; positive adds cash, negative removes cash
	PaymentTransactionId string      `json:"paymentTransactionId" orm:"payment_transaction_id" ` //
	RefundTransactionId  string      `json:"refundTransactionId"  orm:"refund_transaction_id"  ` //
	Reason               string      `json:"reason"               orm:"reason"                 ` //
	ActorUserId          string      `json:"actorUserId"          orm:"actor_user_id"          ` //
	RequestId            string      `json:"requestId"            orm:"request_id"             ` //
	OccurredAt           *gtime.Time `json:"occurredAt"           orm:"occurred_at"            ` //
	CreatedAt            *gtime.Time `json:"createdAt"            orm:"created_at"             ` //
}
