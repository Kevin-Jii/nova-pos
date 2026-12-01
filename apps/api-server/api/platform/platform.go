package platform

import (
	"context"

	"api-server/api/platform/v1"
)

type IPublicV1 interface {
	// Login 校验平台管理员账号密码并签发令牌。
	Login(context.Context, *v1.LoginReq) (*v1.LoginRes, error)
	// Refresh 使用刷新令牌换取新的平台访问令牌对。
	Refresh(context.Context, *v1.RefreshReq) (*v1.RefreshRes, error)
}

type IProtectedV1 interface {
	// Logout 注销当前平台管理员会话。
	Logout(context.Context, *v1.LogoutReq) (*v1.LogoutRes, error)
	// Me 返回当前登录的平台管理员资料。
	Me(context.Context, *v1.MeReq) (*v1.MeRes, error)
	// ListTenants 分页查询平台可管理的租户列表，支持关键字和状态过滤。
	ListTenants(context.Context, *v1.ListTenantsReq) (*v1.ListTenantsRes, error)
	// GetTenant 获取当前目标租户的详情。
	GetTenant(context.Context, *v1.GetTenantReq) (*v1.GetTenantRes, error)
	// ListTenantUsers 在当前目标租户下分页查询用户，支持关键字和状态过滤。
	ListTenantUsers(context.Context, *v1.ListTenantUsersReq) (*v1.ListTenantUsersRes, error)
	// GetTenantUser 获取目标租户中指定用户的详情。
	GetTenantUser(context.Context, *v1.GetTenantUserReq) (*v1.GetTenantUserRes, error)
	// CreateTenantUser 在目标租户下创建用户。
	CreateTenantUser(context.Context, *v1.CreateTenantUserReq) (*v1.CreateTenantUserRes, error)
	// UpdateTenantUser 更新目标租户中的用户资料和部门。
	UpdateTenantUser(context.Context, *v1.UpdateTenantUserReq) (*v1.UpdateTenantUserRes, error)
	// SetTenantUserStatus 更新目标租户中的用户启用状态。
	SetTenantUserStatus(context.Context, *v1.SetTenantUserStatusReq) (*v1.SetTenantUserStatusRes, error)
	// ResetTenantUserPassword 重置目标租户用户密码，并撤销其现有会话。
	ResetTenantUserPassword(context.Context, *v1.ResetTenantUserPasswordReq) (*v1.ResetTenantUserPasswordRes, error)
	// ReplaceTenantUserRoles 整表替换目标租户用户的角色。
	ReplaceTenantUserRoles(context.Context, *v1.ReplaceTenantUserRolesReq) (*v1.ReplaceTenantUserRolesRes, error)
	// ReplaceTenantUserStores 整表替换目标租户用户可访问的门店。
	ReplaceTenantUserStores(context.Context, *v1.ReplaceTenantUserStoresReq) (*v1.ReplaceTenantUserStoresRes, error)
	// ListTenantRoleOptions 列出目标租户下的可选角色。
	ListTenantRoleOptions(context.Context, *v1.ListTenantRoleOptionsReq) (*v1.ListTenantRoleOptionsRes, error)
	// ListTenantStoreOptions 列出目标租户下的可选门店。
	ListTenantStoreOptions(context.Context, *v1.ListTenantStoreOptionsReq) (*v1.ListTenantStoreOptionsRes, error)
	// CreateTenant 创建租户，并同时创建其首家门店。
	CreateTenant(context.Context, *v1.CreateTenantReq) (*v1.CreateTenantRes, error)
	// UpdateTenant 更新租户名称。
	UpdateTenant(context.Context, *v1.UpdateTenantReq) (*v1.UpdateTenantRes, error)
	// SetTenantStatus 更新租户启用状态。
	SetTenantStatus(context.Context, *v1.SetTenantStatusReq) (*v1.SetTenantStatusRes, error)
	// ListTenantStores 列出目标租户下的门店。
	ListTenantStores(context.Context, *v1.ListTenantStoresReq) (*v1.ListTenantStoresRes, error)
	// CreateTenantStore 在目标租户下创建门店。
	CreateTenantStore(context.Context, *v1.CreateTenantStoreReq) (*v1.CreateTenantStoreRes, error)
	// UpdateTenantStore 更新目标租户下的门店信息。
	UpdateTenantStore(context.Context, *v1.UpdateTenantStoreReq) (*v1.UpdateTenantStoreRes, error)
	// SetTenantStoreStatus 更新目标租户下的门店状态。
	SetTenantStoreStatus(context.Context, *v1.SetTenantStoreStatusReq) (*v1.SetTenantStoreStatusRes, error)
	// ListTenantRoles 在目标租户下分页查询角色。
	ListTenantRoles(context.Context, *v1.ListTenantRolesReq) (*v1.ListTenantRolesRes, error)
	// GetTenantRole 获取目标租户中指定角色的详情。
	GetTenantRole(context.Context, *v1.GetTenantRoleReq) (*v1.GetTenantRoleRes, error)
	// CreateTenantRole 在目标租户下创建角色；未传菜单时自动关联菜单。
	CreateTenantRole(context.Context, *v1.CreateTenantRoleReq) (*v1.CreateTenantRoleRes, error)
	// UpdateTenantRole 更新目标租户中角色的名称和数据范围。
	UpdateTenantRole(context.Context, *v1.UpdateTenantRoleReq) (*v1.UpdateTenantRoleRes, error)
	// SetTenantRoleStatus 更新目标租户中角色的启用状态。
	SetTenantRoleStatus(context.Context, *v1.SetTenantRoleStatusReq) (*v1.SetTenantRoleStatusRes, error)
	// ReplaceTenantRoleGrants 整表替换目标租户角色的权限和菜单；未传菜单时自动关联。
	ReplaceTenantRoleGrants(context.Context, *v1.ReplaceTenantRoleGrantsReq) (*v1.ReplaceTenantRoleGrantsRes, error)
	// ListTenantRoleMembers 分页列出目标租户中指定角色的成员。
	ListTenantRoleMembers(context.Context, *v1.ListTenantRoleMembersReq) (*v1.ListTenantRoleMembersRes, error)
	// ListTenantRoleMemberCandidates 分页列出可加入目标租户指定角色的候选人。
	ListTenantRoleMemberCandidates(context.Context, *v1.ListTenantRoleMemberCandidatesReq) (*v1.ListTenantRoleMemberCandidatesRes, error)
	// AddTenantRoleMember 将用户加入目标租户的指定角色。
	AddTenantRoleMember(context.Context, *v1.AddTenantRoleMemberReq) (*v1.AddTenantRoleMemberRes, error)
	// RemoveTenantRoleMember 将用户移出目标租户的指定角色。
	RemoveTenantRoleMember(context.Context, *v1.RemoveTenantRoleMemberReq) (*v1.RemoveTenantRoleMemberRes, error)
	// GetTenantPermissionTree 返回目标租户的权限与菜单树，供角色授权使用。
	GetTenantPermissionTree(context.Context, *v1.GetTenantPermissionTreeReq) (*v1.GetTenantPermissionTreeRes, error)
	// MyMenus 返回当前平台管理员可访问的平台菜单。
	MyMenus(context.Context, *v1.MyMenusReq) (*v1.MyMenusRes, error)
	// ListMenus 返回完整菜单树，供平台菜单管理使用。
	ListMenus(context.Context, *v1.ListMenusReq) (*v1.ListMenusRes, error)
	// ListMenuPermissionOptions 返回菜单可绑定的权限选项。
	ListMenuPermissionOptions(context.Context, *v1.ListMenuPermissionOptionsReq) (*v1.ListMenuPermissionOptionsRes, error)
	// CreateMenu 创建平台菜单项。
	CreateMenu(context.Context, *v1.CreateMenuReq) (*v1.CreateMenuRes, error)
	// UpdateMenu 更新平台菜单项。
	UpdateMenu(context.Context, *v1.UpdateMenuReq) (*v1.UpdateMenuRes, error)
	// DeleteMenu 删除指定平台菜单项。
	DeleteMenu(context.Context, *v1.DeleteMenuReq) (*v1.DeleteMenuRes, error)
	// ListTenantDepartments 列出目标租户下的部门。
	ListTenantDepartments(context.Context, *v1.ListTenantDepartmentsReq) (*v1.ListTenantDepartmentsRes, error)
	// GetTenantDepartment 获取目标租户中指定部门的详情。
	GetTenantDepartment(context.Context, *v1.GetTenantDepartmentReq) (*v1.GetTenantDepartmentRes, error)
	// CreateTenantDepartment 在目标租户下创建部门。
	CreateTenantDepartment(context.Context, *v1.CreateTenantDepartmentReq) (*v1.CreateTenantDepartmentRes, error)
	// UpdateTenantDepartment 更新目标租户中的部门信息。
	UpdateTenantDepartment(context.Context, *v1.UpdateTenantDepartmentReq) (*v1.UpdateTenantDepartmentRes, error)
	// SetTenantDepartmentStatus 更新目标租户中部门的启用状态。
	SetTenantDepartmentStatus(context.Context, *v1.SetTenantDepartmentStatusReq) (*v1.SetTenantDepartmentStatusRes, error)
	// DeleteTenantDepartment 删除目标租户中的指定部门。
	DeleteTenantDepartment(context.Context, *v1.DeleteTenantDepartmentReq) (*v1.DeleteTenantDepartmentRes, error)
	// ListTenantDictionaryTypes 分页查询目标租户字典类型。
	ListTenantDictionaryTypes(context.Context, *v1.ListTenantDictionaryTypesReq) (*v1.ListTenantDictionaryTypesRes, error)
	// GetTenantDictionaryType 获取目标租户中指定字典类型的详情。
	GetTenantDictionaryType(context.Context, *v1.GetTenantDictionaryTypeReq) (*v1.GetTenantDictionaryTypeRes, error)
	// CreateTenantDictionaryType 在目标租户下创建字典类型。
	CreateTenantDictionaryType(context.Context, *v1.CreateTenantDictionaryTypeReq) (*v1.CreateTenantDictionaryTypeRes, error)
	// UpdateTenantDictionaryType 更新目标租户中的字典类型信息。
	UpdateTenantDictionaryType(context.Context, *v1.UpdateTenantDictionaryTypeReq) (*v1.UpdateTenantDictionaryTypeRes, error)
	// SetTenantDictionaryTypeStatus 更新目标租户中字典类型的启用状态。
	SetTenantDictionaryTypeStatus(context.Context, *v1.SetTenantDictionaryTypeStatusReq) (*v1.SetTenantDictionaryTypeStatusRes, error)
	// DeleteTenantDictionaryType 删除目标租户中的指定字典类型。
	DeleteTenantDictionaryType(context.Context, *v1.DeleteTenantDictionaryTypeReq) (*v1.DeleteTenantDictionaryTypeRes, error)
	// ListTenantDictionaryItems 分页查询目标租户指定字典类型下的字典项。
	ListTenantDictionaryItems(context.Context, *v1.ListTenantDictionaryItemsReq) (*v1.ListTenantDictionaryItemsRes, error)
	// GetTenantDictionaryItem 获取目标租户中指定字典项的详情。
	GetTenantDictionaryItem(context.Context, *v1.GetTenantDictionaryItemReq) (*v1.GetTenantDictionaryItemRes, error)
	// CreateTenantDictionaryItem 在目标租户指定字典类型下创建字典项。
	CreateTenantDictionaryItem(context.Context, *v1.CreateTenantDictionaryItemReq) (*v1.CreateTenantDictionaryItemRes, error)
	// UpdateTenantDictionaryItem 更新目标租户中的字典项信息。
	UpdateTenantDictionaryItem(context.Context, *v1.UpdateTenantDictionaryItemReq) (*v1.UpdateTenantDictionaryItemRes, error)
	// SetTenantDictionaryItemStatus 更新目标租户中字典项的启用状态。
	SetTenantDictionaryItemStatus(context.Context, *v1.SetTenantDictionaryItemStatusReq) (*v1.SetTenantDictionaryItemStatusRes, error)
	// DeleteTenantDictionaryItem 删除目标租户中的指定字典项。
	DeleteTenantDictionaryItem(context.Context, *v1.DeleteTenantDictionaryItemReq) (*v1.DeleteTenantDictionaryItemRes, error)
	// GetTenantDictionary 按类型编码查询目标租户的单个启用字典。
	GetTenantDictionary(context.Context, *v1.GetTenantDictionaryReq) (*v1.GetTenantDictionaryRes, error)
	// ListTenantDictionaries 按多个类型编码批量查询目标租户的启用字典。
	ListTenantDictionaries(context.Context, *v1.ListTenantDictionariesReq) (*v1.ListTenantDictionariesRes, error)
	// QueryTenantDictionaries 以请求体传入多个类型编码批量查询目标租户的启用字典。
	QueryTenantDictionaries(context.Context, *v1.QueryTenantDictionariesReq) (*v1.QueryTenantDictionariesRes, error)
}
