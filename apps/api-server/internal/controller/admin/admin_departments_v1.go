package admin

import (
	"context"

	v1 "api-server/api/admin/v1"
	"api-server/internal/service/identity"
)

// ListDepartments 校验管理身份后列出本租户部门。
func (c *ControllerV1) ListDepartments(ctx context.Context, _ *v1.ListDepartmentsReq) (*v1.ListDepartmentsRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.departments.ListDepartments(ctx, actor)
	if err != nil {
		return nil, err
	}
	response := v1.ListDepartmentsRes(result)
	return &response, nil
}

// GetDepartment 校验管理身份后获取指定部门详情。
func (c *ControllerV1) GetDepartment(ctx context.Context, req *v1.GetDepartmentReq) (*v1.GetDepartmentRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.departments.GetDepartment(ctx, actor, req.DepartmentID)
	if err != nil {
		return nil, err
	}
	response := v1.GetDepartmentRes(*result)
	return &response, nil
}

// CreateDepartment 校验管理身份后创建部门，并带上请求 ID。
func (c *ControllerV1) CreateDepartment(ctx context.Context, req *v1.CreateDepartmentReq) (*v1.CreateDepartmentRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.departments.CreateDepartment(ctx, actor, identity.CreateManagedDepartmentInput{
		Name: req.Name, ParentID: req.ParentID, SortOrder: req.SortOrder, Remark: req.Remark, RequestID: requestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.CreateDepartmentRes(*result)
	return &response, nil
}

// UpdateDepartment 校验管理身份后更新部门信息，并带上请求 ID。
func (c *ControllerV1) UpdateDepartment(ctx context.Context, req *v1.UpdateDepartmentReq) (*v1.UpdateDepartmentRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.departments.UpdateDepartment(ctx, actor, req.DepartmentID, identity.UpdateManagedDepartmentInput{
		Name: req.Name, ParentID: req.ParentID, SortOrder: req.SortOrder, Remark: req.Remark, RequestID: requestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.UpdateDepartmentRes(*result)
	return &response, nil
}

// SetDepartmentStatus 校验管理身份后更新部门启用状态。
func (c *ControllerV1) SetDepartmentStatus(ctx context.Context, req *v1.SetDepartmentStatusReq) (*v1.SetDepartmentStatusRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.departments.SetStatus(ctx, actor, req.DepartmentID, req.Status, requestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.SetDepartmentStatusRes(*result)
	return &response, nil
}

// DeleteDepartment 校验管理身份后删除指定部门。
func (c *ControllerV1) DeleteDepartment(ctx context.Context, req *v1.DeleteDepartmentReq) (*v1.DeleteDepartmentRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	if err = c.departments.DeleteDepartment(ctx, actor, req.DepartmentID, requestID(ctx)); err != nil {
		return nil, err
	}
	return &v1.DeleteDepartmentRes{}, nil
}
