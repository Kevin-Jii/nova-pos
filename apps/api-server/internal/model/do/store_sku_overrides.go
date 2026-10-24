// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreSkuOverrides is the golang structure of table store_sku_overrides for DAO operations like Where/Data.
type StoreSkuOverrides struct {
	g.Meta      `orm:"table:store_sku_overrides, do:true"`
	TenantId    any         //
	StoreId     any         //
	SkuId       any         //
	PriceAmount any         // minimum currency unit; NULL uses catalog SKU price
	IsAvailable any         // NULL uses catalog SKU status
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
}
