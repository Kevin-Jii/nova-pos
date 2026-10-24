// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Users is the golang structure for table users.
type Users struct {
	Id           string      `json:"id"           orm:"id"            ` //
	TenantId     string      `json:"tenantId"     orm:"tenant_id"     ` //
	Username     string      `json:"username"     orm:"username"      ` //
	DisplayName  string      `json:"displayName"  orm:"display_name"  ` //
	Phone        string      `json:"phone"        orm:"phone"         ` //
	PasswordHash string      `json:"passwordHash" orm:"password_hash" ` //
	Status       uint        `json:"status"       orm:"status"        ` //
	TokenVersion uint        `json:"tokenVersion" orm:"token_version" ` //
	LastLoginAt  *gtime.Time `json:"lastLoginAt"  orm:"last_login_at" ` //
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    ` //
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"    ` //
}
