package v1

import (
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

type ListDepartmentsReq struct {
	g.Meta `path:"/api/v1/admin/departments" tags:"部门管理" method:"get" summary:"查询租户组织部门树" security:"Bearer"`
}
type ListDepartmentsRes model.ManagedDepartmentList

type GetDepartmentReq struct {
	g.Meta       `path:"/api/v1/admin/departments/{departmentId}" tags:"部门管理" method:"get" summary:"获取租户组织部门详情" security:"Bearer"`
	DepartmentID string `json:"departmentId" in:"path" v:"required|length:26,26"`
}
type GetDepartmentRes model.ManagedDepartment

type CreateDepartmentReq struct {
	g.Meta    `path:"/api/v1/admin/departments" tags:"部门管理" method:"post" summary:"创建租户组织部门" security:"Bearer"`
	Name      string `json:"name" v:"required|length:1,128"`
	ParentID  string `json:"parentId" v:"length:0,26"`
	SortOrder int    `json:"sortOrder"`
	Remark    string `json:"remark" v:"length:0,255"`
}
type CreateDepartmentRes model.ManagedDepartment

type UpdateDepartmentReq struct {
	g.Meta       `path:"/api/v1/admin/departments/{departmentId}" tags:"部门管理" method:"put" summary:"更新租户组织部门" security:"Bearer"`
	DepartmentID string `json:"departmentId" in:"path" v:"required|length:26,26"`
	Name         string `json:"name" v:"required|length:1,128"`
	ParentID     string `json:"parentId" v:"length:0,26"`
	SortOrder    int    `json:"sortOrder"`
	Remark       string `json:"remark" v:"length:0,255"`
}
type UpdateDepartmentRes model.ManagedDepartment

type SetDepartmentStatusReq struct {
	g.Meta       `path:"/api/v1/admin/departments/{departmentId}/status" tags:"部门管理" method:"put" summary:"启用或停用租户组织部门" security:"Bearer"`
	DepartmentID string `json:"departmentId" in:"path" v:"required|length:26,26"`
	Status       uint   `json:"status" v:"required|in:0,1"`
}
type SetDepartmentStatusRes model.ManagedDepartment

type DeleteDepartmentReq struct {
	g.Meta       `path:"/api/v1/admin/departments/{departmentId}" tags:"部门管理" method:"delete" summary:"删除租户组织部门" security:"Bearer"`
	DepartmentID string `json:"departmentId" in:"path" v:"required|length:26,26"`
}
type DeleteDepartmentRes struct{}
