package model

import "time"

const (
	// PayConfigModeDirect 直连商户模式：租户使用自有微信支付商户号收款。
	PayConfigModeDirect = "direct"
	// PayConfigModeServiceProvider 服务商模式：一期仅预留，配置字段已留特约商户号。
	PayConfigModeServiceProvider = "service_provider"
	// PayConfigStatusEnabled 支付配置已启用，可用于下单。
	PayConfigStatusEnabled = "enabled"
	// PayConfigStatusDisabled 支付配置已停用。
	PayConfigStatusDisabled = "disabled"
)

// TenantPayConfig 是租户微信支付配置的对外视图：只暴露 APIv3 密钥是否已设置，
// 不包含密钥明文或密文。
type TenantPayConfig struct {
	ID           string `json:"id"`
	TenantID     string `json:"tenantId"`
	Mode         string `json:"mode"`
	WxAppID      string `json:"wxAppid"`
	WxMchID      string `json:"wxMchid"`
	WxSubMchID   string `json:"wxSubMchid"`
	CertSerialNo string `json:"certSerialNo"`
	APIV3KeySet  bool   `json:"apiV3KeySet"`
	// APIV2KeySet 表示付款码支付用的 APIv2 密钥是否已设置（只报状态不回显）。
	APIV2KeySet    bool   `json:"apiV2KeySet"`
	PrivateKeyPath string `json:"privateKeyPath"`
	// WxPayPublicKeyID 与 WxPayPublicKeyPath 是微信支付公钥验签模式的成对配置：
	// 两者都填时客户端用公钥验签，都空时走平台证书自动下载模式。
	WxPayPublicKeyID   string    `json:"wxPayPublicKeyId"`
	WxPayPublicKeyPath string    `json:"wxPayPublicKeyPath"`
	NotifyBaseURL      string    `json:"notifyBaseUrl"`
	Status             string    `json:"status"`
	Configured         bool      `json:"configured"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
}

// PayConfigRecord 是租户微信支付配置的仓储记录，含 APIv3 密钥密文，
// 仅限服务层与仓储层内部使用，禁止直接序列化到接口响应或审计快照。
type PayConfigRecord struct {
	ID           string
	TenantID     string
	Mode         string
	WxAppID      string
	WxMchID      string
	WxSubMchID   string
	CertSerialNo string
	APIV3KeyEnc  string
	// APIV2KeyEnc 是付款码支付（微信 v2 接口）签名密钥的密文，与 APIv3 密钥独立。
	APIV2KeyEnc        string
	PrivateKeyPath     string
	WxPayPublicKeyID   string
	WxPayPublicKeyPath string
	NotifyBaseURL      string
	Status             string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// View 生成对外视图：抹掉密钥密文，只保留是否已设置。
func (r PayConfigRecord) View() TenantPayConfig {
	return TenantPayConfig{
		ID:                 r.ID,
		TenantID:           r.TenantID,
		Mode:               r.Mode,
		WxAppID:            r.WxAppID,
		WxMchID:            r.WxMchID,
		WxSubMchID:         r.WxSubMchID,
		CertSerialNo:       r.CertSerialNo,
		APIV3KeySet:        r.APIV3KeyEnc != "",
		APIV2KeySet:        r.APIV2KeyEnc != "",
		PrivateKeyPath:     r.PrivateKeyPath,
		WxPayPublicKeyID:   r.WxPayPublicKeyID,
		WxPayPublicKeyPath: r.WxPayPublicKeyPath,
		NotifyBaseURL:      r.NotifyBaseURL,
		Status:             r.Status,
		Configured:         r.ID != "",
		CreatedAt:          r.CreatedAt,
		UpdatedAt:          r.UpdatedAt,
	}
}
