// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogUnits is the golang structure for table catalog_units.
type CatalogUnits struct {
	Id        string      `json:"id"        orm:"id"        ` //
	TenantId  string      `json:"tenantId"  orm:"tenant_id" ` //
	Code      string      `json:"code"      orm:"code"      ` //
	Name      string      `json:"name"      orm:"name"      ` //
	SortOrder int         `json:"sortOrder" orm:"sort_order"` //
	Status    uint        `json:"status"    orm:"status"    ` // 1 active, 2 disabled
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at"` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at"` //
}
