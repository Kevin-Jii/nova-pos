// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DiningTables is the golang structure for table dining_tables.
type DiningTables struct {
	Id        string      `json:"id"        orm:"id"         ` //
	TenantId  string      `json:"tenantId"  orm:"tenant_id"  ` //
	StoreId   string      `json:"storeId"   orm:"store_id"   ` //
	AreaId    string      `json:"areaId"    orm:"area_id"    ` //
	Code      string      `json:"code"      orm:"code"       ` //
	Name      string      `json:"name"      orm:"name"       ` //
	Capacity  uint        `json:"capacity"  orm:"capacity"   ` //
	SortOrder int         `json:"sortOrder" orm:"sort_order" ` //
	Status    uint        `json:"status"    orm:"status"     ` // 1 active, 2 disabled; occupancy is derived from dining_sessions
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
}
