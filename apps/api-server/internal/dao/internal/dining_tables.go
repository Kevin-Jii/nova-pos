// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DiningTablesDao is the data access object for the table dining_tables.
type DiningTablesDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  DiningTablesColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// DiningTablesColumns defines and stores column names for the table dining_tables.
type DiningTablesColumns struct {
	Id        string //
	TenantId  string //
	StoreId   string //
	AreaId    string //
	Code      string //
	Name      string //
	Capacity  string //
	SortOrder string //
	Status    string // 1 active, 2 disabled; occupancy is derived from dining_sessions
	CreatedAt string //
	UpdatedAt string //
}

// diningTablesColumns holds the columns for the table dining_tables.
var diningTablesColumns = DiningTablesColumns{
	Id:        "id",
	TenantId:  "tenant_id",
	StoreId:   "store_id",
	AreaId:    "area_id",
	Code:      "code",
	Name:      "name",
	Capacity:  "capacity",
	SortOrder: "sort_order",
	Status:    "status",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewDiningTablesDao creates and returns a new DAO object for table data access.
func NewDiningTablesDao(handlers ...gdb.ModelHandler) *DiningTablesDao {
	return &DiningTablesDao{
		group:    "default",
		table:    "dining_tables",
		columns:  diningTablesColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DiningTablesDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DiningTablesDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DiningTablesDao) Columns() DiningTablesColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DiningTablesDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DiningTablesDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DiningTablesDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
