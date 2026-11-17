package v1

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type LoginReq struct {
	g.Meta   `path:"/api/v1/platform/auth/login" tags:"平台身份认证" method:"post" summary:"平台管理员登录"`
	Username string `json:"username" v:"required|length:1,64"`
	Password string `json:"password" v:"required|length:1,128"`
	DeviceID string `json:"deviceId" v:"length:0,128"`
}

type LoginRes struct {
	Admin  Admin     `json:"admin"`
	Tokens TokenPair `json:"tokens"`
}

type RefreshReq struct {
	g.Meta       `path:"/api/v1/platform/auth/refresh" tags:"平台身份认证" method:"post" summary:"刷新平台访问令牌"`
	RefreshToken string `json:"refreshToken" v:"required|length:1,256"`
}

type RefreshRes struct {
	Tokens TokenPair `json:"tokens"`
}

type LogoutReq struct {
	g.Meta `path:"/api/v1/platform/auth/logout" tags:"平台身份认证" method:"post" summary:"注销平台会话" security:"PlatformBearer"`
}

type LogoutRes struct {
	LoggedOut bool `json:"loggedOut"`
}

type MeReq struct {
	g.Meta `path:"/api/v1/platform/me" tags:"平台当前账号" method:"get" summary:"获取当前平台管理员" security:"PlatformBearer"`
}

type MeRes Admin

type Admin struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
}

type TokenPair struct {
	AccessToken  string    `json:"accessToken"`
	RefreshToken string    `json:"refreshToken"`
	AccessExpiry time.Time `json:"accessExpiry"`
}
