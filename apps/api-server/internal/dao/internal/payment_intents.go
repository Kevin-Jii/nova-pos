// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// PaymentIntentsDao is the data access object for the table payment_intents.
type PaymentIntentsDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  PaymentIntentsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// PaymentIntentsColumns defines and stores column names for the table payment_intents.
type PaymentIntentsColumns struct {
	Id              string //
	TenantId        string //
	StoreId         string //
	OrderId         string //
	Channel         string // phase 1 only: cash
	RequestedAmount string //
	Status          string // pending, succeeded, canceled
	CreatedBy       string //
	SucceededAt     string //
	CanceledAt      string //
	CreatedAt       string //
	UpdatedAt       string //
}

// paymentIntentsColumns holds the columns for the table payment_intents.
var paymentIntentsColumns = PaymentIntentsColumns{
	Id:              "id",
	TenantId:        "tenant_id",
	StoreId:         "store_id",
	OrderId:         "order_id",
	Channel:         "channel",
	RequestedAmount: "requested_amount",
	Status:          "status",
	CreatedBy:       "created_by",
	SucceededAt:     "succeeded_at",
	CanceledAt:      "canceled_at",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
}

// NewPaymentIntentsDao creates and returns a new DAO object for table data access.
func NewPaymentIntentsDao(handlers ...gdb.ModelHandler) *PaymentIntentsDao {
	return &PaymentIntentsDao{
		group:    "default",
		table:    "payment_intents",
		columns:  paymentIntentsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *PaymentIntentsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *PaymentIntentsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *PaymentIntentsDao) Columns() PaymentIntentsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *PaymentIntentsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *PaymentIntentsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *PaymentIntentsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
