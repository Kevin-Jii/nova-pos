// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// PaymentAttempts is the golang structure for table payment_attempts.
type PaymentAttempts struct {
	Id              string      `json:"id"              orm:"id"                ` //
	TenantId        string      `json:"tenantId"        orm:"tenant_id"         ` //
	StoreId         string      `json:"storeId"         orm:"store_id"          ` //
	PaymentIntentId string      `json:"paymentIntentId" orm:"payment_intent_id" ` //
	AttemptNo       uint        `json:"attemptNo"       orm:"attempt_no"        ` //
	Status          string      `json:"status"          orm:"status"            ` // processing, succeeded, failed
	FailureReason   string      `json:"failureReason"   orm:"failure_reason"    ` //
	StartedAt       *gtime.Time `json:"startedAt"       orm:"started_at"        ` //
	FinishedAt      *gtime.Time `json:"finishedAt"      orm:"finished_at"       ` //
	CreatedAt       *gtime.Time `json:"createdAt"       orm:"created_at"        ` //
}
