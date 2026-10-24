// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogComboGroups is the golang structure of table catalog_combo_groups for DAO operations like Where/Data.
type CatalogComboGroups struct {
	g.Meta    `orm:"table:catalog_combo_groups, do:true"`
	Id        any         //
	TenantId  any         //
	ComboId   any         //
	Name      any         //
	MinSelect any         //
	MaxSelect any         //
	SortOrder any         //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
