// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderItems is the golang structure for table order_items.
type OrderItems struct {
	Id                string      `json:"id"               orm:"id"                 `   //
	TenantId          string      `json:"tenantId"         orm:"tenant_id"          `   //
	StoreId           string      `json:"storeId"          orm:"store_id"           `   //
	OrderId           string      `json:"orderId"          orm:"order_id"           `   //
	BatchNo           uint        `json:"batchNo"          orm:"batch_no"           `   // incremented when dishes are added later
	LineNo            uint        `json:"lineNo"           orm:"line_no"            `   //
	SkuId             string      `json:"skuId"            orm:"sku_id"             `   // catalog trace only; snapshots remain authoritative
	ProductCode       string      `json:"productCode"      orm:"product_code"       `   //
	ProductName       string      `json:"productName"      orm:"product_name"       `   //
	SkuCode           string      `json:"skuCode"          orm:"sku_code"           `   //
	SkuName           string      `json:"skuName"          orm:"sku_name"           `   //
	SpecSnapshot      string      `json:"specSnapshot"     orm:"spec_snapshot"      `   //
	ModifierSnapshot  string      `json:"modifierSnapshot" orm:"modifier_snapshot"  `   //
	ComboSnapshot     string      `json:"comboSnapshot"    orm:"combo_snapshot"     `   //
	Quantity          uint        `json:"quantity"         orm:"quantity"           `   //
	UnitPriceAmount   int64       `json:"unitPriceAmount"  orm:"unit_price_amount"  `   //
	ModifierAmount    int64       `json:"modifierAmount"   orm:"modifier_amount"    `   //
	ComboDeltaAmount  int64       `json:"comboDeltaAmount" orm:"combo_delta_amount" `   // minimum currency unit; may be negative
	DiscountAmount    int64       `json:"discountAmount"   orm:"discount_amount"    `   //
	TotalAmount       int64       `json:"totalAmount"      orm:"total_amount"       `   //
	Status            string      `json:"status"           orm:"status"             `   // active, partially_returned, returned, canceled
	Note              string      `json:"note"             orm:"note"               `   //
	CreatedBy         string      `json:"createdBy"        orm:"created_by"         `   //
	PlatformCreatedBy string      `json:"platformCreatedBy" orm:"platform_created_by" ` //
	CreatedAt         *gtime.Time `json:"createdAt"        orm:"created_at"         `   //
	UpdatedAt         *gtime.Time `json:"updatedAt"        orm:"updated_at"         `   //
}
