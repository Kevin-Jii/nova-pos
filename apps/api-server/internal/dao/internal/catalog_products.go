// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CatalogProductsDao is the data access object for the table catalog_products.
type CatalogProductsDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  CatalogProductsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// CatalogProductsColumns defines and stores column names for the table catalog_products.
type CatalogProductsColumns struct {
	Id          string //
	TenantId    string //
	CategoryId  string //
	Code        string //
	Name        string //
	Description string //
	ImageUrl    string //
	ProductType string // standard, combo
	SortOrder   string //
	Status      string // 1 active, 2 disabled
	CreatedAt   string //
	UpdatedAt   string //
}

// catalogProductsColumns holds the columns for the table catalog_products.
var catalogProductsColumns = CatalogProductsColumns{
	Id:          "id",
	TenantId:    "tenant_id",
	CategoryId:  "category_id",
	Code:        "code",
	Name:        "name",
	Description: "description",
	ImageUrl:    "image_url",
	ProductType: "product_type",
	SortOrder:   "sort_order",
	Status:      "status",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewCatalogProductsDao creates and returns a new DAO object for table data access.
func NewCatalogProductsDao(handlers ...gdb.ModelHandler) *CatalogProductsDao {
	return &CatalogProductsDao{
		group:    "default",
		table:    "catalog_products",
		columns:  catalogProductsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CatalogProductsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CatalogProductsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CatalogProductsDao) Columns() CatalogProductsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CatalogProductsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CatalogProductsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CatalogProductsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
