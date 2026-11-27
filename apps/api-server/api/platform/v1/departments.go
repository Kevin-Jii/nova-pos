package v1

import (
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

type ListTenantDepartmentsReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/departments" tags:"平台部门管理" method:"get" summary:"查询目标租户组织部门树" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
}
type ListTenantDepartmentsRes model.ManagedDepartmentList

type GetTenantDepartmentReq struct {
	g.Meta       `path:"/api/v1/platform/tenants/{tenantId}/departments/{departmentId}" tags:"平台部门管理" method:"get" summary:"获取目标租户组织部门详情" security:"PlatformBearer"`
	TenantID     string `json:"tenantId" in:"path" v:"required|length:26,26"`
	DepartmentID string `json:"departmentId" in:"path" v:"required|length:26,26"`
}
type GetTenantDepartmentRes model.ManagedDepartment

type CreateTenantDepartmentReq struct {
	g.Meta    `path:"/api/v1/platform/tenants/{tenantId}/departments" tags:"平台部门管理" method:"post" summary:"创建目标租户组织部门" security:"PlatformBearer"`
	TenantID  string `json:"tenantId" in:"path" v:"required|length:26,26"`
	Name      string `json:"name" v:"required|length:1,128"`
	ParentID  string `json:"parentId" v:"length:0,26"`
	SortOrder int    `json:"sortOrder"`
	Remark    string `json:"remark" v:"length:0,255"`
}
type CreateTenantDepartmentRes model.ManagedDepartment

type UpdateTenantDepartmentReq struct {
	g.Meta       `path:"/api/v1/platform/tenants/{tenantId}/departments/{departmentId}" tags:"平台部门管理" method:"put" summary:"更新目标租户组织部门" security:"PlatformBearer"`
	TenantID     string `json:"tenantId" in:"path" v:"required|length:26,26"`
	DepartmentID string `json:"departmentId" in:"path" v:"required|length:26,26"`
	Name         string `json:"name" v:"required|length:1,128"`
	ParentID     string `json:"parentId" v:"length:0,26"`
	SortOrder    int    `json:"sortOrder"`
	Remark       string `json:"remark" v:"length:0,255"`
}
type UpdateTenantDepartmentRes model.ManagedDepartment

type SetTenantDepartmentStatusReq struct {
	g.Meta       `path:"/api/v1/platform/tenants/{tenantId}/departments/{departmentId}/status" tags:"平台部门管理" method:"put" summary:"启用或停用目标租户组织部门" security:"PlatformBearer"`
	TenantID     string `json:"tenantId" in:"path" v:"required|length:26,26"`
	DepartmentID string `json:"departmentId" in:"path" v:"required|length:26,26"`
	Status       uint   `json:"status" v:"required|in:0,1"`
}
type SetTenantDepartmentStatusRes model.ManagedDepartment

type DeleteTenantDepartmentReq struct {
	g.Meta       `path:"/api/v1/platform/tenants/{tenantId}/departments/{departmentId}" tags:"平台部门管理" method:"delete" summary:"删除目标租户组织部门" security:"PlatformBearer"`
	TenantID     string `json:"tenantId" in:"path" v:"required|length:26,26"`
	DepartmentID string `json:"departmentId" in:"path" v:"required|length:26,26"`
}
type DeleteTenantDepartmentRes struct{}
