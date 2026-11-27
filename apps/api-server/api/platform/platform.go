package platform

import (
	"context"

	"api-server/api/platform/v1"
)

type IPublicV1 interface {
	Login(context.Context, *v1.LoginReq) (*v1.LoginRes, error)
	Refresh(context.Context, *v1.RefreshReq) (*v1.RefreshRes, error)
}

type IProtectedV1 interface {
	Logout(context.Context, *v1.LogoutReq) (*v1.LogoutRes, error)
	Me(context.Context, *v1.MeReq) (*v1.MeRes, error)
	ListTenants(context.Context, *v1.ListTenantsReq) (*v1.ListTenantsRes, error)
	GetTenant(context.Context, *v1.GetTenantReq) (*v1.GetTenantRes, error)
	ListTenantUsers(context.Context, *v1.ListTenantUsersReq) (*v1.ListTenantUsersRes, error)
	GetTenantUser(context.Context, *v1.GetTenantUserReq) (*v1.GetTenantUserRes, error)
	CreateTenantUser(context.Context, *v1.CreateTenantUserReq) (*v1.CreateTenantUserRes, error)
	UpdateTenantUser(context.Context, *v1.UpdateTenantUserReq) (*v1.UpdateTenantUserRes, error)
	SetTenantUserStatus(context.Context, *v1.SetTenantUserStatusReq) (*v1.SetTenantUserStatusRes, error)
	ResetTenantUserPassword(context.Context, *v1.ResetTenantUserPasswordReq) (*v1.ResetTenantUserPasswordRes, error)
	ReplaceTenantUserRoles(context.Context, *v1.ReplaceTenantUserRolesReq) (*v1.ReplaceTenantUserRolesRes, error)
	ReplaceTenantUserStores(context.Context, *v1.ReplaceTenantUserStoresReq) (*v1.ReplaceTenantUserStoresRes, error)
	ListTenantRoleOptions(context.Context, *v1.ListTenantRoleOptionsReq) (*v1.ListTenantRoleOptionsRes, error)
	ListTenantStoreOptions(context.Context, *v1.ListTenantStoreOptionsReq) (*v1.ListTenantStoreOptionsRes, error)
	CreateTenant(context.Context, *v1.CreateTenantReq) (*v1.CreateTenantRes, error)
	UpdateTenant(context.Context, *v1.UpdateTenantReq) (*v1.UpdateTenantRes, error)
	SetTenantStatus(context.Context, *v1.SetTenantStatusReq) (*v1.SetTenantStatusRes, error)
	ListTenantStores(context.Context, *v1.ListTenantStoresReq) (*v1.ListTenantStoresRes, error)
	CreateTenantStore(context.Context, *v1.CreateTenantStoreReq) (*v1.CreateTenantStoreRes, error)
	UpdateTenantStore(context.Context, *v1.UpdateTenantStoreReq) (*v1.UpdateTenantStoreRes, error)
	SetTenantStoreStatus(context.Context, *v1.SetTenantStoreStatusReq) (*v1.SetTenantStoreStatusRes, error)
	ListTenantRoles(context.Context, *v1.ListTenantRolesReq) (*v1.ListTenantRolesRes, error)
	GetTenantRole(context.Context, *v1.GetTenantRoleReq) (*v1.GetTenantRoleRes, error)
	CreateTenantRole(context.Context, *v1.CreateTenantRoleReq) (*v1.CreateTenantRoleRes, error)
	UpdateTenantRole(context.Context, *v1.UpdateTenantRoleReq) (*v1.UpdateTenantRoleRes, error)
	SetTenantRoleStatus(context.Context, *v1.SetTenantRoleStatusReq) (*v1.SetTenantRoleStatusRes, error)
	ReplaceTenantRoleGrants(context.Context, *v1.ReplaceTenantRoleGrantsReq) (*v1.ReplaceTenantRoleGrantsRes, error)
	ListTenantRoleMembers(context.Context, *v1.ListTenantRoleMembersReq) (*v1.ListTenantRoleMembersRes, error)
	ListTenantRoleMemberCandidates(context.Context, *v1.ListTenantRoleMemberCandidatesReq) (*v1.ListTenantRoleMemberCandidatesRes, error)
	AddTenantRoleMember(context.Context, *v1.AddTenantRoleMemberReq) (*v1.AddTenantRoleMemberRes, error)
	RemoveTenantRoleMember(context.Context, *v1.RemoveTenantRoleMemberReq) (*v1.RemoveTenantRoleMemberRes, error)
	GetTenantPermissionTree(context.Context, *v1.GetTenantPermissionTreeReq) (*v1.GetTenantPermissionTreeRes, error)
	MyMenus(context.Context, *v1.MyMenusReq) (*v1.MyMenusRes, error)
	ListMenus(context.Context, *v1.ListMenusReq) (*v1.ListMenusRes, error)
	ListMenuPermissionOptions(context.Context, *v1.ListMenuPermissionOptionsReq) (*v1.ListMenuPermissionOptionsRes, error)
	CreateMenu(context.Context, *v1.CreateMenuReq) (*v1.CreateMenuRes, error)
	UpdateMenu(context.Context, *v1.UpdateMenuReq) (*v1.UpdateMenuRes, error)
	DeleteMenu(context.Context, *v1.DeleteMenuReq) (*v1.DeleteMenuRes, error)
	ListTenantDepartments(context.Context, *v1.ListTenantDepartmentsReq) (*v1.ListTenantDepartmentsRes, error)
	GetTenantDepartment(context.Context, *v1.GetTenantDepartmentReq) (*v1.GetTenantDepartmentRes, error)
	CreateTenantDepartment(context.Context, *v1.CreateTenantDepartmentReq) (*v1.CreateTenantDepartmentRes, error)
	UpdateTenantDepartment(context.Context, *v1.UpdateTenantDepartmentReq) (*v1.UpdateTenantDepartmentRes, error)
	SetTenantDepartmentStatus(context.Context, *v1.SetTenantDepartmentStatusReq) (*v1.SetTenantDepartmentStatusRes, error)
	DeleteTenantDepartment(context.Context, *v1.DeleteTenantDepartmentReq) (*v1.DeleteTenantDepartmentRes, error)
}
