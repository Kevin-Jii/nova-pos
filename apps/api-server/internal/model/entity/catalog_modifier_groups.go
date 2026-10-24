// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogModifierGroups is the golang structure for table catalog_modifier_groups.
type CatalogModifierGroups struct {
	Id          string      `json:"id"          orm:"id"           ` //
	TenantId    string      `json:"tenantId"    orm:"tenant_id"    ` //
	Code        string      `json:"code"        orm:"code"         ` //
	Name        string      `json:"name"        orm:"name"         ` //
	MinSelect   uint        `json:"minSelect"   orm:"min_select"   ` //
	MaxSelect   uint        `json:"maxSelect"   orm:"max_select"   ` //
	AllowRepeat int         `json:"allowRepeat" orm:"allow_repeat" ` //
	SortOrder   int         `json:"sortOrder"   orm:"sort_order"   ` //
	Status      uint        `json:"status"      orm:"status"       ` //
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   ` //
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   ` //
}
