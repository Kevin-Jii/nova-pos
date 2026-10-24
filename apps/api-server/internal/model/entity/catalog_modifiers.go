// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogModifiers is the golang structure for table catalog_modifiers.
type CatalogModifiers struct {
	Id              string      `json:"id"              orm:"id"                ` //
	TenantId        string      `json:"tenantId"        orm:"tenant_id"         ` //
	ModifierGroupId string      `json:"modifierGroupId" orm:"modifier_group_id" ` //
	Code            string      `json:"code"            orm:"code"              ` //
	Name            string      `json:"name"            orm:"name"              ` //
	PriceAmount     int64       `json:"priceAmount"     orm:"price_amount"      ` // minimum currency unit
	SortOrder       int         `json:"sortOrder"       orm:"sort_order"        ` //
	Status          uint        `json:"status"          orm:"status"            ` //
	CreatedAt       *gtime.Time `json:"createdAt"       orm:"created_at"        ` //
	UpdatedAt       *gtime.Time `json:"updatedAt"       orm:"updated_at"        ` //
}
