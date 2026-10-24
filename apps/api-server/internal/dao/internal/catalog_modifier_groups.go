// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CatalogModifierGroupsDao is the data access object for the table catalog_modifier_groups.
type CatalogModifierGroupsDao struct {
	table    string                       // table is the underlying table name of the DAO.
	group    string                       // group is the database configuration group name of the current DAO.
	columns  CatalogModifierGroupsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler           // handlers for customized model modification.
}

// CatalogModifierGroupsColumns defines and stores column names for the table catalog_modifier_groups.
type CatalogModifierGroupsColumns struct {
	Id          string //
	TenantId    string //
	Code        string //
	Name        string //
	MinSelect   string //
	MaxSelect   string //
	AllowRepeat string //
	SortOrder   string //
	Status      string //
	CreatedAt   string //
	UpdatedAt   string //
}

// catalogModifierGroupsColumns holds the columns for the table catalog_modifier_groups.
var catalogModifierGroupsColumns = CatalogModifierGroupsColumns{
	Id:          "id",
	TenantId:    "tenant_id",
	Code:        "code",
	Name:        "name",
	MinSelect:   "min_select",
	MaxSelect:   "max_select",
	AllowRepeat: "allow_repeat",
	SortOrder:   "sort_order",
	Status:      "status",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewCatalogModifierGroupsDao creates and returns a new DAO object for table data access.
func NewCatalogModifierGroupsDao(handlers ...gdb.ModelHandler) *CatalogModifierGroupsDao {
	return &CatalogModifierGroupsDao{
		group:    "default",
		table:    "catalog_modifier_groups",
		columns:  catalogModifierGroupsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CatalogModifierGroupsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CatalogModifierGroupsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CatalogModifierGroupsDao) Columns() CatalogModifierGroupsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CatalogModifierGroupsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CatalogModifierGroupsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CatalogModifierGroupsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
