package platform

import (
	"context"

	v1 "api-server/api/platform/v1"
	"api-server/internal/service/identity"
)

// ListTenantDepartments 列出目标租户下的部门。
func (c *ProtectedControllerV1) ListTenantDepartments(ctx context.Context, _ *v1.ListTenantDepartmentsReq) (*v1.ListTenantDepartmentsRes, error) {
	actor, err := c.platformRoleActor(ctx, false)
	if err != nil {
		return nil, err
	}
	result, err := c.departments.ListDepartments(ctx, actor)
	if err != nil {
		return nil, err
	}
	response := v1.ListTenantDepartmentsRes(result)
	return &response, nil
}

// GetTenantDepartment 获取目标租户中指定部门的详情。
func (c *ProtectedControllerV1) GetTenantDepartment(ctx context.Context, req *v1.GetTenantDepartmentReq) (*v1.GetTenantDepartmentRes, error) {
	actor, err := c.platformRoleActor(ctx, false)
	if err != nil {
		return nil, err
	}
	result, err := c.departments.GetDepartment(ctx, actor, req.DepartmentID)
	if err != nil {
		return nil, err
	}
	response := v1.GetTenantDepartmentRes(*result)
	return &response, nil
}

// CreateTenantDepartment 在目标租户下创建部门。写操作要求租户启用。
func (c *ProtectedControllerV1) CreateTenantDepartment(ctx context.Context, req *v1.CreateTenantDepartmentReq) (*v1.CreateTenantDepartmentRes, error) {
	actor, err := c.platformRoleActor(ctx, true)
	if err != nil {
		return nil, err
	}
	result, err := c.departments.CreateDepartment(ctx, actor, identity.CreateManagedDepartmentInput{
		Name: req.Name, ParentID: req.ParentID, SortOrder: req.SortOrder, Remark: req.Remark, RequestID: platformRequestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.CreateTenantDepartmentRes(*result)
	return &response, nil
}

// UpdateTenantDepartment 更新目标租户中的部门信息。写操作要求租户启用。
func (c *ProtectedControllerV1) UpdateTenantDepartment(ctx context.Context, req *v1.UpdateTenantDepartmentReq) (*v1.UpdateTenantDepartmentRes, error) {
	actor, err := c.platformRoleActor(ctx, true)
	if err != nil {
		return nil, err
	}
	result, err := c.departments.UpdateDepartment(ctx, actor, req.DepartmentID, identity.UpdateManagedDepartmentInput{
		Name: req.Name, ParentID: req.ParentID, SortOrder: req.SortOrder, Remark: req.Remark, RequestID: platformRequestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.UpdateTenantDepartmentRes(*result)
	return &response, nil
}

// SetTenantDepartmentStatus 更新目标租户中部门的启用状态。写操作要求租户启用。
func (c *ProtectedControllerV1) SetTenantDepartmentStatus(ctx context.Context, req *v1.SetTenantDepartmentStatusReq) (*v1.SetTenantDepartmentStatusRes, error) {
	actor, err := c.platformRoleActor(ctx, true)
	if err != nil {
		return nil, err
	}
	result, err := c.departments.SetStatus(ctx, actor, req.DepartmentID, req.Status, platformRequestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.SetTenantDepartmentStatusRes(*result)
	return &response, nil
}

// DeleteTenantDepartment 删除目标租户中的指定部门。写操作要求租户启用。
func (c *ProtectedControllerV1) DeleteTenantDepartment(ctx context.Context, req *v1.DeleteTenantDepartmentReq) (*v1.DeleteTenantDepartmentRes, error) {
	actor, err := c.platformRoleActor(ctx, true)
	if err != nil {
		return nil, err
	}
	if err = c.departments.DeleteDepartment(ctx, actor, req.DepartmentID, platformRequestID(ctx)); err != nil {
		return nil, err
	}
	return &v1.DeleteTenantDepartmentRes{}, nil
}
