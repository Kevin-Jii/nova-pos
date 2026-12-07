package auth

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

// ExchangeWechatOpenidReq 是小程序 code 换 openid 请求：免登录、不建登录态，
// 仅供 JSAPI 支付前静默换取 openid（顾客点餐全程无需登录）。
type ExchangeWechatOpenidReq struct {
	g.Meta `path:"/public/auth/wechat-openid" tags:"公开点餐" method:"post" summary:"微信 code 换 openid"`
	Code   string `json:"code" v:"required|length:1,128"`
}

type ExchangeWechatOpenidRes struct {
	OpenID string `json:"openid"`
}

type IAuthWechatPublicV1 interface {
	// ExchangeWechatOpenid 用 wx.login 的 code 换取 openid（不签发任何令牌）。
	ExchangeWechatOpenid(context.Context, *ExchangeWechatOpenidReq) (*ExchangeWechatOpenidRes, error)
}
