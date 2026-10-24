// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Tenants is the golang structure for table tenants.
type Tenants struct {
	Id        string      `json:"id"        orm:"id"         ` //
	Code      string      `json:"code"      orm:"code"       ` //
	Name      string      `json:"name"      orm:"name"       ` //
	Status    uint        `json:"status"    orm:"status"     ` // 1 active, 2 disabled
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
}
