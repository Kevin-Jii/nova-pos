package admin

import (
	"context"

	"api-server/api/admin/v1"
	"api-server/internal/consts"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) ListUsers(ctx context.Context, req *v1.ListUsersReq) (*v1.ListUsersRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.users.ListUsers(ctx, actor, identity.ListManagedUsersInput{Keyword: req.Keyword, Status: req.Status, Page: req.Page, PageSize: req.PageSize})
	if err != nil {
		return nil, err
	}
	response := v1.ListUsersRes(result)
	return &response, nil
}
func (c *ControllerV1) GetUser(ctx context.Context, req *v1.GetUserReq) (*v1.GetUserRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.users.GetUser(ctx, actor, req.UserID)
	if err != nil {
		return nil, err
	}
	response := v1.GetUserRes(*result)
	return &response, nil
}
func (c *ControllerV1) CreateUser(ctx context.Context, req *v1.CreateUserReq) (*v1.CreateUserRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.users.CreateUser(ctx, actor, identity.CreateManagedUserInput{Username: req.Username, DisplayName: req.DisplayName, Phone: req.Phone, Password: req.Password, RoleIDs: req.RoleIDs, StoreIDs: req.StoreIDs, DepartmentID: req.DepartmentID, RequestID: requestID(ctx)})
	if err != nil {
		return nil, err
	}
	response := v1.CreateUserRes(*result)
	return &response, nil
}
func (c *ControllerV1) UpdateUser(ctx context.Context, req *v1.UpdateUserReq) (*v1.UpdateUserRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.users.UpdateUser(ctx, actor, req.UserID, identity.UpdateManagedUserInput{DisplayName: req.DisplayName, Phone: req.Phone, DepartmentID: req.DepartmentID, RequestID: requestID(ctx)})
	if err != nil {
		return nil, err
	}
	response := v1.UpdateUserRes(*result)
	return &response, nil
}
func (c *ControllerV1) SetUserStatus(ctx context.Context, req *v1.SetUserStatusReq) (*v1.SetUserStatusRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.users.SetStatus(ctx, actor, req.UserID, req.Status, requestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.SetUserStatusRes(*result)
	return &response, nil
}
func (c *ControllerV1) ResetUserPassword(ctx context.Context, req *v1.ResetUserPasswordReq) (*v1.ResetUserPasswordRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	if err = c.users.ResetPassword(ctx, actor, req.UserID, req.Password, requestID(ctx)); err != nil {
		return nil, err
	}
	return &v1.ResetUserPasswordRes{RevokedSessions: true}, nil
}
func (c *ControllerV1) ReplaceUserRoles(ctx context.Context, req *v1.ReplaceUserRolesReq) (*v1.ReplaceUserRolesRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.users.ReplaceRoles(ctx, actor, req.UserID, req.RoleIDs, requestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.ReplaceUserRolesRes(*result)
	return &response, nil
}
func (c *ControllerV1) ReplaceUserStores(ctx context.Context, req *v1.ReplaceUserStoresReq) (*v1.ReplaceUserStoresRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.users.ReplaceStores(ctx, actor, req.UserID, req.StoreIDs, requestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.ReplaceUserStoresRes(*result)
	return &response, nil
}
func (c *ControllerV1) ListRoleOptions(ctx context.Context, _ *v1.ListRoleOptionsReq) (*v1.ListRoleOptionsRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	items, err := c.users.ListRoles(ctx, actor)
	if err != nil {
		return nil, err
	}
	return &v1.ListRoleOptionsRes{Items: items}, nil
}
func (c *ControllerV1) ListStoreOptions(ctx context.Context, _ *v1.ListStoreOptionsReq) (*v1.ListStoreOptionsRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	items, err := c.users.ListStores(ctx, actor)
	if err != nil {
		return nil, err
	}
	return &v1.ListStoreOptionsRes{Items: items}, nil
}
func managementActor(ctx context.Context) (identity.ManagementActor, error) {
	claims, ok := appMiddleware.ClaimsFromContext(ctx)
	if !ok {
		return identity.ManagementActor{}, gerror.NewCode(consts.CodeUnauthenticated)
	}
	return identity.ManagementActor{TenantID: claims.TenantID, UserID: claims.UserID}, nil
}
func requestID(ctx context.Context) string {
	if request := ghttp.RequestFromCtx(ctx); request != nil {
		return request.Header.Get("X-Request-ID")
	}
	return ""
}
