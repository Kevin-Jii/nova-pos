// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DiningSessions is the golang structure for table dining_sessions.
type DiningSessions struct {
	Id            string      `json:"id"            orm:"id"              ` //
	TenantId      string      `json:"tenantId"      orm:"tenant_id"       ` //
	StoreId       string      `json:"storeId"       orm:"store_id"        ` //
	TableId       string      `json:"tableId"       orm:"table_id"        ` //
	GuestCount    uint        `json:"guestCount"    orm:"guest_count"     ` //
	Status        string      `json:"status"        orm:"status"          ` // open, closed, canceled
	ActiveTableId string      `json:"activeTableId" orm:"active_table_id" ` //
	OpenedBy      string      `json:"openedBy"      orm:"opened_by"       ` //
	OpenedAt      *gtime.Time `json:"openedAt"      orm:"opened_at"       ` //
	ClosedBy      string      `json:"closedBy"      orm:"closed_by"       ` //
	ClosedAt      *gtime.Time `json:"closedAt"      orm:"closed_at"       ` //
	Note          string      `json:"note"          orm:"note"            ` //
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"      ` //
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"      ` //
}
