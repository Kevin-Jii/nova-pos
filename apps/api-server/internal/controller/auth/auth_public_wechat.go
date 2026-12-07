package auth

import (
	"context"
	"sync"

	authAPI "api-server/api/auth"
	"api-server/internal/consts"
)

// WechatOpenidProvider 是 code 换 openid 的微信服务端能力（wechatmini.Client 实现）。
type WechatOpenidProvider interface {
	Code2Session(context.Context, string) (string, error)
}

var (
	wechatOpenidMu       sync.RWMutex
	wechatOpenidProvider WechatOpenidProvider
)

// SetWechatOpenidProvider 注入小程序服务端客户端（与 dining 的小程序码注入同一
// 时机：配置了 NOVA_WX_MINI_* 时由 cmd 装配）；未注入时换取接口明确报未配置。
func SetWechatOpenidProvider(provider WechatOpenidProvider) {
	wechatOpenidMu.Lock()
	defer wechatOpenidMu.Unlock()
	wechatOpenidProvider = provider
}

// PublicWechatControllerV1 是顾客侧微信公开控制器（免登录）。
type PublicWechatControllerV1 struct{}

// NewPublicWechatV1 构造顾客侧微信公开控制器。
func NewPublicWechatV1() *PublicWechatControllerV1 {
	return &PublicWechatControllerV1{}
}

var _ authAPI.IAuthWechatPublicV1 = (*PublicWechatControllerV1)(nil)

// ExchangeWechatOpenid 用 wx.login 的 code 静默换取 openid，不创建任何登录态、
// 不签发令牌：顾客点餐免登录，openid 只用于 JSAPI 支付。
func (c *PublicWechatControllerV1) ExchangeWechatOpenid(ctx context.Context, req *authAPI.ExchangeWechatOpenidReq) (*authAPI.ExchangeWechatOpenidRes, error) {
	wechatOpenidMu.RLock()
	provider := wechatOpenidProvider
	wechatOpenidMu.RUnlock()
	if provider == nil {
		return nil, fail(consts.CodeInternal, "小程序凭据未配置，无法换取 openid")
	}
	openid, err := provider.Code2Session(ctx, req.Code)
	if err != nil {
		return nil, err
	}
	return &authAPI.ExchangeWechatOpenidRes{OpenID: openid}, nil
}
