// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// PaymentAttempts is the golang structure of table payment_attempts for DAO operations like Where/Data.
type PaymentAttempts struct {
	g.Meta          `orm:"table:payment_attempts, do:true"`
	Id              any         //
	TenantId        any         //
	StoreId         any         //
	PaymentIntentId any         //
	AttemptNo       any         //
	Status          any         // processing, succeeded, failed
	FailureReason   any         //
	StartedAt       *gtime.Time //
	FinishedAt      *gtime.Time //
	CreatedAt       *gtime.Time //
}
