// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogComboGroups is the golang structure for table catalog_combo_groups.
type CatalogComboGroups struct {
	Id        string      `json:"id"        orm:"id"         ` //
	TenantId  string      `json:"tenantId"  orm:"tenant_id"  ` //
	ComboId   string      `json:"comboId"   orm:"combo_id"   ` //
	Name      string      `json:"name"      orm:"name"       ` //
	MinSelect uint        `json:"minSelect" orm:"min_select" ` //
	MaxSelect uint        `json:"maxSelect" orm:"max_select" ` //
	SortOrder int         `json:"sortOrder" orm:"sort_order" ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
}
