// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderItemsDao is the data access object for the table order_items.
type OrderItemsDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  OrderItemsColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// OrderItemsColumns defines and stores column names for the table order_items.
type OrderItemsColumns struct {
	Id                string //
	TenantId          string //
	StoreId           string //
	OrderId           string //
	BatchNo           string // incremented when dishes are added later
	LineNo            string //
	SkuId             string // catalog trace only; snapshots remain authoritative
	ProductCode       string //
	ProductName       string //
	SkuCode           string //
	SkuName           string //
	SpecSnapshot      string //
	ModifierSnapshot  string //
	ComboSnapshot     string //
	Quantity          string //
	UnitPriceAmount   string //
	ModifierAmount    string //
	ComboDeltaAmount  string // minimum currency unit; may be negative
	DiscountAmount    string //
	TotalAmount       string //
	Status            string // active, partially_returned, returned, canceled
	Note              string //
	CreatedBy         string //
	PlatformCreatedBy string //
	CreatedAt         string //
	UpdatedAt         string //
}

// orderItemsColumns holds the columns for the table order_items.
var orderItemsColumns = OrderItemsColumns{
	Id:                "id",
	TenantId:          "tenant_id",
	StoreId:           "store_id",
	OrderId:           "order_id",
	BatchNo:           "batch_no",
	LineNo:            "line_no",
	SkuId:             "sku_id",
	ProductCode:       "product_code",
	ProductName:       "product_name",
	SkuCode:           "sku_code",
	SkuName:           "sku_name",
	SpecSnapshot:      "spec_snapshot",
	ModifierSnapshot:  "modifier_snapshot",
	ComboSnapshot:     "combo_snapshot",
	Quantity:          "quantity",
	UnitPriceAmount:   "unit_price_amount",
	ModifierAmount:    "modifier_amount",
	ComboDeltaAmount:  "combo_delta_amount",
	DiscountAmount:    "discount_amount",
	TotalAmount:       "total_amount",
	Status:            "status",
	Note:              "note",
	CreatedBy:         "created_by",
	PlatformCreatedBy: "platform_created_by",
	CreatedAt:         "created_at",
	UpdatedAt:         "updated_at",
}

// NewOrderItemsDao creates and returns a new DAO object for table data access.
func NewOrderItemsDao(handlers ...gdb.ModelHandler) *OrderItemsDao {
	return &OrderItemsDao{
		group:    "default",
		table:    "order_items",
		columns:  orderItemsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderItemsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderItemsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderItemsDao) Columns() OrderItemsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderItemsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderItemsDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *OrderItemsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
