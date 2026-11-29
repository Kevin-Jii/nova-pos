package auth

import (
	authAPI "api-server/api/auth"
	"api-server/internal/service/identity"
)

type PublicControllerV1 struct {
	authentication *identity.AuthenticationService
}

type ProtectedControllerV1 struct {
	authentication *identity.AuthenticationService
	authorization  *identity.AuthorizationService
}

// NewPublicV1 构造公开认证模块 v1 控制器，负责登录和刷新令牌。
func NewPublicV1(authentication *identity.AuthenticationService) *PublicControllerV1 {
	return &PublicControllerV1{authentication: authentication}
}

// NewProtectedV1 构造需登录的认证模块 v1 控制器，可选注入授权服务。
func NewProtectedV1(
	authentication *identity.AuthenticationService,
	authorization ...*identity.AuthorizationService,
) *ProtectedControllerV1 {
	controller := &ProtectedControllerV1{authentication: authentication}
	if len(authorization) > 0 {
		controller.authorization = authorization[0]
	}
	return controller
}

var (
	_ authAPI.IAuthPublicV1    = (*PublicControllerV1)(nil)
	_ authAPI.IAuthProtectedV1 = (*ProtectedControllerV1)(nil)
)
