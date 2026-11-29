package admin

import (
	"context"

	"api-server/api/admin/v1"
	"api-server/internal/service/identity"
)

// ListRoles 校验管理身份后分页查询角色，支持关键字和状态过滤。
func (c *ControllerV1) ListRoles(ctx context.Context, req *v1.ListRolesReq) (*v1.ListRolesRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.ListRoles(ctx, actor, identity.ListManagedRolesInput{Keyword: req.Keyword, Status: req.Status, Page: req.Page, PageSize: req.PageSize})
	if err != nil {
		return nil, err
	}
	response := v1.ListRolesRes(result)
	return &response, nil
}

// GetRole 校验管理身份后获取指定角色详情。
func (c *ControllerV1) GetRole(ctx context.Context, req *v1.GetRoleReq) (*v1.GetRoleRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.GetRole(ctx, actor, req.RoleID)
	if err != nil {
		return nil, err
	}
	response := v1.GetRoleRes(*result)
	return &response, nil
}

// CreateRole 校验管理身份后创建角色；未传菜单时自动关联菜单。
func (c *ControllerV1) CreateRole(ctx context.Context, req *v1.CreateRoleReq) (*v1.CreateRoleRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.CreateRole(ctx, actor, identity.CreateManagedRoleInput{
		Code: req.Code, Name: req.Name, DataScope: req.DataScope,
		PermissionIDs: req.PermissionIDs, MenuIDs: req.MenuIDs,
		AutoMenus: req.MenuIDs == nil, RequestID: requestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.CreateRoleRes(*result)
	return &response, nil
}

// UpdateRole 校验管理身份后更新角色名称和数据范围。
func (c *ControllerV1) UpdateRole(ctx context.Context, req *v1.UpdateRoleReq) (*v1.UpdateRoleRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.UpdateRole(ctx, actor, req.RoleID, identity.UpdateManagedRoleInput{Name: req.Name, DataScope: req.DataScope, RequestID: requestID(ctx)})
	if err != nil {
		return nil, err
	}
	response := v1.UpdateRoleRes(*result)
	return &response, nil
}

// SetRoleStatus 校验管理身份后更新角色启用状态。
func (c *ControllerV1) SetRoleStatus(ctx context.Context, req *v1.SetRoleStatusReq) (*v1.SetRoleStatusRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.SetStatus(ctx, actor, req.RoleID, req.Status, requestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.SetRoleStatusRes(*result)
	return &response, nil
}

// ReplaceRoleGrants 校验管理身份后整表替换角色的权限和菜单；未传菜单时自动关联。
func (c *ControllerV1) ReplaceRoleGrants(ctx context.Context, req *v1.ReplaceRoleGrantsReq) (*v1.ReplaceRoleGrantsRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.ReplaceGrants(ctx, actor, req.RoleID, identity.ReplaceRoleGrantsInput{
		PermissionIDs: req.PermissionIDs, MenuIDs: req.MenuIDs, AutoMenus: req.MenuIDs == nil, RequestID: requestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.ReplaceRoleGrantsRes(*result)
	return &response, nil
}

// ListRoleMembers 校验管理身份后分页列出角色成员。
func (c *ControllerV1) ListRoleMembers(ctx context.Context, req *v1.ListRoleMembersReq) (*v1.ListRoleMembersRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.ListMembers(ctx, actor, req.RoleID, identity.ListRoleMembersInput{Keyword: req.Keyword, Page: req.Page, PageSize: req.PageSize})
	if err != nil {
		return nil, err
	}
	response := v1.ListRoleMembersRes(result)
	return &response, nil
}

// ListRoleMemberCandidates 校验管理身份后分页列出可加入该角色的候选人。
func (c *ControllerV1) ListRoleMemberCandidates(ctx context.Context, req *v1.ListRoleMemberCandidatesReq) (*v1.ListRoleMemberCandidatesRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.ListMemberCandidates(ctx, actor, req.RoleID, identity.ListRoleMembersInput{Keyword: req.Keyword, Page: req.Page, PageSize: req.PageSize})
	if err != nil {
		return nil, err
	}
	response := v1.ListRoleMemberCandidatesRes(result)
	return &response, nil
}

// AddRoleMember 校验管理身份后将用户加入指定角色。
func (c *ControllerV1) AddRoleMember(ctx context.Context, req *v1.AddRoleMemberReq) (*v1.AddRoleMemberRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.AddMember(ctx, actor, req.RoleID, req.UserID, requestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.AddRoleMemberRes(*result)
	return &response, nil
}

// RemoveRoleMember 校验管理身份后将用户移出指定角色。
func (c *ControllerV1) RemoveRoleMember(ctx context.Context, req *v1.RemoveRoleMemberReq) (*v1.RemoveRoleMemberRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.RemoveMember(ctx, actor, req.RoleID, req.UserID, requestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.RemoveRoleMemberRes(*result)
	return &response, nil
}

// GetPermissionTree 校验管理身份后返回权限与菜单树，供角色授权使用。
func (c *ControllerV1) GetPermissionTree(ctx context.Context, _ *v1.GetPermissionTreeReq) (*v1.GetPermissionTreeRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.roles.PermissionTree(ctx, actor)
	if err != nil {
		return nil, err
	}
	response := v1.GetPermissionTreeRes(result)
	return &response, nil
}
