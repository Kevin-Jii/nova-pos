// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogComboItems is the golang structure of table catalog_combo_items for DAO operations like Where/Data.
type CatalogComboItems struct {
	g.Meta    `orm:"table:catalog_combo_items, do:true"`
	Id        any         //
	TenantId  any         //
	ComboId   any         //
	SkuId     any         //
	Quantity  any         // 打包数量
	SortOrder any         //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
