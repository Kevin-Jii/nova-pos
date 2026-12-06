// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogStockMovements is the golang structure of table catalog_stock_movements for DAO operations like Where/Data.
type CatalogStockMovements struct {
	g.Meta            `orm:"table:catalog_stock_movements, do:true"`
	Id                any         //
	TenantId          any         //
	StoreId           any         //
	SkuId             any         //
	MovementType      any         // init, adjust；deduct, return 为验收点 26 预留
	ChangeQty         any         //
	BeforeQty         any         //
	AfterQty          any         //
	Remark            any         //
	CreatedBy         any         //
	PlatformCreatedBy any         //
	CreatedAt         *gtime.Time //
}
