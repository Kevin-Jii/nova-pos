// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogSkuStocks is the golang structure for table catalog_sku_stocks.
type CatalogSkuStocks struct {
	Id         string      `json:"id"         orm:"id"          ` //
	TenantId   string      `json:"tenantId"   orm:"tenant_id"   ` //
	StoreId    string      `json:"storeId"    orm:"store_id"    ` //
	SkuId      string      `json:"skuId"      orm:"sku_id"      ` //
	TrackStock int         `json:"trackStock" orm:"track_stock" ` // 1 跟踪库存，0 不跟踪（不限量）
	StockQty   float64     `json:"stockQty"   orm:"stock_qty"   ` // 当前库存，按 SKU 销售单位计
	WarnQty    float64     `json:"warnQty"    orm:"warn_qty"    ` // 低库存预警阈值，NULL 不预警
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  ` //
	UpdatedAt  *gtime.Time `json:"updatedAt"  orm:"updated_at"  ` //
}
