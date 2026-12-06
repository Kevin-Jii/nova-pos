// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogProducts is the golang structure for table catalog_products.
type CatalogProducts struct {
	Id          string      `json:"id"          orm:"id"           ` //
	TenantId    string      `json:"tenantId"    orm:"tenant_id"    ` //
	CategoryId  string      `json:"categoryId"  orm:"category_id"  ` //
	Code        string      `json:"code"        orm:"code"         ` //
	Name        string      `json:"name"        orm:"name"         ` //
	Description string      `json:"description" orm:"description"  ` //
	ImageUrl    string      `json:"imageUrl"    orm:"image_url"    ` //
	ProductType string      `json:"productType" orm:"product_type" ` // standard, combo
	UnitName    string      `json:"unitName"    orm:"unit_name"    ` // 销售单位，如 份/杯/瓶/斤
	UnitId      string      `json:"unitId"      orm:"unit_id"      ` // 销售单位 ID，引用 catalog_units
	SortOrder   int         `json:"sortOrder"   orm:"sort_order"   ` //
	Status      uint        `json:"status"      orm:"status"       ` // 1 active, 2 disabled
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   ` //
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   ` //
}
