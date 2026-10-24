// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogSkuSpecValues is the golang structure for table catalog_sku_spec_values.
type CatalogSkuSpecValues struct {
	TenantId    string      `json:"tenantId"    orm:"tenant_id"     ` //
	SkuId       string      `json:"skuId"       orm:"sku_id"        ` //
	SpecValueId string      `json:"specValueId" orm:"spec_value_id" ` //
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"    ` //
}
