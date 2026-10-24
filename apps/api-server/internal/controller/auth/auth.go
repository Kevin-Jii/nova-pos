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

func NewPublicV1(authentication *identity.AuthenticationService) *PublicControllerV1 {
	return &PublicControllerV1{authentication: authentication}
}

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
