// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Stores is the golang structure of table stores for DAO operations like Where/Data.
type Stores struct {
	g.Meta            `orm:"table:stores, do:true"`
	Id                any         //
	TenantId          any         //
	Code              any         //
	Name              any         //
	Timezone          any         //
	BusinessDayCutoff *gtime.Time //
	Status            any         //
	CreatedAt         *gtime.Time //
	UpdatedAt         *gtime.Time //
}
