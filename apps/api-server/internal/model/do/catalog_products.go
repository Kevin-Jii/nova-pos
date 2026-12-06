// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogProducts is the golang structure of table catalog_products for DAO operations like Where/Data.
type CatalogProducts struct {
	g.Meta      `orm:"table:catalog_products, do:true"`
	Id          any         //
	TenantId    any         //
	CategoryId  any         //
	Code        any         //
	Name        any         //
	Description any         //
	ImageUrl    any         //
	ProductType any         // standard, combo
	UnitName    any         // 销售单位，如 份/杯/瓶/斤
	UnitId      any         // 销售单位 ID，引用 catalog_units
	SortOrder   any         //
	Status      any         // 1 active, 2 disabled
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
}
