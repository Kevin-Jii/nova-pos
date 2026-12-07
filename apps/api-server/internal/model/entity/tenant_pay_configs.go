// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TenantPayConfigs is the golang structure for table tenant_pay_configs.
type TenantPayConfigs struct {
	Id             string      `json:"id"             orm:"id"               ` //
	TenantId       string      `json:"tenantId"       orm:"tenant_id"        ` //
	Mode           string      `json:"mode"           orm:"mode"             ` // direct, service_provider
	WxAppid        string      `json:"wxAppid"        orm:"wx_appid"         ` //
	WxMchid        string      `json:"wxMchid"        orm:"wx_mchid"        `  //
	WxSubMchid     string      `json:"wxSubMchid"     orm:"wx_sub_mchid"     ` // 服务商模式特约商户号，一期预留
	CertSerialNo   string      `json:"certSerialNo"   orm:"cert_serial_no"   ` // 商户 API 证书序列号
	ApiV3KeyEnc    string      `json:"apiV3KeyEnc"    orm:"api_v3_key_enc"   ` // APIv3 密钥（加密存储）
	PrivateKeyPath string      `json:"privateKeyPath" orm:"private_key_path" ` // 商户私钥文件路径，私钥内容不入库
	NotifyBaseUrl  string      `json:"notifyBaseUrl"  orm:"notify_base_url"  ` // 支付回调基础域名（HTTPS）
	Status         string      `json:"status"         orm:"status"           ` // enabled, disabled
	CreatedAt      *gtime.Time `json:"createdAt"      orm:"created_at"       ` //
	UpdatedAt      *gtime.Time `json:"updatedAt"      orm:"updated_at"       ` //
}
