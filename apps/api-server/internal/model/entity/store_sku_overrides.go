// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreSkuOverrides is the golang structure for table store_sku_overrides.
type StoreSkuOverrides struct {
	TenantId    string      `json:"tenantId"    orm:"tenant_id"    ` //
	StoreId     string      `json:"storeId"     orm:"store_id"     ` //
	SkuId       string      `json:"skuId"       orm:"sku_id"       ` //
	PriceAmount int64       `json:"priceAmount" orm:"price_amount" ` // minimum currency unit; NULL uses catalog SKU price
	IsAvailable int         `json:"isAvailable" orm:"is_available" ` // NULL uses catalog SKU status
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   ` //
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   ` //
}
