// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CashDrawersDao is the data access object for the table cash_drawers.
type CashDrawersDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  CashDrawersColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// CashDrawersColumns defines and stores column names for the table cash_drawers.
type CashDrawersColumns struct {
	Id        string //
	TenantId  string //
	StoreId   string //
	Code      string //
	Name      string //
	DeviceId  string //
	Status    string // 1 active, 2 disabled
	CreatedAt string //
	UpdatedAt string //
}

// cashDrawersColumns holds the columns for the table cash_drawers.
var cashDrawersColumns = CashDrawersColumns{
	Id:        "id",
	TenantId:  "tenant_id",
	StoreId:   "store_id",
	Code:      "code",
	Name:      "name",
	DeviceId:  "device_id",
	Status:    "status",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewCashDrawersDao creates and returns a new DAO object for table data access.
func NewCashDrawersDao(handlers ...gdb.ModelHandler) *CashDrawersDao {
	return &CashDrawersDao{
		group:    "default",
		table:    "cash_drawers",
		columns:  cashDrawersColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CashDrawersDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CashDrawersDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CashDrawersDao) Columns() CashDrawersColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CashDrawersDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CashDrawersDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CashDrawersDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
