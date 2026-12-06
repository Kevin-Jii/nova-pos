// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogSkus is the golang structure of table catalog_skus for DAO operations like Where/Data.
type CatalogSkus struct {
	g.Meta        `orm:"table:catalog_skus, do:true"`
	Id            any         //
	TenantId      any         //
	ProductId     any         //
	Code          any         //
	Name          any         //
	QuantityValue any         // 数量值，如 80（克）；0 表示未设置
	UnitId        any         // SKU 单位 ID，空为继承商品单位
	UnitName      any         // SKU 单位名称快照，如 克/瓶/杯
	Barcode       any         //
	PriceAmount   any         // minimum currency unit
	CostAmount    any         // minimum currency unit
	IsDefault     any         //
	SortOrder     any         //
	Status        any         // 1 active, 2 disabled
	CreatedAt     *gtime.Time //
	UpdatedAt     *gtime.Time //
}
