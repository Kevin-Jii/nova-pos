package v1

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type LoginReq struct {
	g.Meta     `path:"/api/v1/auth/login" tags:"Auth" method:"post" summary:"Sign in"`
	TenantCode string `json:"tenantCode" v:"required|length:1,64"`
	Username   string `json:"username" v:"required|length:1,64"`
	Password   string `json:"password" v:"required|length:1,128"`
	DeviceID   string `json:"deviceId" v:"length:0,128"`
}

type LoginRes struct {
	User   User      `json:"user"`
	Tokens TokenPair `json:"tokens"`
}

type RefreshReq struct {
	g.Meta       `path:"/api/v1/auth/refresh" tags:"Auth" method:"post" summary:"Rotate refresh token"`
	RefreshToken string `json:"refreshToken" v:"required|length:1,256"`
}

type RefreshRes struct {
	Tokens TokenPair `json:"tokens"`
}

type LogoutReq struct {
	g.Meta `path:"/api/v1/auth/logout" tags:"Auth" method:"post" summary:"Revoke current session" security:"Bearer"`
}

type LogoutRes struct {
	LoggedOut bool `json:"loggedOut"`
}

type MeReq struct {
	g.Meta `path:"/api/v1/me" tags:"Current User" method:"get" summary:"Get current user" security:"Bearer"`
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
	g.Meta `path:"/api/v1/me/stores" tags:"Current User" method:"get" summary:"List accessible stores" security:"Bearer"`
}

type MyStoresRes struct {
	Stores []Store `json:"stores"`
}

type MyPermissionsReq struct {
	g.Meta `path:"/api/v1/me/permissions" tags:"Current User" method:"get" summary:"List permissions" security:"Bearer"`
}

type MyPermissionsRes struct {
	Permissions []string `json:"permissions"`
}

type MyMenusReq struct {
	g.Meta `path:"/api/v1/me/menus" tags:"Current User" method:"get" summary:"Get authorized menu tree" security:"Bearer"`
}

type MyMenusRes struct {
	Menus []*MenuNode `json:"menus"`
}

type SelectStoreReq struct {
	g.Meta  `path:"/api/v1/auth/select-store" tags:"Auth" method:"post" summary:"Select an authorized store" security:"Bearer"`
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
