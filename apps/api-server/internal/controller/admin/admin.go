package admin

import (
	adminAPI "api-server/api/admin"
	"api-server/internal/service/identity"
)

type ControllerV1 struct {
	users        *identity.UserManagementService
	roles        *identity.RoleManagementService
	departments  *identity.DepartmentManagementService
	dictionaries *identity.DictionaryManagementService
}

// NewV1 构造租户管理模块 v1 控制器，注入用户、角色、部门和数据字典服务。
func NewV1(users *identity.UserManagementService, roles *identity.RoleManagementService, departments *identity.DepartmentManagementService, dictionaries *identity.DictionaryManagementService) *ControllerV1 {
	return &ControllerV1{users: users, roles: roles, departments: departments, dictionaries: dictionaries}
}

var _ adminAPI.IAdminV1 = (*ControllerV1)(nil)
