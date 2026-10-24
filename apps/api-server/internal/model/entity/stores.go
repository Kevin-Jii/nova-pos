// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Stores is the golang structure for table stores.
type Stores struct {
	Id                string      `json:"id"                orm:"id"                  ` //
	TenantId          string      `json:"tenantId"          orm:"tenant_id"           ` //
	Code              string      `json:"code"              orm:"code"                ` //
	Name              string      `json:"name"              orm:"name"                ` //
	Timezone          string      `json:"timezone"          orm:"timezone"            ` //
	BusinessDayCutoff *gtime.Time `json:"businessDayCutoff" orm:"business_day_cutoff" ` //
	Status            uint        `json:"status"            orm:"status"              ` //
	CreatedAt         *gtime.Time `json:"createdAt"         orm:"created_at"          ` //
	UpdatedAt         *gtime.Time `json:"updatedAt"         orm:"updated_at"          ` //
}
