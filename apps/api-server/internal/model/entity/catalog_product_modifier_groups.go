// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogProductModifierGroups is the golang structure for table catalog_product_modifier_groups.
type CatalogProductModifierGroups struct {
	TenantId        string      `json:"tenantId"        orm:"tenant_id"         ` //
	ProductId       string      `json:"productId"       orm:"product_id"        ` //
	ModifierGroupId string      `json:"modifierGroupId" orm:"modifier_group_id" ` //
	MinSelect       uint        `json:"minSelect"       orm:"min_select"        ` // NULL uses group default
	MaxSelect       uint        `json:"maxSelect"       orm:"max_select"        ` // NULL uses group default
	SortOrder       int         `json:"sortOrder"       orm:"sort_order"        ` //
	CreatedAt       *gtime.Time `json:"createdAt"       orm:"created_at"        ` //
}
