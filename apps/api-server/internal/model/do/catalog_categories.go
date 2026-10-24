// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogCategories is the golang structure of table catalog_categories for DAO operations like Where/Data.
type CatalogCategories struct {
	g.Meta      `orm:"table:catalog_categories, do:true"`
	Id          any         //
	TenantId    any         //
	ParentId    any         //
	Code        any         //
	Name        any         //
	Description any         //
	SortOrder   any         //
	Status      any         // 1 active, 2 disabled
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
}
