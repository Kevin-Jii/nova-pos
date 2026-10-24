// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogSpecValues is the golang structure for table catalog_spec_values.
type CatalogSpecValues struct {
	Id          string      `json:"id"          orm:"id"            ` //
	TenantId    string      `json:"tenantId"    orm:"tenant_id"     ` //
	SpecGroupId string      `json:"specGroupId" orm:"spec_group_id" ` //
	Code        string      `json:"code"        orm:"code"          ` //
	Name        string      `json:"name"        orm:"name"          ` //
	SortOrder   int         `json:"sortOrder"   orm:"sort_order"    ` //
	Status      uint        `json:"status"      orm:"status"        ` //
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"    ` //
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"    ` //
}
