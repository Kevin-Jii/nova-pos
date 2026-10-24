// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CatalogComboOptionsDao is the data access object for the table catalog_combo_options.
type CatalogComboOptionsDao struct {
	table    string                     // table is the underlying table name of the DAO.
	group    string                     // group is the database configuration group name of the current DAO.
	columns  CatalogComboOptionsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler         // handlers for customized model modification.
}

// CatalogComboOptionsColumns defines and stores column names for the table catalog_combo_options.
type CatalogComboOptionsColumns struct {
	Id               string //
	TenantId         string //
	ComboGroupId     string //
	SkuId            string //
	PriceDeltaAmount string // minimum currency unit; may be negative
	IsDefault        string //
	SortOrder        string //
	Status           string //
	CreatedAt        string //
	UpdatedAt        string //
}

// catalogComboOptionsColumns holds the columns for the table catalog_combo_options.
var catalogComboOptionsColumns = CatalogComboOptionsColumns{
	Id:               "id",
	TenantId:         "tenant_id",
	ComboGroupId:     "combo_group_id",
	SkuId:            "sku_id",
	PriceDeltaAmount: "price_delta_amount",
	IsDefault:        "is_default",
	SortOrder:        "sort_order",
	Status:           "status",
	CreatedAt:        "created_at",
	UpdatedAt:        "updated_at",
}

// NewCatalogComboOptionsDao creates and returns a new DAO object for table data access.
func NewCatalogComboOptionsDao(handlers ...gdb.ModelHandler) *CatalogComboOptionsDao {
	return &CatalogComboOptionsDao{
		group:    "default",
		table:    "catalog_combo_options",
		columns:  catalogComboOptionsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CatalogComboOptionsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CatalogComboOptionsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CatalogComboOptionsDao) Columns() CatalogComboOptionsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CatalogComboOptionsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CatalogComboOptionsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CatalogComboOptionsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
