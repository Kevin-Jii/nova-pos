// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogComboOptions is the golang structure of table catalog_combo_options for DAO operations like Where/Data.
type CatalogComboOptions struct {
	g.Meta           `orm:"table:catalog_combo_options, do:true"`
	Id               any         //
	TenantId         any         //
	ComboGroupId     any         //
	SkuId            any         //
	PriceDeltaAmount any         // minimum currency unit; may be negative
	IsDefault        any         //
	SortOrder        any         //
	Status           any         //
	CreatedAt        *gtime.Time //
	UpdatedAt        *gtime.Time //
}
