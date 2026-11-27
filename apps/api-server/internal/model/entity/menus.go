// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Menus is the golang structure for table menus.
type Menus struct {
	Id             string      `json:"id"             orm:"id"              ` //
	ParentId       string      `json:"parentId"       orm:"parent_id"       ` //
	Code           string      `json:"code"           orm:"code"            ` //
	Name           string      `json:"name"           orm:"name"            ` //
	Route          string      `json:"route"          orm:"route"           ` //
	Icon           string      `json:"icon"           orm:"icon"            ` //
	PermissionCode string      `json:"permissionCode" orm:"permission_code" ` //
	MenuType       string      `json:"menuType"       orm:"menu_type"       ` // directory, page, action
	SortOrder      int         `json:"sortOrder"      orm:"sort_order"      ` //
	Visible        int         `json:"visible"        orm:"visible"         ` //
	Audience       string      `json:"audience"       orm:"audience"        ` // platform, tenant, all
	CreatedAt      *gtime.Time `json:"createdAt"      orm:"created_at"      ` //
	UpdatedAt      *gtime.Time `json:"updatedAt"      orm:"updated_at"      ` //
}
