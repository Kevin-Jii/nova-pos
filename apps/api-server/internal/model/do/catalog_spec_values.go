// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogSpecValues is the golang structure of table catalog_spec_values for DAO operations like Where/Data.
type CatalogSpecValues struct {
	g.Meta      `orm:"table:catalog_spec_values, do:true"`
	Id          any         //
	TenantId    any         //
	SpecGroupId any         //
	Code        any         //
	Name        any         //
	SortOrder   any         //
	Status      any         //
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
}
