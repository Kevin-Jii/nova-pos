// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CashDrawers is the golang structure for table cash_drawers.
type CashDrawers struct {
	Id        string      `json:"id"        orm:"id"         ` //
	TenantId  string      `json:"tenantId"  orm:"tenant_id"  ` //
	StoreId   string      `json:"storeId"   orm:"store_id"   ` //
	Code      string      `json:"code"      orm:"code"       ` //
	Name      string      `json:"name"      orm:"name"       ` //
	DeviceId  string      `json:"deviceId"  orm:"device_id"  ` //
	Status    uint        `json:"status"    orm:"status"     ` // 1 active, 2 disabled
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
}
