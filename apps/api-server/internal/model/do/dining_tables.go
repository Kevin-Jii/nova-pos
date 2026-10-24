// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DiningTables is the golang structure of table dining_tables for DAO operations like Where/Data.
type DiningTables struct {
	g.Meta    `orm:"table:dining_tables, do:true"`
	Id        any         //
	TenantId  any         //
	StoreId   any         //
	AreaId    any         //
	Code      any         //
	Name      any         //
	Capacity  any         //
	SortOrder any         //
	Status    any         // 1 active, 2 disabled; occupancy is derived from dining_sessions
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
