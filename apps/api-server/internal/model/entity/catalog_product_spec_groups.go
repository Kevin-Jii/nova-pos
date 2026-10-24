// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogProductSpecGroups is the golang structure for table catalog_product_spec_groups.
type CatalogProductSpecGroups struct {
	TenantId    string      `json:"tenantId"    orm:"tenant_id"     ` //
	ProductId   string      `json:"productId"   orm:"product_id"    ` //
	SpecGroupId string      `json:"specGroupId" orm:"spec_group_id" ` //
	SortOrder   int         `json:"sortOrder"   orm:"sort_order"    ` //
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"    ` //
}
