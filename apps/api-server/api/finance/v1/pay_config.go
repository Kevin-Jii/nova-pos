package v1

import (
	"api-server/internal/model"
	"github.com/gogf/gf/v2/frame/g"
)

type GetWechatPayConfigReq struct {
	g.Meta  `path:"/stores/{storeId}/pay-config/wechat" tags:"支付配置" method:"get" summary:"查询租户微信支付配置" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
}
type GetWechatPayConfigRes model.TenantPayConfig

type SaveWechatPayConfigReq struct {
	g.Meta         `path:"/stores/{storeId}/pay-config/wechat" tags:"支付配置" method:"put" summary:"保存租户微信支付配置" security:"Bearer"`
	StoreID        string `json:"storeId" in:"path" v:"required|length:1,26"`
	Mode           string `json:"mode" v:"required|in:direct,service_provider"`
	WxAppID        string `json:"wxAppid" v:"length:0,32"`
	WxMchID        string `json:"wxMchid" v:"length:0,32"`
	WxSubMchID     string `json:"wxSubMchid" v:"length:0,32"`
	CertSerialNo   string `json:"certSerialNo" v:"length:0,64"`
	APIV3Key       string `json:"apiV3Key" v:"length:0,64"`
	APIV2Key       string `json:"apiV2Key" v:"length:0,64#APIv2 密钥长度不能超过64个字符"`
	PrivateKeyPath string `json:"privateKeyPath" v:"length:0,255"`
	WxPayPublicKeyID   string `json:"wxPayPublicKeyId" v:"length:0,64#微信支付公钥ID长度不能超过64个字符"`
	WxPayPublicKeyPath string `json:"wxPayPublicKeyPath" v:"length:0,255#微信支付公钥文件路径长度不能超过255个字符"`
	NotifyBaseURL  string `json:"notifyBaseUrl" v:"length:0,255"`
	Status         string `json:"status" v:"required|in:enabled,disabled"`
}
type SaveWechatPayConfigRes model.TenantPayConfig
