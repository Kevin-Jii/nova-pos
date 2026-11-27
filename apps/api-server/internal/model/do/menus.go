// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Menus is the golang structure of table menus for DAO operations like Where/Data.
type Menus struct {
	g.Meta         `orm:"table:menus, do:true"`
	Id             any         //
	ParentId       any         //
	Code           any         //
	Name           any         //
	Route          any         //
	Icon           any         //
	PermissionCode any         //
	MenuType       any         // directory, page, action
	SortOrder      any         //
	Visible        any         //
	Audience       any         // platform, tenant, all
	CreatedAt      *gtime.Time //
	UpdatedAt      *gtime.Time //
}
