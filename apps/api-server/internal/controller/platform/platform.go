package platform

import (
	platformAPI "api-server/api/platform"
	"api-server/internal/service/identity"
)

type PublicControllerV1 struct {
	authentication *identity.PlatformAuthenticationService
}

type ProtectedControllerV1 struct {
	authentication *identity.PlatformAuthenticationService
	management     *identity.PlatformManagementService
	roles          *identity.RoleManagementService
}

func NewPublicV1(authentication *identity.PlatformAuthenticationService) *PublicControllerV1 {
	return &PublicControllerV1{authentication: authentication}
}

func NewProtectedV1(
	authentication *identity.PlatformAuthenticationService,
	management *identity.PlatformManagementService,
	roles *identity.RoleManagementService,
) *ProtectedControllerV1 {
	return &ProtectedControllerV1{authentication: authentication, management: management, roles: roles}
}

var (
	_ platformAPI.IPublicV1    = (*PublicControllerV1)(nil)
	_ platformAPI.IProtectedV1 = (*ProtectedControllerV1)(nil)
)
