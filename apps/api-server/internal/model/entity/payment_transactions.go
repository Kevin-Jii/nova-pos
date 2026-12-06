// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// PaymentTransactions is the golang structure for table payment_transactions.
type PaymentTransactions struct {
	Id               string      `json:"id"               orm:"id"                 ` //
	TenantId         string      `json:"tenantId"         orm:"tenant_id"          ` //
	StoreId          string      `json:"storeId"          orm:"store_id"           ` //
	OrderId          string      `json:"orderId"          orm:"order_id"           ` //
	PaymentIntentId  string      `json:"paymentIntentId"  orm:"payment_intent_id"  ` //
	PaymentAttemptId string      `json:"paymentAttemptId" orm:"payment_attempt_id" ` //
	ShiftId          string      `json:"shiftId"          orm:"shift_id"           ` //
	TransactionNo    string      `json:"transactionNo"    orm:"transaction_no"     ` //
	Channel          string      `json:"channel"          orm:"channel"            ` // cash, wechat_jsapi
	Amount           int64       `json:"amount"           orm:"amount"             ` //
	ReceivedAmount   int64       `json:"receivedAmount"   orm:"received_amount"    ` //
	ChangeAmount     int64       `json:"changeAmount"     orm:"change_amount"      ` //
	Status           string      `json:"status"           orm:"status"             ` // succeeded, voided
	CashierUserId    string      `json:"cashierUserId"    orm:"cashier_user_id"    ` //
	PaidAt           *gtime.Time `json:"paidAt"           orm:"paid_at"            ` //
	VoidedAt         *gtime.Time `json:"voidedAt"         orm:"voided_at"          ` //
	CreatedAt        *gtime.Time `json:"createdAt"        orm:"created_at"         ` //
}
