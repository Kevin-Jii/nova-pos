// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogSkus is the golang structure for table catalog_skus.
type CatalogSkus struct {
	Id            string      `json:"id"          orm:"id"           `     //
	TenantId      string      `json:"tenantId"    orm:"tenant_id"    `     //
	ProductId     string      `json:"productId"   orm:"product_id"   `     //
	Code          string      `json:"code"        orm:"code"         `     //
	Name          string      `json:"name"        orm:"name"         `     //
	QuantityValue float64     `json:"quantityValue" orm:"quantity_value" ` // 数量值，如 80（克）；0 表示未设置
	Barcode       string      `json:"barcode"     orm:"barcode"      `     //
	PriceAmount   int64       `json:"priceAmount" orm:"price_amount" `     // minimum currency unit
	CostAmount    int64       `json:"costAmount"  orm:"cost_amount"  `     // minimum currency unit
	IsDefault     int         `json:"isDefault"   orm:"is_default"   `     //
	SortOrder     int         `json:"sortOrder"   orm:"sort_order"   `     //
	Status        uint        `json:"status"      orm:"status"       `     // 1 active, 2 disabled
	CreatedAt     *gtime.Time `json:"createdAt"   orm:"created_at"   `     //
	UpdatedAt     *gtime.Time `json:"updatedAt"   orm:"updated_at"   `     //
}
