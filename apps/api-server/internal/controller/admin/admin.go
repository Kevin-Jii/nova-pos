package admin

import (
	adminAPI "api-server/api/admin"
	"api-server/internal/service/identity"
)

type ControllerV1 struct {
	users       *identity.UserManagementService
	roles       *identity.RoleManagementService
	departments *identity.DepartmentManagementService
}

func NewV1(users *identity.UserManagementService, roles *identity.RoleManagementService, departments *identity.DepartmentManagementService) *ControllerV1 {
	return &ControllerV1{users: users, roles: roles, departments: departments}
}

var _ adminAPI.IAdminV1 = (*ControllerV1)(nil)
