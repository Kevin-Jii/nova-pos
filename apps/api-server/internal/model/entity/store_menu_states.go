// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreMenuStates is the golang structure for table store_menu_states.
type StoreMenuStates struct {
	TenantId       string      `json:"tenantId"       orm:"tenant_id"       ` //
	StoreId        string      `json:"storeId"        orm:"store_id"        ` //
	CurrentVersion uint64      `json:"currentVersion" orm:"current_version" ` //
	UpdatedAt      *gtime.Time `json:"updatedAt"      orm:"updated_at"      ` //
}
