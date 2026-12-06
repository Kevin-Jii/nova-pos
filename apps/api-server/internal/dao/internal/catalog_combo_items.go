// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CatalogComboItemsDao is the data access object for the table catalog_combo_items.
type CatalogComboItemsDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  CatalogComboItemsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// CatalogComboItemsColumns defines and stores column names for the table catalog_combo_items.
type CatalogComboItemsColumns struct {
	Id        string //
	TenantId  string //
	ComboId   string //
	SkuId     string //
	Quantity  string // 打包数量
	SortOrder string //
	CreatedAt string //
	UpdatedAt string //
}

// catalogComboItemsColumns holds the columns for the table catalog_combo_items.
var catalogComboItemsColumns = CatalogComboItemsColumns{
	Id:        "id",
	TenantId:  "tenant_id",
	ComboId:   "combo_id",
	SkuId:     "sku_id",
	Quantity:  "quantity",
	SortOrder: "sort_order",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewCatalogComboItemsDao creates and returns a new DAO object for table data access.
func NewCatalogComboItemsDao(handlers ...gdb.ModelHandler) *CatalogComboItemsDao {
	return &CatalogComboItemsDao{
		group:    "default",
		table:    "catalog_combo_items",
		columns:  catalogComboItemsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CatalogComboItemsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CatalogComboItemsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CatalogComboItemsDao) Columns() CatalogComboItemsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CatalogComboItemsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CatalogComboItemsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CatalogComboItemsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
