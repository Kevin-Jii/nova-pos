// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// PaymentAttemptsDao is the data access object for the table payment_attempts.
type PaymentAttemptsDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  PaymentAttemptsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// PaymentAttemptsColumns defines and stores column names for the table payment_attempts.
type PaymentAttemptsColumns struct {
	Id                    string //
	TenantId              string //
	StoreId               string //
	PaymentIntentId       string //
	Channel               string // cash, wechat_jsapi
	OutTradeNo            string // 商户订单号（通道侧），现金为空
	PrepayId              string //
	ExternalTransactionId string // 微信交易号
	PayerOpenid           string //
	AmountCents           string // 本次尝试金额（分），现金为空、取 intent 金额
	NotifyDigest          string // 最近一次支付回调解密报文（审计留存）
	AttemptNo             string //
	Status                string // processing, succeeded, failed, closed
	FailureReason         string //
	StartedAt             string //
	FinishedAt            string //
	CreatedAt             string //
}

// paymentAttemptsColumns holds the columns for the table payment_attempts.
var paymentAttemptsColumns = PaymentAttemptsColumns{
	Id:                    "id",
	TenantId:              "tenant_id",
	StoreId:               "store_id",
	PaymentIntentId:       "payment_intent_id",
	Channel:               "channel",
	OutTradeNo:            "out_trade_no",
	PrepayId:              "prepay_id",
	ExternalTransactionId: "external_transaction_id",
	PayerOpenid:           "payer_openid",
	AmountCents:           "amount_cents",
	NotifyDigest:          "notify_digest",
	AttemptNo:             "attempt_no",
	Status:                "status",
	FailureReason:         "failure_reason",
	StartedAt:             "started_at",
	FinishedAt:            "finished_at",
	CreatedAt:             "created_at",
}

// NewPaymentAttemptsDao creates and returns a new DAO object for table data access.
func NewPaymentAttemptsDao(handlers ...gdb.ModelHandler) *PaymentAttemptsDao {
	return &PaymentAttemptsDao{
		group:    "default",
		table:    "payment_attempts",
		columns:  paymentAttemptsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *PaymentAttemptsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *PaymentAttemptsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *PaymentAttemptsDao) Columns() PaymentAttemptsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *PaymentAttemptsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *PaymentAttemptsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *PaymentAttemptsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
