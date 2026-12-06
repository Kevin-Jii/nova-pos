// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CatalogStockMovementsDao is the data access object for the table catalog_stock_movements.
type CatalogStockMovementsDao struct {
	table    string                       // table is the underlying table name of the DAO.
	group    string                       // group is the database configuration group name of the current DAO.
	columns  CatalogStockMovementsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler           // handlers for customized model modification.
}

// CatalogStockMovementsColumns defines and stores column names for the table catalog_stock_movements.
type CatalogStockMovementsColumns struct {
	Id                string //
	TenantId          string //
	StoreId           string //
	SkuId             string //
	MovementType      string // init, adjust；deduct, return 为验收点 26 预留
	ChangeQty         string //
	BeforeQty         string //
	AfterQty          string //
	Remark            string //
	CreatedBy         string //
	PlatformCreatedBy string //
	CreatedAt         string //
}

// catalogStockMovementsColumns holds the columns for the table catalog_stock_movements.
var catalogStockMovementsColumns = CatalogStockMovementsColumns{
	Id:                "id",
	TenantId:          "tenant_id",
	StoreId:           "store_id",
	SkuId:             "sku_id",
	MovementType:      "movement_type",
	ChangeQty:         "change_qty",
	BeforeQty:         "before_qty",
	AfterQty:          "after_qty",
	Remark:            "remark",
	CreatedBy:         "created_by",
	PlatformCreatedBy: "platform_created_by",
	CreatedAt:         "created_at",
}

// NewCatalogStockMovementsDao creates and returns a new DAO object for table data access.
func NewCatalogStockMovementsDao(handlers ...gdb.ModelHandler) *CatalogStockMovementsDao {
	return &CatalogStockMovementsDao{
		group:    "default",
		table:    "catalog_stock_movements",
		columns:  catalogStockMovementsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CatalogStockMovementsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CatalogStockMovementsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CatalogStockMovementsDao) Columns() CatalogStockMovementsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CatalogStockMovementsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CatalogStockMovementsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CatalogStockMovementsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
