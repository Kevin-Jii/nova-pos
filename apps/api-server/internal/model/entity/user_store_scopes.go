// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserStoreScopes is the golang structure for table user_store_scopes.
type UserStoreScopes struct {
	TenantId  string      `json:"tenantId"  orm:"tenant_id"  ` //
	UserId    string      `json:"userId"    orm:"user_id"    ` //
	StoreId   string      `json:"storeId"   orm:"store_id"   ` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
}
