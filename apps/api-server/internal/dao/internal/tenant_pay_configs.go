// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TenantPayConfigsDao is the data access object for the table tenant_pay_configs.
type TenantPayConfigsDao struct {
	table    string                  // table is the underlying table name of the DAO.
	group    string                  // group is the database configuration group name of the current DAO.
	columns  TenantPayConfigsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler      // handlers for customized model modification.
}

// TenantPayConfigsColumns defines and stores column names for the table tenant_pay_configs.
type TenantPayConfigsColumns struct {
	Id             string //
	TenantId       string //
	Mode           string // direct, service_provider
	WxAppid        string //
	WxMchid        string //
	WxSubMchid     string // 服务商模式特约商户号，一期预留
	CertSerialNo   string // 商户 API 证书序列号
	ApiV3KeyEnc    string // APIv3 密钥（加密存储）
	PrivateKeyPath string // 商户私钥文件路径，私钥内容不入库
	NotifyBaseUrl  string // 支付回调基础域名（HTTPS）
	Status         string // enabled, disabled
	CreatedAt      string //
	UpdatedAt      string //
}

// tenantPayConfigsColumns holds the columns for the table tenant_pay_configs.
var tenantPayConfigsColumns = TenantPayConfigsColumns{
	Id:             "id",
	TenantId:       "tenant_id",
	Mode:           "mode",
	WxAppid:        "wx_appid",
	WxMchid:        "wx_mchid",
	WxSubMchid:     "wx_sub_mchid",
	CertSerialNo:   "cert_serial_no",
	ApiV3KeyEnc:    "api_v3_key_enc",
	PrivateKeyPath: "private_key_path",
	NotifyBaseUrl:  "notify_base_url",
	Status:         "status",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
}

// NewTenantPayConfigsDao creates and returns a new DAO object for table data access.
func NewTenantPayConfigsDao(handlers ...gdb.ModelHandler) *TenantPayConfigsDao {
	return &TenantPayConfigsDao{
		group:    "default",
		table:    "tenant_pay_configs",
		columns:  tenantPayConfigsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *TenantPayConfigsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *TenantPayConfigsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *TenantPayConfigsDao) Columns() TenantPayConfigsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *TenantPayConfigsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *TenantPayConfigsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *TenantPayConfigsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
