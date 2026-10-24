// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreSkuOverridesDao is the data access object for the table store_sku_overrides.
type StoreSkuOverridesDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  StoreSkuOverridesColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// StoreSkuOverridesColumns defines and stores column names for the table store_sku_overrides.
type StoreSkuOverridesColumns struct {
	TenantId    string //
	StoreId     string //
	SkuId       string //
	PriceAmount string // minimum currency unit; NULL uses catalog SKU price
	IsAvailable string // NULL uses catalog SKU status
	CreatedAt   string //
	UpdatedAt   string //
}

// storeSkuOverridesColumns holds the columns for the table store_sku_overrides.
var storeSkuOverridesColumns = StoreSkuOverridesColumns{
	TenantId:    "tenant_id",
	StoreId:     "store_id",
	SkuId:       "sku_id",
	PriceAmount: "price_amount",
	IsAvailable: "is_available",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewStoreSkuOverridesDao creates and returns a new DAO object for table data access.
func NewStoreSkuOverridesDao(handlers ...gdb.ModelHandler) *StoreSkuOverridesDao {
	return &StoreSkuOverridesDao{
		group:    "default",
		table:    "store_sku_overrides",
		columns:  storeSkuOverridesColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *StoreSkuOverridesDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *StoreSkuOverridesDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *StoreSkuOverridesDao) Columns() StoreSkuOverridesColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *StoreSkuOverridesDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *StoreSkuOverridesDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *StoreSkuOverridesDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
