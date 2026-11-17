package platform

import (
	"context"

	"api-server/api/platform/v1"
	"api-server/internal/service/identity"
)

func (c *ProtectedControllerV1) platformRoleActor(ctx context.Context, write bool) (identity.ManagementActor, error) {
	adminID, err := trustedPlatformAdmin(ctx)
	if err != nil {
		return identity.ManagementActor{}, err
	}
	tenant, err := trustedTargetTenant(ctx)
	if err != nil {
		return identity.ManagementActor{}, err
	}
	if write {
		if _, err = c.management.ResolveActiveTenant(ctx, tenant.ID); err != nil {
			return identity.ManagementActor{}, err
		}
	}
	return identity.ManagementActor{TenantID: tenant.ID, UserID: adminID, Platform: true}, nil
}

func (c *ProtectedControllerV1) ListTenantRoles(ctx context.Context, req *v1.ListTenantRolesReq) (*v1.ListTenantRolesRes, error) {
	actor, err := c.platformRoleActor(ctx, false)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.ListRoles(ctx, actor, identity.ListManagedRolesInput{Keyword: req.Keyword, Status: req.Status, Page: req.Page, PageSize: req.PageSize})
	if err != nil {
		return nil, err
	}
	response := v1.ListTenantRolesRes(result)
	return &response, nil
}

func (c *ProtectedControllerV1) GetTenantRole(ctx context.Context, req *v1.GetTenantRoleReq) (*v1.GetTenantRoleRes, error) {
	actor, err := c.platformRoleActor(ctx, false)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.GetRole(ctx, actor, req.RoleID)
	if err != nil {
		return nil, err
	}
	response := v1.GetTenantRoleRes(*result)
	return &response, nil
}

func (c *ProtectedControllerV1) CreateTenantRole(ctx context.Context, req *v1.CreateTenantRoleReq) (*v1.CreateTenantRoleRes, error) {
	actor, err := c.platformRoleActor(ctx, true)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.CreateRole(ctx, actor, identity.CreateManagedRoleInput{
		Code: req.Code, Name: req.Name, DataScope: req.DataScope,
		PermissionIDs: req.PermissionIDs, MenuIDs: req.MenuIDs,
		AutoMenus: req.MenuIDs == nil, RequestID: platformRequestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.CreateTenantRoleRes(*result)
	return &response, nil
}

func (c *ProtectedControllerV1) UpdateTenantRole(ctx context.Context, req *v1.UpdateTenantRoleReq) (*v1.UpdateTenantRoleRes, error) {
	actor, err := c.platformRoleActor(ctx, true)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.UpdateRole(ctx, actor, req.RoleID, identity.UpdateManagedRoleInput{Name: req.Name, DataScope: req.DataScope, RequestID: platformRequestID(ctx)})
	if err != nil {
		return nil, err
	}
	response := v1.UpdateTenantRoleRes(*result)
	return &response, nil
}

func (c *ProtectedControllerV1) SetTenantRoleStatus(ctx context.Context, req *v1.SetTenantRoleStatusReq) (*v1.SetTenantRoleStatusRes, error) {
	actor, err := c.platformRoleActor(ctx, true)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.SetStatus(ctx, actor, req.RoleID, req.Status, platformRequestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.SetTenantRoleStatusRes(*result)
	return &response, nil
}

func (c *ProtectedControllerV1) ReplaceTenantRoleGrants(ctx context.Context, req *v1.ReplaceTenantRoleGrantsReq) (*v1.ReplaceTenantRoleGrantsRes, error) {
	actor, err := c.platformRoleActor(ctx, true)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.ReplaceGrants(ctx, actor, req.RoleID, identity.ReplaceRoleGrantsInput{
		PermissionIDs: req.PermissionIDs, MenuIDs: req.MenuIDs, AutoMenus: req.MenuIDs == nil, RequestID: platformRequestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.ReplaceTenantRoleGrantsRes(*result)
	return &response, nil
}

func (c *ProtectedControllerV1) ListTenantRoleMembers(ctx context.Context, req *v1.ListTenantRoleMembersReq) (*v1.ListTenantRoleMembersRes, error) {
	actor, err := c.platformRoleActor(ctx, false)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.ListMembers(ctx, actor, req.RoleID, identity.ListRoleMembersInput{Keyword: req.Keyword, Page: req.Page, PageSize: req.PageSize})
	if err != nil {
		return nil, err
	}
	response := v1.ListTenantRoleMembersRes(result)
	return &response, nil
}

func (c *ProtectedControllerV1) ListTenantRoleMemberCandidates(ctx context.Context, req *v1.ListTenantRoleMemberCandidatesReq) (*v1.ListTenantRoleMemberCandidatesRes, error) {
	actor, err := c.platformRoleActor(ctx, false)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.ListMemberCandidates(ctx, actor, req.RoleID, identity.ListRoleMembersInput{Keyword: req.Keyword, Page: req.Page, PageSize: req.PageSize})
	if err != nil {
		return nil, err
	}
	response := v1.ListTenantRoleMemberCandidatesRes(result)
	return &response, nil
}

func (c *ProtectedControllerV1) AddTenantRoleMember(ctx context.Context, req *v1.AddTenantRoleMemberReq) (*v1.AddTenantRoleMemberRes, error) {
	actor, err := c.platformRoleActor(ctx, true)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.AddMember(ctx, actor, req.RoleID, req.UserID, platformRequestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.AddTenantRoleMemberRes(*result)
	return &response, nil
}

func (c *ProtectedControllerV1) RemoveTenantRoleMember(ctx context.Context, req *v1.RemoveTenantRoleMemberReq) (*v1.RemoveTenantRoleMemberRes, error) {
	actor, err := c.platformRoleActor(ctx, true)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.RemoveMember(ctx, actor, req.RoleID, req.UserID, platformRequestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.RemoveTenantRoleMemberRes(*result)
	return &response, nil
}

func (c *ProtectedControllerV1) GetTenantPermissionTree(ctx context.Context, _ *v1.GetTenantPermissionTreeReq) (*v1.GetTenantPermissionTreeRes, error) {
	actor, err := c.platformRoleActor(ctx, false)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.PermissionTree(ctx, actor)
	if err != nil {
		return nil, err
	}
	response := v1.GetTenantPermissionTreeRes(result)
	return &response, nil
}
