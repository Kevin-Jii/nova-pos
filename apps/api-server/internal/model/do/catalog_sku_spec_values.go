// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogSkuSpecValues is the golang structure of table catalog_sku_spec_values for DAO operations like Where/Data.
type CatalogSkuSpecValues struct {
	g.Meta      `orm:"table:catalog_sku_spec_values, do:true"`
	TenantId    any         //
	SkuId       any         //
	SpecValueId any         //
	CreatedAt   *gtime.Time //
}
