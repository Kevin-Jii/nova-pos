// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogComboItems is the golang structure for table catalog_combo_items.
type CatalogComboItems struct {
	Id        string      `json:"id"        orm:"id"         ` //
	TenantId  string      `json:"tenantId"  orm:"tenant_id"  ` //
	ComboId   string      `json:"comboId"   orm:"combo_id"   ` //
	SkuId     string      `json:"skuId"     orm:"sku_id"     ` //
	Quantity  uint        `json:"quantity"  orm:"quantity"   ` // 打包数量
	SortOrder int         `json:"sortOrder" orm:"sort_order" ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
}
