// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// PaymentIntents is the golang structure for table payment_intents.
type PaymentIntents struct {
	Id              string      `json:"id"              orm:"id"               ` //
	TenantId        string      `json:"tenantId"        orm:"tenant_id"        ` //
	StoreId         string      `json:"storeId"         orm:"store_id"         ` //
	OrderId         string      `json:"orderId"         orm:"order_id"         ` //
	Channel         string      `json:"channel"         orm:"channel"          ` // cash, wechat_jsapi
	RequestedAmount int64       `json:"requestedAmount" orm:"requested_amount" ` //
	Status          string      `json:"status"          orm:"status"           ` // pending, succeeded, canceled
	CreatedBy       string      `json:"createdBy"       orm:"created_by"       ` //
	SucceededAt     *gtime.Time `json:"succeededAt"     orm:"succeeded_at"     ` //
	CanceledAt      *gtime.Time `json:"canceledAt"      orm:"canceled_at"      ` //
	CreatedAt       *gtime.Time `json:"createdAt"       orm:"created_at"       ` //
	UpdatedAt       *gtime.Time `json:"updatedAt"       orm:"updated_at"       ` //
}
