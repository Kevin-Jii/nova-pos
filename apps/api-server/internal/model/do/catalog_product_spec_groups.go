// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogProductSpecGroups is the golang structure of table catalog_product_spec_groups for DAO operations like Where/Data.
type CatalogProductSpecGroups struct {
	g.Meta      `orm:"table:catalog_product_spec_groups, do:true"`
	TenantId    any         //
	ProductId   any         //
	SpecGroupId any         //
	SortOrder   any         //
	CreatedAt   *gtime.Time //
}
