// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Permissions is the golang structure of table permissions for DAO operations like Where/Data.
type Permissions struct {
	g.Meta      `orm:"table:permissions, do:true"`
	Id          any         //
	Code        any         //
	Name        any         //
	Module      any         //
	Description any         //
	CreatedAt   *gtime.Time //
}
