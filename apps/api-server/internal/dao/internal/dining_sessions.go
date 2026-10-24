// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DiningSessionsDao is the data access object for the table dining_sessions.
type DiningSessionsDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  DiningSessionsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// DiningSessionsColumns defines and stores column names for the table dining_sessions.
type DiningSessionsColumns struct {
	Id            string //
	TenantId      string //
	StoreId       string //
	TableId       string //
	GuestCount    string //
	Status        string // open, closed, canceled
	ActiveTableId string //
	OpenedBy      string //
	OpenedAt      string //
	ClosedBy      string //
	ClosedAt      string //
	Note          string //
	CreatedAt     string //
	UpdatedAt     string //
}

// diningSessionsColumns holds the columns for the table dining_sessions.
var diningSessionsColumns = DiningSessionsColumns{
	Id:            "id",
	TenantId:      "tenant_id",
	StoreId:       "store_id",
	TableId:       "table_id",
	GuestCount:    "guest_count",
	Status:        "status",
	ActiveTableId: "active_table_id",
	OpenedBy:      "opened_by",
	OpenedAt:      "opened_at",
	ClosedBy:      "closed_by",
	ClosedAt:      "closed_at",
	Note:          "note",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
}

// NewDiningSessionsDao creates and returns a new DAO object for table data access.
func NewDiningSessionsDao(handlers ...gdb.ModelHandler) *DiningSessionsDao {
	return &DiningSessionsDao{
		group:    "default",
		table:    "dining_sessions",
		columns:  diningSessionsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DiningSessionsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DiningSessionsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DiningSessionsDao) Columns() DiningSessionsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DiningSessionsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DiningSessionsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DiningSessionsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
