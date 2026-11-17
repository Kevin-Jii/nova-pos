package admin

import (
	adminAPI "api-server/api/admin"
	"api-server/internal/service/identity"
)

type ControllerV1 struct {
	users *identity.UserManagementService
	roles *identity.RoleManagementService
}

func NewV1(users *identity.UserManagementService, roles *identity.RoleManagementService) *ControllerV1 {
	return &ControllerV1{users: users, roles: roles}
}

var _ adminAPI.IAdminV1 = (*ControllerV1)(nil)
