// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Refunds is the golang structure for table refunds.
type Refunds struct {
	Id                   string      `json:"id"                   orm:"id"                     ` //
	TenantId             string      `json:"tenantId"             orm:"tenant_id"              ` //
	StoreId              string      `json:"storeId"              orm:"store_id"               ` //
	OrderId              string      `json:"orderId"              orm:"order_id"               ` //
	PaymentTransactionId string      `json:"paymentTransactionId" orm:"payment_transaction_id" ` //
	RefundNo             string      `json:"refundNo"             orm:"refund_no"              ` //
	RequestedAmount      int64       `json:"requestedAmount"      orm:"requested_amount"       ` //
	Reason               string      `json:"reason"               orm:"reason"                 ` //
	Status               string      `json:"status"               orm:"status"                 ` // pending, approved, rejected, completed
	RequestedBy          string      `json:"requestedBy"          orm:"requested_by"           ` //
	RequestedAt          *gtime.Time `json:"requestedAt"          orm:"requested_at"           ` //
	ApprovedBy           string      `json:"approvedBy"           orm:"approved_by"            ` //
	ApprovedAt           *gtime.Time `json:"approvedAt"           orm:"approved_at"            ` //
	RejectedBy           string      `json:"rejectedBy"           orm:"rejected_by"            ` //
	RejectedAt           *gtime.Time `json:"rejectedAt"           orm:"rejected_at"            ` //
	RejectionReason      string      `json:"rejectionReason"      orm:"rejection_reason"       ` //
	CompletedAt          *gtime.Time `json:"completedAt"          orm:"completed_at"           ` //
	CreatedAt            *gtime.Time `json:"createdAt"            orm:"created_at"             ` //
	UpdatedAt            *gtime.Time `json:"updatedAt"            orm:"updated_at"             ` //
}
