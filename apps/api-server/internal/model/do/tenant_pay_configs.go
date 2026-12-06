// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TenantPayConfigs is the golang structure of table tenant_pay_configs for DAO operations like Where/Data.
type TenantPayConfigs struct {
	g.Meta         `orm:"table:tenant_pay_configs, do:true"`
	Id             any         //
	TenantId       any         //
	Mode           any         // direct, service_provider
	WxAppid        any         //
	WxMchid        any         //
	WxSubMchid     any         // 服务商模式特约商户号，一期预留
	CertSerialNo   any         // 商户 API 证书序列号
	ApiV3KeyEnc    any         // APIv3 密钥（加密存储）
	PrivateKeyPath any         // 商户私钥文件路径，私钥内容不入库
	NotifyBaseUrl  any         // 支付回调基础域名（HTTPS）
	Status         any         // enabled, disabled
	CreatedAt      *gtime.Time //
	UpdatedAt      *gtime.Time //
}
