// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// RolePermissions is the golang structure of table role_permissions for DAO operations like Where/Data.
type RolePermissions struct {
	g.Meta       `orm:"table:role_permissions, do:true"`
	TenantId     any         //
	RoleId       any         //
	PermissionId any         //
	CreatedAt    *gtime.Time //
}
