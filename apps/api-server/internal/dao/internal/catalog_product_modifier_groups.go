// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CatalogProductModifierGroupsDao is the data access object for the table catalog_product_modifier_groups.
type CatalogProductModifierGroupsDao struct {
	table    string                              // table is the underlying table name of the DAO.
	group    string                              // group is the database configuration group name of the current DAO.
	columns  CatalogProductModifierGroupsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler                  // handlers for customized model modification.
}

// CatalogProductModifierGroupsColumns defines and stores column names for the table catalog_product_modifier_groups.
type CatalogProductModifierGroupsColumns struct {
	TenantId        string //
	ProductId       string //
	ModifierGroupId string //
	MinSelect       string // NULL uses group default
	MaxSelect       string // NULL uses group default
	SortOrder       string //
	CreatedAt       string //
}

// catalogProductModifierGroupsColumns holds the columns for the table catalog_product_modifier_groups.
var catalogProductModifierGroupsColumns = CatalogProductModifierGroupsColumns{
	TenantId:        "tenant_id",
	ProductId:       "product_id",
	ModifierGroupId: "modifier_group_id",
	MinSelect:       "min_select",
	MaxSelect:       "max_select",
	SortOrder:       "sort_order",
	CreatedAt:       "created_at",
}

// NewCatalogProductModifierGroupsDao creates and returns a new DAO object for table data access.
func NewCatalogProductModifierGroupsDao(handlers ...gdb.ModelHandler) *CatalogProductModifierGroupsDao {
	return &CatalogProductModifierGroupsDao{
		group:    "default",
		table:    "catalog_product_modifier_groups",
		columns:  catalogProductModifierGroupsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CatalogProductModifierGroupsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CatalogProductModifierGroupsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CatalogProductModifierGroupsDao) Columns() CatalogProductModifierGroupsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CatalogProductModifierGroupsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CatalogProductModifierGroupsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CatalogProductModifierGroupsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
