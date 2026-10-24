// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoresDao is the data access object for the table stores.
type StoresDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  StoresColumns      // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// StoresColumns defines and stores column names for the table stores.
type StoresColumns struct {
	Id                string //
	TenantId          string //
	Code              string //
	Name              string //
	Timezone          string //
	BusinessDayCutoff string //
	Status            string //
	CreatedAt         string //
	UpdatedAt         string //
}

// storesColumns holds the columns for the table stores.
var storesColumns = StoresColumns{
	Id:                "id",
	TenantId:          "tenant_id",
	Code:              "code",
	Name:              "name",
	Timezone:          "timezone",
	BusinessDayCutoff: "business_day_cutoff",
	Status:            "status",
	CreatedAt:         "created_at",
	UpdatedAt:         "updated_at",
}

// NewStoresDao creates and returns a new DAO object for table data access.
func NewStoresDao(handlers ...gdb.ModelHandler) *StoresDao {
	return &StoresDao{
		group:    "default",
		table:    "stores",
		columns:  storesColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *StoresDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *StoresDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *StoresDao) Columns() StoresColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *StoresDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *StoresDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *StoresDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
