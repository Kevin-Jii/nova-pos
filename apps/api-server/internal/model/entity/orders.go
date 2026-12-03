// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Orders is the golang structure for table orders.
type Orders struct {
	Id                  string      `json:"id"                  orm:"id"                    ` //
	TenantId            string      `json:"tenantId"            orm:"tenant_id"             ` //
	StoreId             string      `json:"storeId"             orm:"store_id"              ` //
	OrderNo             string      `json:"orderNo"             orm:"order_no"              ` //
	OrderType           string      `json:"orderType"           orm:"order_type"            ` // dine_in, takeaway, quick_sale
	FulfillmentType     string      `json:"fulfillmentType"     orm:"fulfillment_type"      ` // dine_in, takeaway
	DiningSessionId     string      `json:"diningSessionId"     orm:"dining_session_id"     ` //
	MenuPublicationId   string      `json:"menuPublicationId"   orm:"menu_publication_id"   ` // immutable menu snapshot used to price the order
	Status              string      `json:"status"              orm:"status"                ` // draft, confirmed, preparing, ready, completed, canceled
	Held                int         `json:"held"                orm:"held"                  ` // parked/held marker, independent from lifecycle status
	GuestCount          uint        `json:"guestCount"          orm:"guest_count"           ` //
	SubtotalAmount      int64       `json:"subtotalAmount"      orm:"subtotal_amount"       ` //
	DiscountAmount      int64       `json:"discountAmount"      orm:"discount_amount"       ` //
	ServiceChargeAmount int64       `json:"serviceChargeAmount" orm:"service_charge_amount" ` //
	PackagingFeeAmount  int64       `json:"packagingFeeAmount"  orm:"packaging_fee_amount"  ` // 打包费，单位分
	TaxAmount           int64       `json:"taxAmount"           orm:"tax_amount"            ` //
	RoundingAmount      int64       `json:"roundingAmount"      orm:"rounding_amount"       ` // minimum currency unit; may be negative
	TotalAmount         int64       `json:"totalAmount"         orm:"total_amount"          ` //
	Note                string      `json:"note"                orm:"note"                  ` //
	CreatedBy           string      `json:"createdBy"           orm:"created_by"            ` //
	PlatformCreatedBy   string      `json:"platformCreatedBy"   orm:"platform_created_by"   ` //
	ConfirmedAt         *gtime.Time `json:"confirmedAt"         orm:"confirmed_at"          ` //
	CompletedAt         *gtime.Time `json:"completedAt"         orm:"completed_at"          ` //
	CanceledAt          *gtime.Time `json:"canceledAt"          orm:"canceled_at"           ` //
	CreatedAt           *gtime.Time `json:"createdAt"           orm:"created_at"            ` //
	UpdatedAt           *gtime.Time `json:"updatedAt"           orm:"updated_at"            ` //
}
