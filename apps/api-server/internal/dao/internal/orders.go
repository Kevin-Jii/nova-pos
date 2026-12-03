// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrdersDao is the data access object for the table orders.
type OrdersDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  OrdersColumns      // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// OrdersColumns defines and stores column names for the table orders.
type OrdersColumns struct {
	Id                  string //
	TenantId            string //
	StoreId             string //
	OrderNo             string //
	OrderType           string // dine_in, takeaway, quick_sale
	FulfillmentType     string // dine_in, takeaway
	DiningSessionId     string //
	MenuPublicationId   string // immutable menu snapshot used to price the order
	Status              string // draft, confirmed, preparing, ready, completed, canceled
	Held                string // parked/held marker, independent from lifecycle status
	GuestCount          string //
	SubtotalAmount      string //
	DiscountAmount      string //
	ServiceChargeAmount string //
	PackagingFeeAmount  string // 打包费，单位分
	TaxAmount           string //
	RoundingAmount      string // minimum currency unit; may be negative
	TotalAmount         string //
	Note                string //
	CreatedBy           string //
	PlatformCreatedBy   string //
	ConfirmedAt         string //
	CompletedAt         string //
	CanceledAt          string //
	CreatedAt           string //
	UpdatedAt           string //
}

// ordersColumns holds the columns for the table orders.
var ordersColumns = OrdersColumns{
	Id:                  "id",
	TenantId:            "tenant_id",
	StoreId:             "store_id",
	OrderNo:             "order_no",
	OrderType:           "order_type",
	FulfillmentType:     "fulfillment_type",
	DiningSessionId:     "dining_session_id",
	MenuPublicationId:   "menu_publication_id",
	Status:              "status",
	Held:                "held",
	GuestCount:          "guest_count",
	SubtotalAmount:      "subtotal_amount",
	DiscountAmount:      "discount_amount",
	ServiceChargeAmount: "service_charge_amount",
	PackagingFeeAmount:  "packaging_fee_amount",
	TaxAmount:           "tax_amount",
	RoundingAmount:      "rounding_amount",
	TotalAmount:         "total_amount",
	Note:                "note",
	CreatedBy:           "created_by",
	PlatformCreatedBy:   "platform_created_by",
	ConfirmedAt:         "confirmed_at",
	CompletedAt:         "completed_at",
	CanceledAt:          "canceled_at",
	CreatedAt:           "created_at",
	UpdatedAt:           "updated_at",
}

// NewOrdersDao creates and returns a new DAO object for table data access.
func NewOrdersDao(handlers ...gdb.ModelHandler) *OrdersDao {
	return &OrdersDao{
		group:    "default",
		table:    "orders",
		columns:  ordersColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrdersDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrdersDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrdersDao) Columns() OrdersColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrdersDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrdersDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *OrdersDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
