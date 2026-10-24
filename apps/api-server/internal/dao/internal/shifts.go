// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ShiftsDao is the data access object for the table shifts.
type ShiftsDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  ShiftsColumns      // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// ShiftsColumns defines and stores column names for the table shifts.
type ShiftsColumns struct {
	Id                 string //
	TenantId           string //
	StoreId            string //
	DrawerId           string //
	ShiftNo            string //
	Status             string // open, closed
	ActiveDrawerId     string //
	OpenedBy           string //
	OpenedAt           string //
	OpeningFloatAmount string //
	ClosedBy           string //
	ClosedAt           string //
	ExpectedCashAmount string //
	ActualCashAmount   string //
	VarianceAmount     string //
	Note               string //
	CreatedAt          string //
	UpdatedAt          string //
}

// shiftsColumns holds the columns for the table shifts.
var shiftsColumns = ShiftsColumns{
	Id:                 "id",
	TenantId:           "tenant_id",
	StoreId:            "store_id",
	DrawerId:           "drawer_id",
	ShiftNo:            "shift_no",
	Status:             "status",
	ActiveDrawerId:     "active_drawer_id",
	OpenedBy:           "opened_by",
	OpenedAt:           "opened_at",
	OpeningFloatAmount: "opening_float_amount",
	ClosedBy:           "closed_by",
	ClosedAt:           "closed_at",
	ExpectedCashAmount: "expected_cash_amount",
	ActualCashAmount:   "actual_cash_amount",
	VarianceAmount:     "variance_amount",
	Note:               "note",
	CreatedAt:          "created_at",
	UpdatedAt:          "updated_at",
}

// NewShiftsDao creates and returns a new DAO object for table data access.
func NewShiftsDao(handlers ...gdb.ModelHandler) *ShiftsDao {
	return &ShiftsDao{
		group:    "default",
		table:    "shifts",
		columns:  shiftsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ShiftsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ShiftsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ShiftsDao) Columns() ShiftsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ShiftsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ShiftsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *ShiftsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
