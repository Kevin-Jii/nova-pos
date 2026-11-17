// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderEvents is the golang structure for table order_events.
type OrderEvents struct {
	Id              string      `json:"id"          orm:"id"            `         //
	TenantId        string      `json:"tenantId"    orm:"tenant_id"     `         //
	StoreId         string      `json:"storeId"     orm:"store_id"      `         //
	OrderId         string      `json:"orderId"     orm:"order_id"      `         //
	SequenceNo      uint64      `json:"sequenceNo"  orm:"sequence_no"   `         //
	EventType       string      `json:"eventType"   orm:"event_type"    `         //
	FromStatus      string      `json:"fromStatus"  orm:"from_status"   `         //
	ToStatus        string      `json:"toStatus"    orm:"to_status"     `         //
	ActorUserId     string      `json:"actorUserId"    orm:"actor_user_id"    `   //
	PlatformActorId string      `json:"platformActorId" orm:"platform_actor_id" ` //
	RequestId       string      `json:"requestId"   orm:"request_id"    `         //
	Payload         string      `json:"payload"     orm:"payload"       `         //
	CreatedAt       *gtime.Time `json:"createdAt"   orm:"created_at"    `         //
}
