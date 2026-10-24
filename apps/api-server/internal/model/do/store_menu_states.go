// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreMenuStates is the golang structure of table store_menu_states for DAO operations like Where/Data.
type StoreMenuStates struct {
	g.Meta         `orm:"table:store_menu_states, do:true"`
	TenantId       any         //
	StoreId        any         //
	CurrentVersion any         //
	UpdatedAt      *gtime.Time //
}
