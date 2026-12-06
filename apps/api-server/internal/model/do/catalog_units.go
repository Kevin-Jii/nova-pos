// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogUnits is the golang structure of table catalog_units for DAO operations like Where/Data.
type CatalogUnits struct {
	g.Meta    `orm:"table:catalog_units, do:true"`
	Id        any         //
	TenantId  any         //
	Code      any         //
	Name      any         //
	SortOrder any         //
	Status    any         // 1 active, 2 disabled
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
