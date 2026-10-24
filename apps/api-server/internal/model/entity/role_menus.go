// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// RoleMenus is the golang structure for table role_menus.
type RoleMenus struct {
	TenantId  string      `json:"tenantId"  orm:"tenant_id"  ` //
	RoleId    string      `json:"roleId"    orm:"role_id"    ` //
	MenuId    string      `json:"menuId"    orm:"menu_id"    ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
}
