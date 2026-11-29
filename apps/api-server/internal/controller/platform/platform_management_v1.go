package platform

import (
	"context"

	"api-server/api/platform/v1"
	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"

	"github.com/gogf/gf/v2/net/ghttp"
)

// ListTenants 分页查询平台可管理的租户列表，支持关键字和状态过滤。
func (c *ProtectedControllerV1) ListTenants(ctx context.Context, req *v1.ListTenantsReq) (*v1.ListTenantsRes, error) {
	result, err := c.management.ListTenants(ctx, identity.ListManagedTenantsInput{
		Keyword: req.Keyword, Status: req.Status, Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	response := v1.ListTenantsRes(result)
	return &response, nil
}

// GetTenant 返回当前目标租户的详情。
func (c *ProtectedControllerV1) GetTenant(ctx context.Context, _ *v1.GetTenantReq) (*v1.GetTenantRes, error) {
	tenant, err := trustedTargetTenant(ctx)
	if err != nil {
		return nil, err
	}
	response := v1.GetTenantRes(*tenant)
	return &response, nil
}

// ListTenantUsers 在当前目标租户下分页查询用户，支持关键字和状态过滤。
func (c *ProtectedControllerV1) ListTenantUsers(ctx context.Context, req *v1.ListTenantUsersReq) (*v1.ListTenantUsersRes, error) {
	tenant, err := trustedTargetTenant(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.management.ListUsers(ctx, tenant.ID, identity.ListManagedUsersInput{
		Keyword: req.Keyword, Status: req.Status, Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	response := v1.ListTenantUsersRes(result)
	return &response, nil
}

// GetTenantUser 获取当前目标租户中指定用户的详情。
func (c *ProtectedControllerV1) GetTenantUser(ctx context.Context, req *v1.GetTenantUserReq) (*v1.GetTenantUserRes, error) {
	tenant, err := trustedTargetTenant(ctx)
	if err != nil {
		return nil, err
	}
	user, err := c.management.GetUser(ctx, tenant.ID, req.UserID)
	if err != nil {
		return nil, err
	}
	response := v1.GetTenantUserRes(*user)
	return &response, nil
}

// CreateTenantUser 以平台管理员身份在目标租户下创建用户。
func (c *ProtectedControllerV1) CreateTenantUser(ctx context.Context, req *v1.CreateTenantUserReq) (*v1.CreateTenantUserRes, error) {
	adminID, tenant, err := trustedPlatformWriteContext(ctx)
	if err != nil {
		return nil, err
	}
	user, err := c.management.CreateUser(ctx, adminID, tenant.ID, identity.CreateManagedUserInput{Username: req.Username, DisplayName: req.DisplayName, Phone: req.Phone, Password: req.Password, RoleIDs: req.RoleIDs, StoreIDs: req.StoreIDs, DepartmentID: req.DepartmentID, RequestID: platformRequestID(ctx)})
	if err != nil {
		return nil, err
	}
	response := v1.CreateTenantUserRes(*user)
	return &response, nil
}

// UpdateTenantUser 以平台管理员身份更新目标租户中的用户资料和部门。
func (c *ProtectedControllerV1) UpdateTenantUser(ctx context.Context, req *v1.UpdateTenantUserReq) (*v1.UpdateTenantUserRes, error) {
	adminID, tenant, err := trustedPlatformWriteContext(ctx)
	if err != nil {
		return nil, err
	}
	user, err := c.management.UpdateUser(ctx, adminID, tenant.ID, req.UserID, identity.UpdateManagedUserInput{DisplayName: req.DisplayName, Phone: req.Phone, DepartmentID: req.DepartmentID, RequestID: platformRequestID(ctx)})
	if err != nil {
		return nil, err
	}
	response := v1.UpdateTenantUserRes(*user)
	return &response, nil
}

// SetTenantUserStatus 以平台管理员身份更新目标租户中的用户启用状态。
func (c *ProtectedControllerV1) SetTenantUserStatus(ctx context.Context, req *v1.SetTenantUserStatusReq) (*v1.SetTenantUserStatusRes, error) {
	adminID, tenant, err := trustedPlatformWriteContext(ctx)
	if err != nil {
		return nil, err
	}
	user, err := c.management.SetUserStatus(ctx, adminID, tenant.ID, req.UserID, req.Status, platformRequestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.SetTenantUserStatusRes(*user)
	return &response, nil
}

// ResetTenantUserPassword 以平台管理员身份重置目标租户用户密码，并撤销其现有会话。
func (c *ProtectedControllerV1) ResetTenantUserPassword(ctx context.Context, req *v1.ResetTenantUserPasswordReq) (*v1.ResetTenantUserPasswordRes, error) {
	adminID, tenant, err := trustedPlatformWriteContext(ctx)
	if err != nil {
		return nil, err
	}
	if err = c.management.ResetUserPassword(ctx, adminID, tenant.ID, req.UserID, req.Password, platformRequestID(ctx)); err != nil {
		return nil, err
	}
	return &v1.ResetTenantUserPasswordRes{RevokedSessions: true}, nil
}

// ReplaceTenantUserRoles 以平台管理员身份整表替换目标租户用户的角色。
func (c *ProtectedControllerV1) ReplaceTenantUserRoles(ctx context.Context, req *v1.ReplaceTenantUserRolesReq) (*v1.ReplaceTenantUserRolesRes, error) {
	adminID, tenant, err := trustedPlatformWriteContext(ctx)
	if err != nil {
		return nil, err
	}
	user, err := c.management.ReplaceUserRoles(ctx, adminID, tenant.ID, req.UserID, req.RoleIDs, platformRequestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.ReplaceTenantUserRolesRes(*user)
	return &response, nil
}

// ReplaceTenantUserStores 以平台管理员身份整表替换目标租户用户可访问的门店。
func (c *ProtectedControllerV1) ReplaceTenantUserStores(ctx context.Context, req *v1.ReplaceTenantUserStoresReq) (*v1.ReplaceTenantUserStoresRes, error) {
	adminID, tenant, err := trustedPlatformWriteContext(ctx)
	if err != nil {
		return nil, err
	}
	user, err := c.management.ReplaceUserStores(ctx, adminID, tenant.ID, req.UserID, req.StoreIDs, platformRequestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.ReplaceTenantUserStoresRes(*user)
	return &response, nil
}

// ListTenantRoleOptions 列出当前目标租户下的可选角色。
func (c *ProtectedControllerV1) ListTenantRoleOptions(ctx context.Context, _ *v1.ListTenantRoleOptionsReq) (*v1.ListTenantRoleOptionsRes, error) {
	tenant, err := trustedTargetTenant(ctx)
	if err != nil {
		return nil, err
	}
	items, err := c.management.ListRoles(ctx, tenant.ID)
	if err != nil {
		return nil, err
	}
	return &v1.ListTenantRoleOptionsRes{Items: items}, nil
}

// ListTenantStoreOptions 列出当前目标租户下的可选门店。
func (c *ProtectedControllerV1) ListTenantStoreOptions(ctx context.Context, _ *v1.ListTenantStoreOptionsReq) (*v1.ListTenantStoreOptionsRes, error) {
	tenant, err := trustedTargetTenant(ctx)
	if err != nil {
		return nil, err
	}
	items, err := c.management.ListStores(ctx, tenant.ID)
	if err != nil {
		return nil, err
	}
	return &v1.ListTenantStoreOptionsRes{Items: items}, nil
}

// CreateTenant 以平台管理员身份创建租户，并同时创建其首家门店。
func (c *ProtectedControllerV1) CreateTenant(ctx context.Context, req *v1.CreateTenantReq) (*v1.CreateTenantRes, error) {
	adminID, err := trustedPlatformAdmin(ctx)
	if err != nil {
		return nil, err
	}
	tenant, err := c.management.CreateTenant(ctx, adminID, identity.CreateManagedTenantInput{
		Name: req.Name, Store: identity.CreateManagedStoreInput{Name: req.Store.Name, BusinessDayCutoff: req.Store.BusinessDayCutoff}, RequestID: platformRequestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.CreateTenantRes(*tenant)
	return &response, nil
}

// UpdateTenant 以平台管理员身份更新租户名称。
func (c *ProtectedControllerV1) UpdateTenant(ctx context.Context, req *v1.UpdateTenantReq) (*v1.UpdateTenantRes, error) {
	adminID, err := trustedPlatformAdmin(ctx)
	if err != nil {
		return nil, err
	}
	tenant, err := c.management.UpdateTenant(ctx, adminID, req.TenantID, identity.UpdateManagedTenantInput{Name: req.Name, RequestID: platformRequestID(ctx)})
	if err != nil {
		return nil, err
	}
	response := v1.UpdateTenantRes(*tenant)
	return &response, nil
}

// SetTenantStatus 以平台管理员身份更新租户启用状态。
func (c *ProtectedControllerV1) SetTenantStatus(ctx context.Context, req *v1.SetTenantStatusReq) (*v1.SetTenantStatusRes, error) {
	adminID, err := trustedPlatformAdmin(ctx)
	if err != nil {
		return nil, err
	}
	tenant, err := c.management.SetTenantStatus(ctx, adminID, req.TenantID, req.Status, platformRequestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.SetTenantStatusRes(*tenant)
	return &response, nil
}

// ListTenantStores 列出当前目标租户下的门店。
func (c *ProtectedControllerV1) ListTenantStores(ctx context.Context, _ *v1.ListTenantStoresReq) (*v1.ListTenantStoresRes, error) {
	tenant, err := trustedTargetTenant(ctx)
	if err != nil {
		return nil, err
	}
	items, err := c.management.ListRestaurantStores(ctx, tenant.ID)
	if err != nil {
		return nil, err
	}
	return &v1.ListTenantStoresRes{Items: items}, nil
}

// CreateTenantStore 以平台管理员身份在目标租户下创建门店，允许租户当前为停用。
func (c *ProtectedControllerV1) CreateTenantStore(ctx context.Context, req *v1.CreateTenantStoreReq) (*v1.CreateTenantStoreRes, error) {
	adminID, tenant, err := trustedPlatformWriteContextAllowDisabled(ctx)
	if err != nil {
		return nil, err
	}
	store, err := c.management.CreateStore(ctx, adminID, tenant.ID, identity.CreateManagedStoreInput{Name: req.Name, BusinessDayCutoff: req.BusinessDayCutoff, RequestID: platformRequestID(ctx)})
	if err != nil {
		return nil, err
	}
	response := v1.CreateTenantStoreRes(*store)
	return &response, nil
}

// UpdateTenantStore 以平台管理员身份更新目标租户下的门店信息，允许租户当前为停用。
func (c *ProtectedControllerV1) UpdateTenantStore(ctx context.Context, req *v1.UpdateTenantStoreReq) (*v1.UpdateTenantStoreRes, error) {
	adminID, tenant, err := trustedPlatformWriteContextAllowDisabled(ctx)
	if err != nil {
		return nil, err
	}
	store, err := c.management.UpdateStore(ctx, adminID, tenant.ID, req.StoreID, identity.CreateManagedStoreInput{Name: req.Name, BusinessDayCutoff: req.BusinessDayCutoff, RequestID: platformRequestID(ctx)})
	if err != nil {
		return nil, err
	}
	response := v1.UpdateTenantStoreRes(*store)
	return &response, nil
}

// SetTenantStoreStatus 以平台管理员身份更新目标租户下的门店状态，允许租户当前为停用。
func (c *ProtectedControllerV1) SetTenantStoreStatus(ctx context.Context, req *v1.SetTenantStoreStatusReq) (*v1.SetTenantStoreStatusRes, error) {
	adminID, tenant, err := trustedPlatformWriteContextAllowDisabled(ctx)
	if err != nil {
		return nil, err
	}
	store, err := c.management.SetStoreStatus(ctx, adminID, tenant.ID, req.StoreID, req.Status, platformRequestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.SetTenantStoreStatusRes(*store)
	return &response, nil
}

// trustedPlatformAdmin 从上下文取出合法的平台管理员 ID，缺失或格式无效则返回未登录。
func trustedPlatformAdmin(ctx context.Context) (string, error) {
	claims, ok := appMiddleware.PlatformClaimsFromContext(ctx)
	if !ok || !validPlatformID(claims.PlatformAdminID) {
		return "", fail(consts.CodeUnauthenticated)
	}
	return claims.PlatformAdminID, nil
}

// trustedPlatformWriteContextAllowDisabled 取出平台管理员和目标租户上下文，不要求租户当前为启用（用于门店维护）。
func trustedPlatformWriteContextAllowDisabled(ctx context.Context) (string, *model.ManagedTenant, error) {
	adminID, err := trustedPlatformAdmin(ctx)
	if err != nil {
		return "", nil, err
	}
	tenant, err := trustedTargetTenant(ctx)
	if err != nil {
		return "", nil, err
	}
	return adminID, tenant, nil
}

// trustedPlatformWriteContext 取出平台管理员和目标租户上下文，供针对该租户的写操作使用。
func trustedPlatformWriteContext(ctx context.Context) (string, *model.ManagedTenant, error) {
	claims, ok := appMiddleware.PlatformClaimsFromContext(ctx)
	if !ok || !validPlatformID(claims.PlatformAdminID) {
		return "", nil, fail(consts.CodeUnauthenticated)
	}
	tenant, err := trustedTargetTenant(ctx)
	if err != nil {
		return "", nil, err
	}
	return claims.PlatformAdminID, tenant, nil
}

// validPlatformID 判断平台管理员 ID 是否为 26 位。
func validPlatformID(value string) bool { return len(value) == 26 }

// platformRequestID 从当前请求头读取 X-Request-ID。
func platformRequestID(ctx context.Context) string {
	if request := ghttp.RequestFromCtx(ctx); request != nil {
		return request.Header.Get("X-Request-ID")
	}
	return ""
}

// trustedTargetTenant 取出中间件建立的目标租户，缺失则拒绝访问。
func trustedTargetTenant(ctx context.Context) (*model.ManagedTenant, error) {
	tenant, ok := appMiddleware.TargetTenantFromContext(ctx)
	if !ok {
		return nil, fail(consts.CodeForbidden, "未建立可信目标租户上下文")
	}
	return tenant, nil
}
