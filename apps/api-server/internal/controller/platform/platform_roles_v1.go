package platform

import (
	"context"

	"api-server/api/platform/v1"
	"api-server/internal/service/identity"
)

// platformRoleActor 以平台管理员和目标租户构造角色管理操作者；写操作还要求租户处于启用状态。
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

// ListTenantRoles 在目标租户下分页查询角色，支持关键字和状态过滤。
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

// GetTenantRole 获取目标租户中指定角色的详情。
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

// CreateTenantRole 在目标租户下创建角色；未传菜单时自动关联菜单。写操作要求租户启用。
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

// UpdateTenantRole 更新目标租户中角色的名称和数据范围。写操作要求租户启用。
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

// SetTenantRoleStatus 更新目标租户中角色的启用状态。写操作要求租户启用。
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

// ReplaceTenantRoleGrants 整表替换目标租户角色的权限和菜单；未传菜单时自动关联。写操作要求租户启用。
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

// ListTenantRoleMembers 分页列出目标租户中指定角色的成员。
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

// ListTenantRoleMemberCandidates 分页列出可加入目标租户指定角色的候选人。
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

// AddTenantRoleMember 将用户加入目标租户的指定角色。写操作要求租户启用。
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

// RemoveTenantRoleMember 将用户移出目标租户的指定角色。写操作要求租户启用。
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

// GetTenantPermissionTree 返回目标租户的权限与菜单树，供角色授权使用。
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
