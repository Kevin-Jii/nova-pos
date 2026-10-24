// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogProductModifierGroups is the golang structure of table catalog_product_modifier_groups for DAO operations like Where/Data.
type CatalogProductModifierGroups struct {
	g.Meta          `orm:"table:catalog_product_modifier_groups, do:true"`
	TenantId        any         //
	ProductId       any         //
	ModifierGroupId any         //
	MinSelect       any         // NULL uses group default
	MaxSelect       any         // NULL uses group default
	SortOrder       any         //
	CreatedAt       *gtime.Time //
}
