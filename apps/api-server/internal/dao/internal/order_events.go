// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderEventsDao is the data access object for the table order_events.
type OrderEventsDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  OrderEventsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// OrderEventsColumns defines and stores column names for the table order_events.
type OrderEventsColumns struct {
	Id              string //
	TenantId        string //
	StoreId         string //
	OrderId         string //
	SequenceNo      string //
	EventType       string //
	FromStatus      string //
	ToStatus        string //
	ActorUserId     string //
	PlatformActorId string //
	RequestId       string //
	Payload         string //
	CreatedAt       string //
}

// orderEventsColumns holds the columns for the table order_events.
var orderEventsColumns = OrderEventsColumns{
	Id:              "id",
	TenantId:        "tenant_id",
	StoreId:         "store_id",
	OrderId:         "order_id",
	SequenceNo:      "sequence_no",
	EventType:       "event_type",
	FromStatus:      "from_status",
	ToStatus:        "to_status",
	ActorUserId:     "actor_user_id",
	PlatformActorId: "platform_actor_id",
	RequestId:       "request_id",
	Payload:         "payload",
	CreatedAt:       "created_at",
}

// NewOrderEventsDao creates and returns a new DAO object for table data access.
func NewOrderEventsDao(handlers ...gdb.ModelHandler) *OrderEventsDao {
	return &OrderEventsDao{
		group:    "default",
		table:    "order_events",
		columns:  orderEventsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderEventsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderEventsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderEventsDao) Columns() OrderEventsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderEventsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderEventsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *OrderEventsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
