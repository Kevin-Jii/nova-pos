// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreMenuStatesDao is the data access object for the table store_menu_states.
type StoreMenuStatesDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  StoreMenuStatesColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// StoreMenuStatesColumns defines and stores column names for the table store_menu_states.
type StoreMenuStatesColumns struct {
	TenantId       string //
	StoreId        string //
	CurrentVersion string //
	UpdatedAt      string //
}

// storeMenuStatesColumns holds the columns for the table store_menu_states.
var storeMenuStatesColumns = StoreMenuStatesColumns{
	TenantId:       "tenant_id",
	StoreId:        "store_id",
	CurrentVersion: "current_version",
	UpdatedAt:      "updated_at",
}

// NewStoreMenuStatesDao creates and returns a new DAO object for table data access.
func NewStoreMenuStatesDao(handlers ...gdb.ModelHandler) *StoreMenuStatesDao {
	return &StoreMenuStatesDao{
		group:    "default",
		table:    "store_menu_states",
		columns:  storeMenuStatesColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *StoreMenuStatesDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *StoreMenuStatesDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *StoreMenuStatesDao) Columns() StoreMenuStatesColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *StoreMenuStatesDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *StoreMenuStatesDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *StoreMenuStatesDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
