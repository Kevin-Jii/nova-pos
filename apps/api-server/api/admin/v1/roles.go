package v1

import (
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

type ListRolesReq struct {
	g.Meta   `path:"/api/v1/admin/roles" tags:"角色权限" method:"get" summary:"查询租户角色列表" security:"Bearer"`
	Keyword  string `json:"keyword" in:"query" v:"length:0,128"`
	Status   uint   `json:"status" in:"query" v:"in:0,1,2"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListRolesRes model.ManagedRolePage

type GetRoleReq struct {
	g.Meta `path:"/api/v1/admin/roles/{roleId}" tags:"角色权限" method:"get" summary:"获取租户角色详情" security:"Bearer"`
	RoleID string `json:"roleId" in:"path" v:"required|length:26,26"`
}
type GetRoleRes model.ManagedRoleDetail

type CreateRoleReq struct {
	g.Meta        `path:"/api/v1/admin/roles" tags:"角色权限" method:"post" summary:"创建租户角色" security:"Bearer"`
	Code          string   `json:"code" v:"required|length:1,64"`
	Name          string   `json:"name" v:"required|length:1,128"`
	DataScope     string   `json:"dataScope" v:"required|in:self,assigned_stores,tenant"`
	PermissionIDs []string `json:"permissionIds"`
	MenuIDs       []string `json:"menuIds"`
}
type CreateRoleRes model.ManagedRoleDetail

type UpdateRoleReq struct {
	g.Meta    `path:"/api/v1/admin/roles/{roleId}" tags:"角色权限" method:"put" summary:"更新租户角色" security:"Bearer"`
	RoleID    string `json:"roleId" in:"path" v:"required|length:26,26"`
	Name      string `json:"name" v:"required|length:1,128"`
	DataScope string `json:"dataScope" v:"required|in:self,assigned_stores,tenant"`
}
type UpdateRoleRes model.ManagedRoleDetail

type SetRoleStatusReq struct {
	g.Meta `path:"/api/v1/admin/roles/{roleId}/status" tags:"角色权限" method:"put" summary:"启用或停用租户角色" security:"Bearer"`
	RoleID string `json:"roleId" in:"path" v:"required|length:26,26"`
	Status uint   `json:"status" v:"required|in:1,2"`
}
type SetRoleStatusRes model.ManagedRoleDetail

type ReplaceRoleGrantsReq struct {
	g.Meta        `path:"/api/v1/admin/roles/{roleId}/permissions" tags:"角色权限" method:"put" summary:"更新租户角色权限树" security:"Bearer"`
	RoleID        string   `json:"roleId" in:"path" v:"required|length:26,26"`
	PermissionIDs []string `json:"permissionIds"`
	MenuIDs       []string `json:"menuIds"`
}
type ReplaceRoleGrantsRes model.ManagedRoleDetail

type ListRoleMembersReq struct {
	g.Meta   `path:"/api/v1/admin/roles/{roleId}/members" tags:"角色权限" method:"get" summary:"查询角色成员列表" security:"Bearer"`
	RoleID   string `json:"roleId" in:"path" v:"required|length:26,26"`
	Keyword  string `json:"keyword" in:"query" v:"length:0,128"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListRoleMembersRes model.ManagedRoleMemberPage

type AddRoleMemberReq struct {
	g.Meta `path:"/api/v1/admin/roles/{roleId}/members" tags:"角色权限" method:"post" summary:"将员工加入角色" security:"Bearer"`
	RoleID string `json:"roleId" in:"path" v:"required|length:26,26"`
	UserID string `json:"userId" v:"required|length:26,26"`
}
type AddRoleMemberRes model.ManagedRoleDetail

type RemoveRoleMemberReq struct {
	g.Meta `path:"/api/v1/admin/roles/{roleId}/members/{userId}" tags:"角色权限" method:"delete" summary:"将员工移出角色" security:"Bearer"`
	RoleID string `json:"roleId" in:"path" v:"required|length:26,26"`
	UserID string `json:"userId" in:"path" v:"required|length:26,26"`
}
type RemoveRoleMemberRes model.ManagedRoleDetail

type ListRoleMemberCandidatesReq struct {
	g.Meta   `path:"/api/v1/admin/roles/{roleId}/member-candidates" tags:"角色权限" method:"get" summary:"查询可加入角色的员工" security:"Bearer"`
	RoleID   string `json:"roleId" in:"path" v:"required|length:26,26"`
	Keyword  string `json:"keyword" in:"query" v:"length:0,128"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListRoleMemberCandidatesRes model.ManagedRoleMemberPage

type GetPermissionTreeReq struct {
	g.Meta `path:"/api/v1/admin/role-options/permissions" tags:"角色权限" method:"get" summary:"查询可配置的权限树" security:"Bearer"`
}
type GetPermissionTreeRes model.PermissionTree
