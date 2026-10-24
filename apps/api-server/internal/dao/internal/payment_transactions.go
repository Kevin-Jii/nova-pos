// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// PaymentTransactionsDao is the data access object for the table payment_transactions.
type PaymentTransactionsDao struct {
	table    string                     // table is the underlying table name of the DAO.
	group    string                     // group is the database configuration group name of the current DAO.
	columns  PaymentTransactionsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler         // handlers for customized model modification.
}

// PaymentTransactionsColumns defines and stores column names for the table payment_transactions.
type PaymentTransactionsColumns struct {
	Id               string //
	TenantId         string //
	StoreId          string //
	OrderId          string //
	PaymentIntentId  string //
	PaymentAttemptId string //
	ShiftId          string //
	TransactionNo    string //
	Channel          string // phase 1 only: cash
	Amount           string //
	ReceivedAmount   string //
	ChangeAmount     string //
	Status           string // succeeded, voided
	CashierUserId    string //
	PaidAt           string //
	VoidedAt         string //
	CreatedAt        string //
}

// paymentTransactionsColumns holds the columns for the table payment_transactions.
var paymentTransactionsColumns = PaymentTransactionsColumns{
	Id:               "id",
	TenantId:         "tenant_id",
	StoreId:          "store_id",
	OrderId:          "order_id",
	PaymentIntentId:  "payment_intent_id",
	PaymentAttemptId: "payment_attempt_id",
	ShiftId:          "shift_id",
	TransactionNo:    "transaction_no",
	Channel:          "channel",
	Amount:           "amount",
	ReceivedAmount:   "received_amount",
	ChangeAmount:     "change_amount",
	Status:           "status",
	CashierUserId:    "cashier_user_id",
	PaidAt:           "paid_at",
	VoidedAt:         "voided_at",
	CreatedAt:        "created_at",
}

// NewPaymentTransactionsDao creates and returns a new DAO object for table data access.
func NewPaymentTransactionsDao(handlers ...gdb.ModelHandler) *PaymentTransactionsDao {
	return &PaymentTransactionsDao{
		group:    "default",
		table:    "payment_transactions",
		columns:  paymentTransactionsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *PaymentTransactionsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *PaymentTransactionsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *PaymentTransactionsDao) Columns() PaymentTransactionsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *PaymentTransactionsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *PaymentTransactionsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *PaymentTransactionsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
