// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderItemReturnsDao is the data access object for the table order_item_returns.
type OrderItemReturnsDao struct {
	table    string                  // table is the underlying table name of the DAO.
	group    string                  // group is the database configuration group name of the current DAO.
	columns  OrderItemReturnsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler      // handlers for customized model modification.
}

// OrderItemReturnsColumns defines and stores column names for the table order_item_returns.
type OrderItemReturnsColumns struct {
	Id                 string //
	TenantId           string //
	StoreId            string //
	OrderId            string //
	OrderItemId        string //
	Quantity           string //
	ReturnAmount       string // minimum currency unit; a dish return fact, not a payment refund
	Reason             string //
	ReturnedBy         string //
	PlatformReturnedBy string //
	ReturnedAt         string //
	CreatedAt          string //
}

// orderItemReturnsColumns holds the columns for the table order_item_returns.
var orderItemReturnsColumns = OrderItemReturnsColumns{
	Id:                 "id",
	TenantId:           "tenant_id",
	StoreId:            "store_id",
	OrderId:            "order_id",
	OrderItemId:        "order_item_id",
	Quantity:           "quantity",
	ReturnAmount:       "return_amount",
	Reason:             "reason",
	ReturnedBy:         "returned_by",
	PlatformReturnedBy: "platform_returned_by",
	ReturnedAt:         "returned_at",
	CreatedAt:          "created_at",
}

// NewOrderItemReturnsDao creates and returns a new DAO object for table data access.
func NewOrderItemReturnsDao(handlers ...gdb.ModelHandler) *OrderItemReturnsDao {
	return &OrderItemReturnsDao{
		group:    "default",
		table:    "order_item_returns",
		columns:  orderItemReturnsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderItemReturnsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderItemReturnsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderItemReturnsDao) Columns() OrderItemReturnsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderItemReturnsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderItemReturnsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *OrderItemReturnsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
