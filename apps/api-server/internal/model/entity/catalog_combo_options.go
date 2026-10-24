// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogComboOptions is the golang structure for table catalog_combo_options.
type CatalogComboOptions struct {
	Id               string      `json:"id"               orm:"id"                 ` //
	TenantId         string      `json:"tenantId"         orm:"tenant_id"          ` //
	ComboGroupId     string      `json:"comboGroupId"     orm:"combo_group_id"     ` //
	SkuId            string      `json:"skuId"            orm:"sku_id"             ` //
	PriceDeltaAmount int64       `json:"priceDeltaAmount" orm:"price_delta_amount" ` // minimum currency unit; may be negative
	IsDefault        int         `json:"isDefault"        orm:"is_default"         ` //
	SortOrder        int         `json:"sortOrder"        orm:"sort_order"         ` //
	Status           uint        `json:"status"           orm:"status"             ` //
	CreatedAt        *gtime.Time `json:"createdAt"        orm:"created_at"         ` //
	UpdatedAt        *gtime.Time `json:"updatedAt"        orm:"updated_at"         ` //
}
