// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CashDrawers is the golang structure of table cash_drawers for DAO operations like Where/Data.
type CashDrawers struct {
	g.Meta    `orm:"table:cash_drawers, do:true"`
	Id        any         //
	TenantId  any         //
	StoreId   any         //
	Code      any         //
	Name      any         //
	DeviceId  any         //
	Status    any         // 1 active, 2 disabled
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
