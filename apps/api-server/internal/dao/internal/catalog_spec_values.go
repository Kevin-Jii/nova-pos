// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CatalogSpecValuesDao is the data access object for the table catalog_spec_values.
type CatalogSpecValuesDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  CatalogSpecValuesColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// CatalogSpecValuesColumns defines and stores column names for the table catalog_spec_values.
type CatalogSpecValuesColumns struct {
	Id          string //
	TenantId    string //
	SpecGroupId string //
	Code        string //
	Name        string //
	SortOrder   string //
	Status      string //
	CreatedAt   string //
	UpdatedAt   string //
}

// catalogSpecValuesColumns holds the columns for the table catalog_spec_values.
var catalogSpecValuesColumns = CatalogSpecValuesColumns{
	Id:          "id",
	TenantId:    "tenant_id",
	SpecGroupId: "spec_group_id",
	Code:        "code",
	Name:        "name",
	SortOrder:   "sort_order",
	Status:      "status",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewCatalogSpecValuesDao creates and returns a new DAO object for table data access.
func NewCatalogSpecValuesDao(handlers ...gdb.ModelHandler) *CatalogSpecValuesDao {
	return &CatalogSpecValuesDao{
		group:    "default",
		table:    "catalog_spec_values",
		columns:  catalogSpecValuesColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CatalogSpecValuesDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CatalogSpecValuesDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CatalogSpecValuesDao) Columns() CatalogSpecValuesColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CatalogSpecValuesDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CatalogSpecValuesDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CatalogSpecValuesDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
