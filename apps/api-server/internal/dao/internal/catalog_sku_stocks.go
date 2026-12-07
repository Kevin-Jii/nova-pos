// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CatalogSkuStocksDao is the data access object for the table catalog_sku_stocks.
type CatalogSkuStocksDao struct {
	table    string                  // table is the underlying table name of the DAO.
	group    string                  // group is the database configuration group name of the current DAO.
	columns  CatalogSkuStocksColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler      // handlers for customized model modification.
}

// CatalogSkuStocksColumns defines and stores column names for the table catalog_sku_stocks.
type CatalogSkuStocksColumns struct {
	Id             string //
	TenantId       string //
	StoreId        string //
	SkuId          string //
	TrackStock     string // 1 跟踪库存，0 不跟踪（不限量）
	StockQty       string // 当前库存，按 SKU 销售单位计
	WarnQty        string // 低库存预警阈值，NULL 不预警
	DefaultQty     string // 默认库存：开启次日自动补满时每日补齐到该数量，NULL 未设置
	AutoRefill     string // 1 次日自动补满库存，0 不自动补
	LastRefilledOn string // 最近一次自动补满日期
	CreatedAt      string //
	UpdatedAt      string //
}

// catalogSkuStocksColumns holds the columns for the table catalog_sku_stocks.
var catalogSkuStocksColumns = CatalogSkuStocksColumns{
	Id:             "id",
	TenantId:       "tenant_id",
	StoreId:        "store_id",
	SkuId:          "sku_id",
	TrackStock:     "track_stock",
	StockQty:       "stock_qty",
	WarnQty:        "warn_qty",
	DefaultQty:     "default_qty",
	AutoRefill:     "auto_refill",
	LastRefilledOn: "last_refilled_on",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
}

// NewCatalogSkuStocksDao creates and returns a new DAO object for table data access.
func NewCatalogSkuStocksDao(handlers ...gdb.ModelHandler) *CatalogSkuStocksDao {
	return &CatalogSkuStocksDao{
		group:    "default",
		table:    "catalog_sku_stocks",
		columns:  catalogSkuStocksColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CatalogSkuStocksDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CatalogSkuStocksDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CatalogSkuStocksDao) Columns() CatalogSkuStocksColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CatalogSkuStocksDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CatalogSkuStocksDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CatalogSkuStocksDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
