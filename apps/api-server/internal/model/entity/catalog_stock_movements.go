// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CatalogStockMovements is the golang structure for table catalog_stock_movements.
type CatalogStockMovements struct {
	Id                string      `json:"id"                orm:"id"                  ` //
	TenantId          string      `json:"tenantId"          orm:"tenant_id"           ` //
	StoreId           string      `json:"storeId"           orm:"store_id"            ` //
	SkuId             string      `json:"skuId"             orm:"sku_id"              ` //
	MovementType      string      `json:"movementType"      orm:"movement_type"       ` // init, adjust；deduct, return 为验收点 26 预留
	ChangeQty         float64     `json:"changeQty"         orm:"change_qty"          ` //
	BeforeQty         float64     `json:"beforeQty"         orm:"before_qty"          ` //
	AfterQty          float64     `json:"afterQty"          orm:"after_qty"           ` //
	Remark            string      `json:"remark"            orm:"remark"              ` //
	CreatedBy         string      `json:"createdBy"         orm:"created_by"          ` //
	PlatformCreatedBy string      `json:"platformCreatedBy" orm:"platform_created_by" ` //
	CreatedAt         *gtime.Time `json:"createdAt"         orm:"created_at"          ` //
}
