package admin

import (
	"context"

	"api-server/api/admin/v1"
	"api-server/internal/consts"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"

	"github.com/gogf/gf/v2/net/ghttp"
)

// ListUsers 校验管理身份后分页查询租户用户，支持关键字和状态过滤。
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

// GetUser 校验管理身份后获取指定用户详情。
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

// CreateUser 校验管理身份后创建用户，并设置角色、门店和部门。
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

// UpdateUser 校验管理身份后更新用户资料和所属部门。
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

// SetUserStatus 校验管理身份后更新用户启用状态。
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

// ResetUserPassword 校验管理身份后重置用户密码，并撤销其现有会话。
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

// ReplaceUserRoles 校验管理身份后整表替换用户的角色列表。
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

// ReplaceUserStores 校验管理身份后整表替换用户可访问的门店。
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

// ListRoleOptions 校验管理身份后返回可选角色列表。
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

// ListStoreOptions 校验管理身份后返回可选门店列表。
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

// managementActor 从上下文取出已登录的租户管理操作者，缺失则返回未登录错误。
func managementActor(ctx context.Context) (identity.ManagementActor, error) {
	claims, ok := appMiddleware.ClaimsFromContext(ctx)
	if !ok {
		return identity.ManagementActor{}, fail(consts.CodeUnauthenticated)
	}
	return identity.ManagementActor{TenantID: claims.TenantID, UserID: claims.UserID}, nil
}

// requestID 从当前请求头读取 X-Request-ID。
func requestID(ctx context.Context) string {
	if request := ghttp.RequestFromCtx(ctx); request != nil {
		return request.Header.Get("X-Request-ID")
	}
	return ""
}
