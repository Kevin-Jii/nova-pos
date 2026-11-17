// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreMenuPublications is the golang structure of table store_menu_publications for DAO operations like Where/Data.
type StoreMenuPublications struct {
	g.Meta              `orm:"table:store_menu_publications, do:true"`
	Id                  any         //
	TenantId            any         //
	StoreId             any         //
	Version             any         //
	IdempotencyKey      any         //
	Snapshot            any         //
	SnapshotSha256      any         //
	PublishedBy         any         //
	PlatformPublishedBy any         //
	PublishedAt         *gtime.Time //
}
