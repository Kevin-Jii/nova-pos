// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogModifierGroups is the golang structure of table catalog_modifier_groups for DAO operations like Where/Data.
type CatalogModifierGroups struct {
	g.Meta      `orm:"table:catalog_modifier_groups, do:true"`
	Id          any         //
	TenantId    any         //
	Code        any         //
	Name        any         //
	MinSelect   any         //
	MaxSelect   any         //
	AllowRepeat any         //
	SortOrder   any         //
	Status      any         //
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
}
