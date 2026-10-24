// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Roles is the golang structure for table roles.
type Roles struct {
	Id        string      `json:"id"        orm:"id"         ` //
	TenantId  string      `json:"tenantId"  orm:"tenant_id"  ` //
	Code      string      `json:"code"      orm:"code"       ` //
	Name      string      `json:"name"      orm:"name"       ` //
	DataScope string      `json:"dataScope" orm:"data_scope" ` // self, assigned_stores, tenant
	BuiltIn   int         `json:"builtIn"   orm:"built_in"   ` //
	Status    uint        `json:"status"    orm:"status"     ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
}
