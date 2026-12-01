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
	menus          *identity.MenuCatalogService
	departments    *identity.DepartmentManagementService
	dictionaries   *identity.DictionaryManagementService
}

// NewPublicV1 构造平台公开认证 v1 控制器，负责登录和刷新令牌。
func NewPublicV1(authentication *identity.PlatformAuthenticationService) *PublicControllerV1 {
	return &PublicControllerV1{authentication: authentication}
}

// NewProtectedV1 构造需登录的平台管理 v1 控制器，注入认证、租户、角色、菜单、部门和数据字典服务。
func NewProtectedV1(
	authentication *identity.PlatformAuthenticationService,
	management *identity.PlatformManagementService,
	roles *identity.RoleManagementService,
	menus *identity.MenuCatalogService,
	departments *identity.DepartmentManagementService,
	dictionaries *identity.DictionaryManagementService,
) *ProtectedControllerV1 {
	return &ProtectedControllerV1{authentication: authentication, management: management, roles: roles, menus: menus, departments: departments, dictionaries: dictionaries}
}

var (
	_ platformAPI.IPublicV1    = (*PublicControllerV1)(nil)
	_ platformAPI.IProtectedV1 = (*ProtectedControllerV1)(nil)
)
