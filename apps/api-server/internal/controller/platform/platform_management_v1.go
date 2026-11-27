package platform

import (
	"context"

	"api-server/api/platform/v1"
	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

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

func (c *ProtectedControllerV1) GetTenant(ctx context.Context, _ *v1.GetTenantReq) (*v1.GetTenantRes, error) {
	tenant, err := trustedTargetTenant(ctx)
	if err != nil {
		return nil, err
	}
	response := v1.GetTenantRes(*tenant)
	return &response, nil
}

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

func trustedPlatformAdmin(ctx context.Context) (string, error) {
	claims, ok := appMiddleware.PlatformClaimsFromContext(ctx)
	if !ok || !validPlatformID(claims.PlatformAdminID) {
		return "", gerror.NewCode(consts.CodeUnauthenticated)
	}
	return claims.PlatformAdminID, nil
}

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

func trustedPlatformWriteContext(ctx context.Context) (string, *model.ManagedTenant, error) {
	claims, ok := appMiddleware.PlatformClaimsFromContext(ctx)
	if !ok || !validPlatformID(claims.PlatformAdminID) {
		return "", nil, gerror.NewCode(consts.CodeUnauthenticated)
	}
	tenant, err := trustedTargetTenant(ctx)
	if err != nil {
		return "", nil, err
	}
	return claims.PlatformAdminID, tenant, nil
}

func validPlatformID(value string) bool { return len(value) == 26 }

func platformRequestID(ctx context.Context) string {
	if request := ghttp.RequestFromCtx(ctx); request != nil {
		return request.Header.Get("X-Request-ID")
	}
	return ""
}

func trustedTargetTenant(ctx context.Context) (*model.ManagedTenant, error) {
	tenant, ok := appMiddleware.TargetTenantFromContext(ctx)
	if !ok {
		return nil, gerror.NewCode(consts.CodeForbidden, "未建立可信目标租户上下文")
	}
	return tenant, nil
}
