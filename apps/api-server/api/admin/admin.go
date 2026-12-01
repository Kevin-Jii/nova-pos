package admin

import (
	"api-server/api/admin/v1"
	"context"
)

type IAdminV1 interface {
	// ListUsers 分页查询本租户用户，支持关键字和状态过滤。
	ListUsers(context.Context, *v1.ListUsersReq) (*v1.ListUsersRes, error)
	// GetUser 获取指定用户详情。
	GetUser(context.Context, *v1.GetUserReq) (*v1.GetUserRes, error)
	// CreateUser 创建用户，并设置角色、门店和部门。
	CreateUser(context.Context, *v1.CreateUserReq) (*v1.CreateUserRes, error)
	// UpdateUser 更新用户资料和所属部门。
	UpdateUser(context.Context, *v1.UpdateUserReq) (*v1.UpdateUserRes, error)
	// SetUserStatus 更新用户启用状态。
	SetUserStatus(context.Context, *v1.SetUserStatusReq) (*v1.SetUserStatusRes, error)
	// ResetUserPassword 重置用户密码，并撤销其现有会话。
	ResetUserPassword(context.Context, *v1.ResetUserPasswordReq) (*v1.ResetUserPasswordRes, error)
	// ReplaceUserRoles 整表替换用户的角色列表。
	ReplaceUserRoles(context.Context, *v1.ReplaceUserRolesReq) (*v1.ReplaceUserRolesRes, error)
	// ReplaceUserStores 整表替换用户可访问的门店。
	ReplaceUserStores(context.Context, *v1.ReplaceUserStoresReq) (*v1.ReplaceUserStoresRes, error)
	// ListRoleOptions 返回可选角色列表。
	ListRoleOptions(context.Context, *v1.ListRoleOptionsReq) (*v1.ListRoleOptionsRes, error)
	// ListStoreOptions 返回可选门店列表。
	ListStoreOptions(context.Context, *v1.ListStoreOptionsReq) (*v1.ListStoreOptionsRes, error)
	// ListRoles 分页查询角色，支持关键字和状态过滤。
	ListRoles(context.Context, *v1.ListRolesReq) (*v1.ListRolesRes, error)
	// GetRole 获取指定角色详情。
	GetRole(context.Context, *v1.GetRoleReq) (*v1.GetRoleRes, error)
	// CreateRole 创建角色；未传菜单时自动关联菜单。
	CreateRole(context.Context, *v1.CreateRoleReq) (*v1.CreateRoleRes, error)
	// UpdateRole 更新角色名称和数据范围。
	UpdateRole(context.Context, *v1.UpdateRoleReq) (*v1.UpdateRoleRes, error)
	// SetRoleStatus 更新角色启用状态。
	SetRoleStatus(context.Context, *v1.SetRoleStatusReq) (*v1.SetRoleStatusRes, error)
	// ReplaceRoleGrants 整表替换角色的权限和菜单；未传菜单时自动关联。
	ReplaceRoleGrants(context.Context, *v1.ReplaceRoleGrantsReq) (*v1.ReplaceRoleGrantsRes, error)
	// ListRoleMembers 分页列出角色成员。
	ListRoleMembers(context.Context, *v1.ListRoleMembersReq) (*v1.ListRoleMembersRes, error)
	// ListRoleMemberCandidates 分页列出可加入该角色的候选人。
	ListRoleMemberCandidates(context.Context, *v1.ListRoleMemberCandidatesReq) (*v1.ListRoleMemberCandidatesRes, error)
	// AddRoleMember 将用户加入指定角色。
	AddRoleMember(context.Context, *v1.AddRoleMemberReq) (*v1.AddRoleMemberRes, error)
	// RemoveRoleMember 将用户移出指定角色。
	RemoveRoleMember(context.Context, *v1.RemoveRoleMemberReq) (*v1.RemoveRoleMemberRes, error)
	// GetPermissionTree 返回权限与菜单树，供角色授权使用。
	GetPermissionTree(context.Context, *v1.GetPermissionTreeReq) (*v1.GetPermissionTreeRes, error)
	// ListDepartments 列出本租户部门。
	ListDepartments(context.Context, *v1.ListDepartmentsReq) (*v1.ListDepartmentsRes, error)
	// GetDepartment 获取指定部门详情。
	GetDepartment(context.Context, *v1.GetDepartmentReq) (*v1.GetDepartmentRes, error)
	// CreateDepartment 创建部门。
	CreateDepartment(context.Context, *v1.CreateDepartmentReq) (*v1.CreateDepartmentRes, error)
	// UpdateDepartment 更新部门信息。
	UpdateDepartment(context.Context, *v1.UpdateDepartmentReq) (*v1.UpdateDepartmentRes, error)
	// SetDepartmentStatus 更新部门启用状态。
	SetDepartmentStatus(context.Context, *v1.SetDepartmentStatusReq) (*v1.SetDepartmentStatusRes, error)
	// DeleteDepartment 删除指定部门。
	DeleteDepartment(context.Context, *v1.DeleteDepartmentReq) (*v1.DeleteDepartmentRes, error)
	// ListDictionaryTypes 分页查询本租户字典类型，支持关键字和状态过滤。
	ListDictionaryTypes(context.Context, *v1.ListDictionaryTypesReq) (*v1.ListDictionaryTypesRes, error)
	// GetDictionaryType 获取指定字典类型详情。
	GetDictionaryType(context.Context, *v1.GetDictionaryTypeReq) (*v1.GetDictionaryTypeRes, error)
	// CreateDictionaryType 创建字典类型。
	CreateDictionaryType(context.Context, *v1.CreateDictionaryTypeReq) (*v1.CreateDictionaryTypeRes, error)
	// UpdateDictionaryType 更新字典类型信息。
	UpdateDictionaryType(context.Context, *v1.UpdateDictionaryTypeReq) (*v1.UpdateDictionaryTypeRes, error)
	// SetDictionaryTypeStatus 更新字典类型启用状态。
	SetDictionaryTypeStatus(context.Context, *v1.SetDictionaryTypeStatusReq) (*v1.SetDictionaryTypeStatusRes, error)
	// DeleteDictionaryType 删除指定字典类型。
	DeleteDictionaryType(context.Context, *v1.DeleteDictionaryTypeReq) (*v1.DeleteDictionaryTypeRes, error)
	// ListDictionaryItems 分页查询指定字典类型下的字典项。
	ListDictionaryItems(context.Context, *v1.ListDictionaryItemsReq) (*v1.ListDictionaryItemsRes, error)
	// GetDictionaryItem 获取指定字典项详情。
	GetDictionaryItem(context.Context, *v1.GetDictionaryItemReq) (*v1.GetDictionaryItemRes, error)
	// CreateDictionaryItem 在指定字典类型下创建字典项。
	CreateDictionaryItem(context.Context, *v1.CreateDictionaryItemReq) (*v1.CreateDictionaryItemRes, error)
	// UpdateDictionaryItem 更新字典项信息。
	UpdateDictionaryItem(context.Context, *v1.UpdateDictionaryItemReq) (*v1.UpdateDictionaryItemRes, error)
	// SetDictionaryItemStatus 更新字典项启用状态。
	SetDictionaryItemStatus(context.Context, *v1.SetDictionaryItemStatusReq) (*v1.SetDictionaryItemStatusRes, error)
	// DeleteDictionaryItem 删除指定字典项。
	DeleteDictionaryItem(context.Context, *v1.DeleteDictionaryItemReq) (*v1.DeleteDictionaryItemRes, error)
}
