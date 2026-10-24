// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// IdempotencyRequestsDao is the data access object for the table idempotency_requests.
type IdempotencyRequestsDao struct {
	table    string                     // table is the underlying table name of the DAO.
	group    string                     // group is the database configuration group name of the current DAO.
	columns  IdempotencyRequestsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler         // handlers for customized model modification.
}

// IdempotencyRequestsColumns defines and stores column names for the table idempotency_requests.
type IdempotencyRequestsColumns struct {
	Id             string //
	TenantId       string //
	StoreId        string //
	Operation      string //
	RequestId      string //
	RequestSha256  string //
	Status         string // processing, completed, failed
	LeaseOwner     string //
	LeaseExpiresAt string //
	ResourceType   string //
	ResourceId     string //
	ResponseCode   string //
	ResponseBody   string //
	ExpiresAt      string //
	CreatedAt      string //
	UpdatedAt      string //
}

// idempotencyRequestsColumns holds the columns for the table idempotency_requests.
var idempotencyRequestsColumns = IdempotencyRequestsColumns{
	Id:             "id",
	TenantId:       "tenant_id",
	StoreId:        "store_id",
	Operation:      "operation",
	RequestId:      "request_id",
	RequestSha256:  "request_sha256",
	Status:         "status",
	LeaseOwner:     "lease_owner",
	LeaseExpiresAt: "lease_expires_at",
	ResourceType:   "resource_type",
	ResourceId:     "resource_id",
	ResponseCode:   "response_code",
	ResponseBody:   "response_body",
	ExpiresAt:      "expires_at",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
}

// NewIdempotencyRequestsDao creates and returns a new DAO object for table data access.
func NewIdempotencyRequestsDao(handlers ...gdb.ModelHandler) *IdempotencyRequestsDao {
	return &IdempotencyRequestsDao{
		group:    "default",
		table:    "idempotency_requests",
		columns:  idempotencyRequestsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *IdempotencyRequestsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *IdempotencyRequestsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *IdempotencyRequestsDao) Columns() IdempotencyRequestsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *IdempotencyRequestsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *IdempotencyRequestsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *IdempotencyRequestsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
