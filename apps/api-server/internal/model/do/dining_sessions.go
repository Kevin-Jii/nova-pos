// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DiningSessions is the golang structure of table dining_sessions for DAO operations like Where/Data.
type DiningSessions struct {
	g.Meta        `orm:"table:dining_sessions, do:true"`
	Id            any         //
	TenantId      any         //
	StoreId       any         //
	TableId       any         //
	GuestCount    any         //
	Status        any         // open, closed, canceled
	ActiveTableId any         //
	OpenedBy      any         //
	OpenedAt      *gtime.Time //
	ClosedBy      any         //
	ClosedAt      *gtime.Time //
	Note          any         //
	CreatedAt     *gtime.Time //
	UpdatedAt     *gtime.Time //
}
