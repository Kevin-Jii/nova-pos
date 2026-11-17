// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderEvents is the golang structure of table order_events for DAO operations like Where/Data.
type OrderEvents struct {
	g.Meta          `orm:"table:order_events, do:true"`
	Id              any         //
	TenantId        any         //
	StoreId         any         //
	OrderId         any         //
	SequenceNo      any         //
	EventType       any         //
	FromStatus      any         //
	ToStatus        any         //
	ActorUserId     any         //
	PlatformActorId any         //
	RequestId       any         //
	Payload         any         //
	CreatedAt       *gtime.Time //
}
