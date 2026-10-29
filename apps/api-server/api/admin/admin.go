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
}
