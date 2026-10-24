// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CatalogSpecGroupsDao is the data access object for the table catalog_spec_groups.
type CatalogSpecGroupsDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  CatalogSpecGroupsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// CatalogSpecGroupsColumns defines and stores column names for the table catalog_spec_groups.
type CatalogSpecGroupsColumns struct {
	Id            string //
	TenantId      string //
	Code          string //
	Name          string //
	SelectionMode string // single, multiple
	MinSelect     string //
	MaxSelect     string //
	SortOrder     string //
	Status        string //
	CreatedAt     string //
	UpdatedAt     string //
}

// catalogSpecGroupsColumns holds the columns for the table catalog_spec_groups.
var catalogSpecGroupsColumns = CatalogSpecGroupsColumns{
	Id:            "id",
	TenantId:      "tenant_id",
	Code:          "code",
	Name:          "name",
	SelectionMode: "selection_mode",
	MinSelect:     "min_select",
	MaxSelect:     "max_select",
	SortOrder:     "sort_order",
	Status:        "status",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
}

// NewCatalogSpecGroupsDao creates and returns a new DAO object for table data access.
func NewCatalogSpecGroupsDao(handlers ...gdb.ModelHandler) *CatalogSpecGroupsDao {
	return &CatalogSpecGroupsDao{
		group:    "default",
		table:    "catalog_spec_groups",
		columns:  catalogSpecGroupsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CatalogSpecGroupsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CatalogSpecGroupsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CatalogSpecGroupsDao) Columns() CatalogSpecGroupsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CatalogSpecGroupsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CatalogSpecGroupsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CatalogSpecGroupsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
