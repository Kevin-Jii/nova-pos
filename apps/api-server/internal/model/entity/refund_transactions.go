// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// RefundTransactions is the golang structure for table refund_transactions.
type RefundTransactions struct {
	Id                   string      `json:"id"                   orm:"id"                     ` //
	TenantId             string      `json:"tenantId"             orm:"tenant_id"              ` //
	StoreId              string      `json:"storeId"              orm:"store_id"               ` //
	RefundId             string      `json:"refundId"             orm:"refund_id"              ` //
	PaymentTransactionId string      `json:"paymentTransactionId" orm:"payment_transaction_id" ` //
	ShiftId              string      `json:"shiftId"              orm:"shift_id"               ` //
	TransactionNo        string      `json:"transactionNo"        orm:"transaction_no"         ` //
	Channel              string      `json:"channel"              orm:"channel"                ` // phase 1 only: cash
	Amount               int64       `json:"amount"               orm:"amount"                 ` //
	Status               string      `json:"status"               orm:"status"                 ` // succeeded, failed
	HandledBy            string      `json:"handledBy"            orm:"handled_by"             ` //
	ProcessedAt          *gtime.Time `json:"processedAt"          orm:"processed_at"           ` //
	FailureReason        string      `json:"failureReason"        orm:"failure_reason"         ` //
	CreatedAt            *gtime.Time `json:"createdAt"            orm:"created_at"             ` //
}
