// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserRoles is the golang structure for table user_roles.
type UserRoles struct {
	TenantId  string      `json:"tenantId"  orm:"tenant_id"  ` //
	UserId    string      `json:"userId"    orm:"user_id"    ` //
	RoleId    string      `json:"roleId"    orm:"role_id"    ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
}
