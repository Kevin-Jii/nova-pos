// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Tenants is the golang structure of table tenants for DAO operations like Where/Data.
type Tenants struct {
	g.Meta    `orm:"table:tenants, do:true"`
	Id        any         //
	Code      any         //
	Name      any         //
	Status    any         // 1 active, 2 disabled
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
