package v1

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type LoginReq struct {
	g.Meta   `path:"/api/v1/auth/login" tags:"身份认证" method:"post" summary:"登录"`
	Username string `json:"username" v:"required|length:1,64"`
	Password string `json:"password" v:"required|length:1,128"`
	DeviceID string `json:"deviceId" v:"length:0,128"`
}

type LoginRes struct {
	User   User      `json:"user"`
	Tokens TokenPair `json:"tokens"`
}

type RefreshReq struct {
	g.Meta       `path:"/api/v1/auth/refresh" tags:"身份认证" method:"post" summary:"刷新访问令牌"`
	RefreshToken string `json:"refreshToken" v:"required|length:1,256"`
}

type RefreshRes struct {
	Tokens TokenPair `json:"tokens"`
}

type LogoutReq struct {
	g.Meta `path:"/api/v1/auth/logout" tags:"身份认证" method:"post" summary:"注销当前会话" security:"Bearer"`
}

type LogoutRes struct {
	LoggedOut bool `json:"loggedOut"`
}

type MeReq struct {
	g.Meta `path:"/api/v1/me" tags:"当前用户" method:"get" summary:"获取当前用户" security:"Bearer"`
}

type MeRes struct {
	TenantID    string `json:"tenantId"`
	UserID      string `json:"userId"`
	StoreID     string `json:"storeId,omitempty"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	DataScope   string `json:"dataScope"`
}

type MyStoresReq struct {
	g.Meta `path:"/api/v1/me/stores" tags:"当前用户" method:"get" summary:"查询可访问门店" security:"Bearer"`
}

type MyStoresRes struct {
	Stores []Store `json:"stores"`
}

type MyPermissionsReq struct {
	g.Meta `path:"/api/v1/me/permissions" tags:"当前用户" method:"get" summary:"查询当前用户权限" security:"Bearer"`
}

type MyPermissionsRes struct {
	Permissions []string `json:"permissions"`
}

type MyMenusReq struct {
	g.Meta `path:"/api/v1/me/menus" tags:"当前用户" method:"get" summary:"获取授权菜单树" security:"Bearer"`
}

type MyMenusRes struct {
	Menus []*MenuNode `json:"menus"`
}

type SelectStoreReq struct {
	g.Meta  `path:"/api/v1/auth/select-store" tags:"身份认证" method:"post" summary:"选择已授权门店" security:"Bearer"`
	StoreID string `json:"storeId" v:"required|length:1,64"`
}

type SelectStoreRes struct {
	AccessToken  string    `json:"accessToken"`
	AccessExpiry time.Time `json:"accessExpiry"`
	StoreID      string    `json:"storeId"`
}

type User struct {
	ID          string `json:"id"`
	TenantID    string `json:"tenantId"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
}

type Store struct {
	StoreID string `json:"storeId"`
	Code    string `json:"code"`
	Name    string `json:"name"`
}

type MenuNode struct {
	Code     string      `json:"code"`
	Name     string      `json:"name"`
	Route    string      `json:"route,omitempty"`
	Icon     string      `json:"icon,omitempty"`
	Type     string      `json:"type"`
	Children []*MenuNode `json:"children,omitempty"`
}

type TokenPair struct {
	AccessToken  string    `json:"accessToken"`
	RefreshToken string    `json:"refreshToken"`
	AccessExpiry time.Time `json:"accessExpiry"`
}
