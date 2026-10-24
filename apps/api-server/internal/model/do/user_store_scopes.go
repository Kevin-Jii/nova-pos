// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserStoreScopes is the golang structure of table user_store_scopes for DAO operations like Where/Data.
type UserStoreScopes struct {
	g.Meta    `orm:"table:user_store_scopes, do:true"`
	TenantId  any         //
	UserId    any         //
	StoreId   any         //
	CreatedAt *gtime.Time //
}
