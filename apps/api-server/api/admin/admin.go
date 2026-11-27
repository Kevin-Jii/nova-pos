package admin

import (
	"api-server/api/admin/v1"
	"context"
)

type IAdminV1 interface {
	ListUsers(context.Context, *v1.ListUsersReq) (*v1.ListUsersRes, error)
	GetUser(context.Context, *v1.GetUserReq) (*v1.GetUserRes, error)
	CreateUser(context.Context, *v1.CreateUserReq) (*v1.CreateUserRes, error)
	UpdateUser(context.Context, *v1.UpdateUserReq) (*v1.UpdateUserRes, error)
	SetUserStatus(context.Context, *v1.SetUserStatusReq) (*v1.SetUserStatusRes, error)
	ResetUserPassword(context.Context, *v1.ResetUserPasswordReq) (*v1.ResetUserPasswordRes, error)
	ReplaceUserRoles(context.Context, *v1.ReplaceUserRolesReq) (*v1.ReplaceUserRolesRes, error)
	ReplaceUserStores(context.Context, *v1.ReplaceUserStoresReq) (*v1.ReplaceUserStoresRes, error)
	ListRoleOptions(context.Context, *v1.ListRoleOptionsReq) (*v1.ListRoleOptionsRes, error)
	ListStoreOptions(context.Context, *v1.ListStoreOptionsReq) (*v1.ListStoreOptionsRes, error)
	ListRoles(context.Context, *v1.ListRolesReq) (*v1.ListRolesRes, error)
	GetRole(context.Context, *v1.GetRoleReq) (*v1.GetRoleRes, error)
	CreateRole(context.Context, *v1.CreateRoleReq) (*v1.CreateRoleRes, error)
	UpdateRole(context.Context, *v1.UpdateRoleReq) (*v1.UpdateRoleRes, error)
	SetRoleStatus(context.Context, *v1.SetRoleStatusReq) (*v1.SetRoleStatusRes, error)
	ReplaceRoleGrants(context.Context, *v1.ReplaceRoleGrantsReq) (*v1.ReplaceRoleGrantsRes, error)
	ListRoleMembers(context.Context, *v1.ListRoleMembersReq) (*v1.ListRoleMembersRes, error)
	ListRoleMemberCandidates(context.Context, *v1.ListRoleMemberCandidatesReq) (*v1.ListRoleMemberCandidatesRes, error)
	AddRoleMember(context.Context, *v1.AddRoleMemberReq) (*v1.AddRoleMemberRes, error)
	RemoveRoleMember(context.Context, *v1.RemoveRoleMemberReq) (*v1.RemoveRoleMemberRes, error)
	GetPermissionTree(context.Context, *v1.GetPermissionTreeReq) (*v1.GetPermissionTreeRes, error)
	ListDepartments(context.Context, *v1.ListDepartmentsReq) (*v1.ListDepartmentsRes, error)
	GetDepartment(context.Context, *v1.GetDepartmentReq) (*v1.GetDepartmentRes, error)
	CreateDepartment(context.Context, *v1.CreateDepartmentReq) (*v1.CreateDepartmentRes, error)
	UpdateDepartment(context.Context, *v1.UpdateDepartmentReq) (*v1.UpdateDepartmentRes, error)
	SetDepartmentStatus(context.Context, *v1.SetDepartmentStatusReq) (*v1.SetDepartmentStatusRes, error)
	DeleteDepartment(context.Context, *v1.DeleteDepartmentReq) (*v1.DeleteDepartmentRes, error)
}
