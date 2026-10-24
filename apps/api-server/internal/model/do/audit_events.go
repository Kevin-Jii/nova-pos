// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AuditEvents is the golang structure of table audit_events for DAO operations like Where/Data.
type AuditEvents struct {
	g.Meta       `orm:"table:audit_events, do:true"`
	Id           any         //
	TenantId     any         //
	StoreId      any         //
	ActorUserId  any         //
	Action       any         //
	ResourceType any         //
	ResourceId   any         //
	RequestId    any         //
	BeforeData   any         //
	AfterData    any         //
	IpAddress    any         //
	CreatedAt    *gtime.Time //
}
