// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogSpecGroups is the golang structure of table catalog_spec_groups for DAO operations like Where/Data.
type CatalogSpecGroups struct {
	g.Meta        `orm:"table:catalog_spec_groups, do:true"`
	Id            any         //
	TenantId      any         //
	Code          any         //
	Name          any         //
	SelectionMode any         // single, multiple
	MinSelect     any         //
	MaxSelect     any         //
	SortOrder     any         //
	Status        any         //
	CreatedAt     *gtime.Time //
	UpdatedAt     *gtime.Time //
}
