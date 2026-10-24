// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DiningAreasDao is the data access object for the table dining_areas.
type DiningAreasDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  DiningAreasColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// DiningAreasColumns defines and stores column names for the table dining_areas.
type DiningAreasColumns struct {
	Id        string //
	TenantId  string //
	StoreId   string //
	Code      string //
	Name      string //
	SortOrder string //
	Status    string // 1 active, 2 disabled
	CreatedAt string //
	UpdatedAt string //
}

// diningAreasColumns holds the columns for the table dining_areas.
var diningAreasColumns = DiningAreasColumns{
	Id:        "id",
	TenantId:  "tenant_id",
	StoreId:   "store_id",
	Code:      "code",
	Name:      "name",
	SortOrder: "sort_order",
	Status:    "status",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewDiningAreasDao creates and returns a new DAO object for table data access.
func NewDiningAreasDao(handlers ...gdb.ModelHandler) *DiningAreasDao {
	return &DiningAreasDao{
		group:    "default",
		table:    "dining_areas",
		columns:  diningAreasColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DiningAreasDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DiningAreasDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DiningAreasDao) Columns() DiningAreasColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DiningAreasDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DiningAreasDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DiningAreasDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
