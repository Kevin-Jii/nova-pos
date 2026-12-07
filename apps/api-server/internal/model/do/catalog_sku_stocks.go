// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogSkuStocks is the golang structure of table catalog_sku_stocks for DAO operations like Where/Data.
type CatalogSkuStocks struct {
	g.Meta         `orm:"table:catalog_sku_stocks, do:true"`
	Id             any         //
	TenantId       any         //
	StoreId        any         //
	SkuId          any         //
	TrackStock     any         // 1 跟踪库存，0 不跟踪（不限量）
	StockQty       any         // 当前库存，按 SKU 销售单位计
	WarnQty        any         // 低库存预警阈值，NULL 不预警
	DefaultQty     any         // 默认库存：开启次日自动补满时每日补齐到该数量，NULL 未设置
	AutoRefill     any         // 1 次日自动补满库存，0 不自动补
	LastRefilledOn *gtime.Time // 最近一次自动补满日期
	CreatedAt      *gtime.Time //
	UpdatedAt      *gtime.Time //
}
