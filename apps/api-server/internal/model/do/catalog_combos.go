// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogCombos is the golang structure of table catalog_combos for DAO operations like Where/Data.
type CatalogCombos struct {
	g.Meta      `orm:"table:catalog_combos, do:true"`
	Id          any         //
	TenantId    any         //
	ProductId   any         // sellable product whose product_type is combo
	Code        any         //
	Name        any         //
	PriceAmount any         // 套餐售价（分），独立于组成 SKU 价格之和
	Status      any         //
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
}
