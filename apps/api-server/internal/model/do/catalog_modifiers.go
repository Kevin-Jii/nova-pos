// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogModifiers is the golang structure of table catalog_modifiers for DAO operations like Where/Data.
type CatalogModifiers struct {
	g.Meta          `orm:"table:catalog_modifiers, do:true"`
	Id              any         //
	TenantId        any         //
	ModifierGroupId any         //
	Code            any         //
	Name            any         //
	PriceAmount     any         // minimum currency unit
	SortOrder       any         //
	Status          any         //
	CreatedAt       *gtime.Time //
	UpdatedAt       *gtime.Time //
}
