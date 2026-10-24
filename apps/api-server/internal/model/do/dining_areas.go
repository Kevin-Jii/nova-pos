// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DiningAreas is the golang structure of table dining_areas for DAO operations like Where/Data.
type DiningAreas struct {
	g.Meta    `orm:"table:dining_areas, do:true"`
	Id        any         //
	TenantId  any         //
	StoreId   any         //
	Code      any         //
	Name      any         //
	SortOrder any         //
	Status    any         // 1 active, 2 disabled
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
