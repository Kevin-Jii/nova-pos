// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CatalogSkusDao is the data access object for the table catalog_skus.
type CatalogSkusDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  CatalogSkusColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// CatalogSkusColumns defines and stores column names for the table catalog_skus.
type CatalogSkusColumns struct {
	Id            string //
	TenantId      string //
	ProductId     string //
	Code          string //
	Name          string //
	QuantityValue string // 数量值，如 80（克）；0 表示未设置
	UnitId        string // SKU 单位 ID，空为继承商品单位
	UnitName      string // SKU 单位名称快照，如 克/瓶/杯
	Barcode       string //
	PriceAmount   string // minimum currency unit
	CostAmount    string // minimum currency unit
	IsDefault     string //
	SortOrder     string //
	Status        string // 1 active, 2 disabled
	CreatedAt     string //
	UpdatedAt     string //
}

// catalogSkusColumns holds the columns for the table catalog_skus.
var catalogSkusColumns = CatalogSkusColumns{
	Id:            "id",
	TenantId:      "tenant_id",
	ProductId:     "product_id",
	Code:          "code",
	Name:          "name",
	QuantityValue: "quantity_value",
	UnitId:        "unit_id",
	UnitName:      "unit_name",
	Barcode:       "barcode",
	PriceAmount:   "price_amount",
	CostAmount:    "cost_amount",
	IsDefault:     "is_default",
	SortOrder:     "sort_order",
	Status:        "status",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
}

// NewCatalogSkusDao creates and returns a new DAO object for table data access.
func NewCatalogSkusDao(handlers ...gdb.ModelHandler) *CatalogSkusDao {
	return &CatalogSkusDao{
		group:    "default",
		table:    "catalog_skus",
		columns:  catalogSkusColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *CatalogSkusDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *CatalogSkusDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *CatalogSkusDao) Columns() CatalogSkusColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *CatalogSkusDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *CatalogSkusDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *CatalogSkusDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
