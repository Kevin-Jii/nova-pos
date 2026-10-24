// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Shifts is the golang structure for table shifts.
type Shifts struct {
	Id                 string      `json:"id"                 orm:"id"                   ` //
	TenantId           string      `json:"tenantId"           orm:"tenant_id"            ` //
	StoreId            string      `json:"storeId"            orm:"store_id"             ` //
	DrawerId           string      `json:"drawerId"           orm:"drawer_id"            ` //
	ShiftNo            string      `json:"shiftNo"            orm:"shift_no"             ` //
	Status             string      `json:"status"             orm:"status"               ` // open, closed
	ActiveDrawerId     string      `json:"activeDrawerId"     orm:"active_drawer_id"     ` //
	OpenedBy           string      `json:"openedBy"           orm:"opened_by"            ` //
	OpenedAt           *gtime.Time `json:"openedAt"           orm:"opened_at"            ` //
	OpeningFloatAmount int64       `json:"openingFloatAmount" orm:"opening_float_amount" ` //
	ClosedBy           string      `json:"closedBy"           orm:"closed_by"            ` //
	ClosedAt           *gtime.Time `json:"closedAt"           orm:"closed_at"            ` //
	ExpectedCashAmount int64       `json:"expectedCashAmount" orm:"expected_cash_amount" ` //
	ActualCashAmount   int64       `json:"actualCashAmount"   orm:"actual_cash_amount"   ` //
	VarianceAmount     int64       `json:"varianceAmount"     orm:"variance_amount"      ` //
	Note               string      `json:"note"               orm:"note"                 ` //
	CreatedAt          *gtime.Time `json:"createdAt"          orm:"created_at"           ` //
	UpdatedAt          *gtime.Time `json:"updatedAt"          orm:"updated_at"           ` //
}
