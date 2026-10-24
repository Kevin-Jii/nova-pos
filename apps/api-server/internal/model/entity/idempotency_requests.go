// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// IdempotencyRequests is the golang structure for table idempotency_requests.
type IdempotencyRequests struct {
	Id             string      `json:"id"             orm:"id"               ` //
	TenantId       string      `json:"tenantId"       orm:"tenant_id"        ` //
	StoreId        string      `json:"storeId"        orm:"store_id"         ` //
	Operation      string      `json:"operation"      orm:"operation"        ` //
	RequestId      string      `json:"requestId"      orm:"request_id"       ` //
	RequestSha256  string      `json:"requestSha256"  orm:"request_sha256"   ` //
	Status         string      `json:"status"         orm:"status"           ` // processing, completed, failed
	LeaseOwner     string      `json:"leaseOwner"     orm:"lease_owner"      ` //
	LeaseExpiresAt *gtime.Time `json:"leaseExpiresAt" orm:"lease_expires_at" ` //
	ResourceType   string      `json:"resourceType"   orm:"resource_type"    ` //
	ResourceId     string      `json:"resourceId"     orm:"resource_id"      ` //
	ResponseCode   int         `json:"responseCode"   orm:"response_code"    ` //
	ResponseBody   string      `json:"responseBody"   orm:"response_body"    ` //
	ExpiresAt      *gtime.Time `json:"expiresAt"      orm:"expires_at"       ` //
	CreatedAt      *gtime.Time `json:"createdAt"      orm:"created_at"       ` //
	UpdatedAt      *gtime.Time `json:"updatedAt"      orm:"updated_at"       ` //
}
