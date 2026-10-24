// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogSpecGroups is the golang structure for table catalog_spec_groups.
type CatalogSpecGroups struct {
	Id            string      `json:"id"            orm:"id"             ` //
	TenantId      string      `json:"tenantId"      orm:"tenant_id"      ` //
	Code          string      `json:"code"          orm:"code"           ` //
	Name          string      `json:"name"          orm:"name"           ` //
	SelectionMode string      `json:"selectionMode" orm:"selection_mode" ` // single, multiple
	MinSelect     uint        `json:"minSelect"     orm:"min_select"     ` //
	MaxSelect     uint        `json:"maxSelect"     orm:"max_select"     ` //
	SortOrder     int         `json:"sortOrder"     orm:"sort_order"     ` //
	Status        uint        `json:"status"        orm:"status"         ` //
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"     ` //
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"     ` //
}
