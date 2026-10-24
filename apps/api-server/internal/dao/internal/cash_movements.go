// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CashMovementsDao is the data access object for the table cash_movements.
type CashMovementsDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  CashMovementsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// CashMovementsColumns defines and stores column names for the table cash_movements.
type CashMovementsColumns struct {
	Id                   string //
	TenantId             string //
	StoreId              string //
	ShiftId              string //
	SequenceNo           string //
	MovementType         string // opening_float, cash_sale, cash_refund, cash_in, cash_out, cash_drop, closing_adjustment
	Amount               string // signed minimum currency units; positive adds cash, negative removes cash
	PaymentTransactionId string //
	RefundTransactionId  string //
	Reason               string //
	ActorUserId          string //
	RequestId            string //
	OccurredAt           string //
	CreatedAt            string //
}

// cashMovementsColumns holds the columns for the table cash_movements.
var cashMovementsColumns = CashMovementsColumns{
	Id:                   "id",
	TenantId:             "tenant_id",
	StoreId:              "store_id",
	ShiftId:              "shift_id",
	SequenceNo:           "sequence_no",
	MovementType:         "movement_type",
	Amount:               "amount",
	PaymentTransactionId: "payment_transaction_id",
	RefundTransactionId:  "refund_transaction_id",
	Reason:               "reason",
	ActorUserId:          "actor_user_id",
	RequestId:            "request_id",
	OccurredAt:           "occurred_at",
	CreatedAt:            "created_at",
}

// NewCashMovementsDao creates and returns a new DAO object for table data access.
func NewCashMovementsDao(handlers ...gdb.ModelHandler) *CashMovementsDao {
	return &CashMovementsDao{
		group:    "default",
		table:    "cash_movements",
		columns:  cashMovementsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CashMovementsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CashMovementsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CashMovementsDao) Columns() CashMovementsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CashMovementsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CashMovementsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CashMovementsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
