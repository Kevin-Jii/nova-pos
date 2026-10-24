// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CatalogComboGroupsDao is the data access object for the table catalog_combo_groups.
type CatalogComboGroupsDao struct {
	table    string                    // table is the underlying table name of the DAO.
	group    string                    // group is the database configuration group name of the current DAO.
	columns  CatalogComboGroupsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler        // handlers for customized model modification.
}

// CatalogComboGroupsColumns defines and stores column names for the table catalog_combo_groups.
type CatalogComboGroupsColumns struct {
	Id        string //
	TenantId  string //
	ComboId   string //
	Name      string //
	MinSelect string //
	MaxSelect string //
	SortOrder string //
	CreatedAt string //
	UpdatedAt string //
}

// catalogComboGroupsColumns holds the columns for the table catalog_combo_groups.
var catalogComboGroupsColumns = CatalogComboGroupsColumns{
	Id:        "id",
	TenantId:  "tenant_id",
	ComboId:   "combo_id",
	Name:      "name",
	MinSelect: "min_select",
	MaxSelect: "max_select",
	SortOrder: "sort_order",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewCatalogComboGroupsDao creates and returns a new DAO object for table data access.
func NewCatalogComboGroupsDao(handlers ...gdb.ModelHandler) *CatalogComboGroupsDao {
	return &CatalogComboGroupsDao{
		group:    "default",
		table:    "catalog_combo_groups",
		columns:  catalogComboGroupsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CatalogComboGroupsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CatalogComboGroupsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CatalogComboGroupsDao) Columns() CatalogComboGroupsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CatalogComboGroupsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CatalogComboGroupsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CatalogComboGroupsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
