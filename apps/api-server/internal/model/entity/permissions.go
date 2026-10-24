// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Permissions is the golang structure for table permissions.
type Permissions struct {
	Id          string      `json:"id"          orm:"id"          ` //
	Code        string      `json:"code"        orm:"code"        ` //
	Name        string      `json:"name"        orm:"name"        ` //
	Module      string      `json:"module"      orm:"module"      ` //
	Description string      `json:"description" orm:"description" ` //
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"  ` //
}
