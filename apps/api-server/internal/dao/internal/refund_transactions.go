// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// RefundTransactionsDao is the data access object for the table refund_transactions.
type RefundTransactionsDao struct {
	table    string                    // table is the underlying table name of the DAO.
	group    string                    // group is the database configuration group name of the current DAO.
	columns  RefundTransactionsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler        // handlers for customized model modification.
}

// RefundTransactionsColumns defines and stores column names for the table refund_transactions.
type RefundTransactionsColumns struct {
	Id                   string //
	TenantId             string //
	StoreId              string //
	RefundId             string //
	PaymentTransactionId string //
	ShiftId              string //
	TransactionNo        string //
	Channel              string // phase 1 only: cash
	Amount               string //
	Status               string // succeeded, failed
	HandledBy            string //
	ProcessedAt          string //
	FailureReason        string //
	CreatedAt            string //
}

// refundTransactionsColumns holds the columns for the table refund_transactions.
var refundTransactionsColumns = RefundTransactionsColumns{
	Id:                   "id",
	TenantId:             "tenant_id",
	StoreId:              "store_id",
	RefundId:             "refund_id",
	PaymentTransactionId: "payment_transaction_id",
	ShiftId:              "shift_id",
	TransactionNo:        "transaction_no",
	Channel:              "channel",
	Amount:               "amount",
	Status:               "status",
	HandledBy:            "handled_by",
	ProcessedAt:          "processed_at",
	FailureReason:        "failure_reason",
	CreatedAt:            "created_at",
}

// NewRefundTransactionsDao creates and returns a new DAO object for table data access.
func NewRefundTransactionsDao(handlers ...gdb.ModelHandler) *RefundTransactionsDao {
	return &RefundTransactionsDao{
		group:    "default",
		table:    "refund_transactions",
		columns:  refundTransactionsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *RefundTransactionsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *RefundTransactionsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *RefundTransactionsDao) Columns() RefundTransactionsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *RefundTransactionsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *RefundTransactionsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *RefundTransactionsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
