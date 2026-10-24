// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CatalogCategoriesDao is the data access object for the table catalog_categories.
type CatalogCategoriesDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  CatalogCategoriesColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// CatalogCategoriesColumns defines and stores column names for the table catalog_categories.
type CatalogCategoriesColumns struct {
	Id          string //
	TenantId    string //
	ParentId    string //
	Code        string //
	Name        string //
	Description string //
	SortOrder   string //
	Status      string // 1 active, 2 disabled
	CreatedAt   string //
	UpdatedAt   string //
}

// catalogCategoriesColumns holds the columns for the table catalog_categories.
var catalogCategoriesColumns = CatalogCategoriesColumns{
	Id:          "id",
	TenantId:    "tenant_id",
	ParentId:    "parent_id",
	Code:        "code",
	Name:        "name",
	Description: "description",
	SortOrder:   "sort_order",
	Status:      "status",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewCatalogCategoriesDao creates and returns a new DAO object for table data access.
func NewCatalogCategoriesDao(handlers ...gdb.ModelHandler) *CatalogCategoriesDao {
	return &CatalogCategoriesDao{
		group:    "default",
		table:    "catalog_categories",
		columns:  catalogCategoriesColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CatalogCategoriesDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CatalogCategoriesDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CatalogCategoriesDao) Columns() CatalogCategoriesColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CatalogCategoriesDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CatalogCategoriesDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CatalogCategoriesDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
