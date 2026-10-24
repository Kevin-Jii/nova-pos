// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// RefundsDao is the data access object for the table refunds.
type RefundsDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  RefundsColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// RefundsColumns defines and stores column names for the table refunds.
type RefundsColumns struct {
	Id                   string //
	TenantId             string //
	StoreId              string //
	OrderId              string //
	PaymentTransactionId string //
	RefundNo             string //
	RequestedAmount      string //
	Reason               string //
	Status               string // pending, approved, rejected, completed
	RequestedBy          string //
	RequestedAt          string //
	ApprovedBy           string //
	ApprovedAt           string //
	RejectedBy           string //
	RejectedAt           string //
	RejectionReason      string //
	CompletedAt          string //
	CreatedAt            string //
	UpdatedAt            string //
}

// refundsColumns holds the columns for the table refunds.
var refundsColumns = RefundsColumns{
	Id:                   "id",
	TenantId:             "tenant_id",
	StoreId:              "store_id",
	OrderId:              "order_id",
	PaymentTransactionId: "payment_transaction_id",
	RefundNo:             "refund_no",
	RequestedAmount:      "requested_amount",
	Reason:               "reason",
	Status:               "status",
	RequestedBy:          "requested_by",
	RequestedAt:          "requested_at",
	ApprovedBy:           "approved_by",
	ApprovedAt:           "approved_at",
	RejectedBy:           "rejected_by",
	RejectedAt:           "rejected_at",
	RejectionReason:      "rejection_reason",
	CompletedAt:          "completed_at",
	CreatedAt:            "created_at",
	UpdatedAt:            "updated_at",
}

// NewRefundsDao creates and returns a new DAO object for table data access.
func NewRefundsDao(handlers ...gdb.ModelHandler) *RefundsDao {
	return &RefundsDao{
		group:    "default",
		table:    "refunds",
		columns:  refundsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *RefundsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *RefundsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *RefundsDao) Columns() RefundsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *RefundsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *RefundsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *RefundsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
