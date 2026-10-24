// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AuditEvents is the golang structure for table audit_events.
type AuditEvents struct {
	Id           string      `json:"id"           orm:"id"            ` //
	TenantId     string      `json:"tenantId"     orm:"tenant_id"     ` //
	StoreId      string      `json:"storeId"      orm:"store_id"      ` //
	ActorUserId  string      `json:"actorUserId"  orm:"actor_user_id" ` //
	Action       string      `json:"action"       orm:"action"        ` //
	ResourceType string      `json:"resourceType" orm:"resource_type" ` //
	ResourceId   string      `json:"resourceId"   orm:"resource_id"   ` //
	RequestId    string      `json:"requestId"    orm:"request_id"    ` //
	BeforeData   string      `json:"beforeData"   orm:"before_data"   ` //
	AfterData    string      `json:"afterData"    orm:"after_data"    ` //
	IpAddress    string      `json:"ipAddress"    orm:"ip_address"    ` //
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    ` //
}
