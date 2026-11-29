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

// NewV1 构造租户管理模块 v1 控制器，注入用户、角色和部门服务。
func NewV1(users *identity.UserManagementService, roles *identity.RoleManagementService, departments *identity.DepartmentManagementService) *ControllerV1 {
	return &ControllerV1{users: users, roles: roles, departments: departments}
}

var _ adminAPI.IAdminV1 = (*ControllerV1)(nil)
