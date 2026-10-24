// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// IdempotencyRequests is the golang structure of table idempotency_requests for DAO operations like Where/Data.
type IdempotencyRequests struct {
	g.Meta         `orm:"table:idempotency_requests, do:true"`
	Id             any         //
	TenantId       any         //
	StoreId        any         //
	Operation      any         //
	RequestId      any         //
	RequestSha256  any         //
	Status         any         // processing, completed, failed
	LeaseOwner     any         //
	LeaseExpiresAt *gtime.Time //
	ResourceType   any         //
	ResourceId     any         //
	ResponseCode   any         //
	ResponseBody   any         //
	ExpiresAt      *gtime.Time //
	CreatedAt      *gtime.Time //
	UpdatedAt      *gtime.Time //
}
