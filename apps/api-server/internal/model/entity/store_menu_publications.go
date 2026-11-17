// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreMenuPublications is the golang structure for table store_menu_publications.
type StoreMenuPublications struct {
	Id                  string      `json:"id"             orm:"id"              `            //
	TenantId            string      `json:"tenantId"       orm:"tenant_id"       `            //
	StoreId             string      `json:"storeId"        orm:"store_id"        `            //
	Version             uint64      `json:"version"        orm:"version"         `            //
	IdempotencyKey      string      `json:"idempotencyKey" orm:"idempotency_key" `            //
	Snapshot            string      `json:"snapshot"       orm:"snapshot"        `            //
	SnapshotSha256      string      `json:"snapshotSha256" orm:"snapshot_sha256" `            //
	PublishedBy         string      `json:"publishedBy"         orm:"published_by"          ` //
	PlatformPublishedBy string      `json:"platformPublishedBy" orm:"platform_published_by" ` //
	PublishedAt         *gtime.Time `json:"publishedAt"         orm:"published_at"          ` //
}
