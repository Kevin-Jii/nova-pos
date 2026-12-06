// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogCombos is the golang structure for table catalog_combos.
type CatalogCombos struct {
	Id          string      `json:"id"        orm:"id"         `     //
	TenantId    string      `json:"tenantId"  orm:"tenant_id"  `     //
	ProductId   string      `json:"productId" orm:"product_id" `     // sellable product whose product_type is combo
	Code        string      `json:"code"      orm:"code"       `     //
	Name        string      `json:"name"       orm:"name"        `   //
	PriceAmount int64       `json:"priceAmount" orm:"price_amount" ` // 套餐售价（分），独立于组成 SKU 价格之和
	Status      uint        `json:"status"    orm:"status"     `     //
	CreatedAt   *gtime.Time `json:"createdAt" orm:"created_at" `     //
	UpdatedAt   *gtime.Time `json:"updatedAt" orm:"updated_at" `     //
}
