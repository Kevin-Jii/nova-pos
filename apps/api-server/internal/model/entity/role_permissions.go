// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// RolePermissions is the golang structure for table role_permissions.
type RolePermissions struct {
	TenantId     string      `json:"tenantId"     orm:"tenant_id"     ` //
	RoleId       string      `json:"roleId"       orm:"role_id"       ` //
	PermissionId string      `json:"permissionId" orm:"permission_id" ` //
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    ` //
}
