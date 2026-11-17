package v1

import (
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

type ListTenantRolesReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/roles" tags:"平台角色权限" method:"get" summary:"查询目标租户角色列表" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	Keyword  string `json:"keyword" in:"query" v:"length:0,128"`
	Status   uint   `json:"status" in:"query" v:"in:0,1,2"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListTenantRolesRes model.ManagedRolePage

type GetTenantRoleReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/roles/{roleId}" tags:"平台角色权限" method:"get" summary:"获取目标租户角色详情" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	RoleID   string `json:"roleId" in:"path" v:"required|length:26,26"`
}
type GetTenantRoleRes model.ManagedRoleDetail

type CreateTenantRoleReq struct {
	g.Meta        `path:"/api/v1/platform/tenants/{tenantId}/roles" tags:"平台角色权限" method:"post" summary:"创建目标租户角色" security:"PlatformBearer"`
	TenantID      string   `json:"tenantId" in:"path" v:"required|length:26,26"`
	Code          string   `json:"code" v:"required|length:1,64"`
	Name          string   `json:"name" v:"required|length:1,128"`
	DataScope     string   `json:"dataScope" v:"required|in:self,assigned_stores,tenant"`
	PermissionIDs []string `json:"permissionIds"`
	MenuIDs       []string `json:"menuIds"`
}
type CreateTenantRoleRes model.ManagedRoleDetail

type UpdateTenantRoleReq struct {
	g.Meta    `path:"/api/v1/platform/tenants/{tenantId}/roles/{roleId}" tags:"平台角色权限" method:"put" summary:"更新目标租户角色" security:"PlatformBearer"`
	TenantID  string `json:"tenantId" in:"path" v:"required|length:26,26"`
	RoleID    string `json:"roleId" in:"path" v:"required|length:26,26"`
	Name      string `json:"name" v:"required|length:1,128"`
	DataScope string `json:"dataScope" v:"required|in:self,assigned_stores,tenant"`
}
type UpdateTenantRoleRes model.ManagedRoleDetail

type SetTenantRoleStatusReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/roles/{roleId}/status" tags:"平台角色权限" method:"put" summary:"启用或停用目标租户角色" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	RoleID   string `json:"roleId" in:"path" v:"required|length:26,26"`
	Status   uint   `json:"status" v:"required|in:1,2"`
}
type SetTenantRoleStatusRes model.ManagedRoleDetail

type ReplaceTenantRoleGrantsReq struct {
	g.Meta        `path:"/api/v1/platform/tenants/{tenantId}/roles/{roleId}/permissions" tags:"平台角色权限" method:"put" summary:"更新目标租户角色权限与菜单" security:"PlatformBearer"`
	TenantID      string   `json:"tenantId" in:"path" v:"required|length:26,26"`
	RoleID        string   `json:"roleId" in:"path" v:"required|length:26,26"`
	PermissionIDs []string `json:"permissionIds"`
	MenuIDs       []string `json:"menuIds"`
}
type ReplaceTenantRoleGrantsRes model.ManagedRoleDetail

type ListTenantRoleMembersReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/roles/{roleId}/members" tags:"平台角色权限" method:"get" summary:"查询目标租户角色成员" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	RoleID   string `json:"roleId" in:"path" v:"required|length:26,26"`
	Keyword  string `json:"keyword" in:"query" v:"length:0,128"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListTenantRoleMembersRes model.ManagedRoleMemberPage

type AddTenantRoleMemberReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/roles/{roleId}/members" tags:"平台角色权限" method:"post" summary:"将员工加入目标租户角色" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	RoleID   string `json:"roleId" in:"path" v:"required|length:26,26"`
	UserID   string `json:"userId" v:"required|length:26,26"`
}
type AddTenantRoleMemberRes model.ManagedRoleDetail

type RemoveTenantRoleMemberReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/roles/{roleId}/members/{userId}" tags:"平台角色权限" method:"delete" summary:"将员工移出目标租户角色" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	RoleID   string `json:"roleId" in:"path" v:"required|length:26,26"`
	UserID   string `json:"userId" in:"path" v:"required|length:26,26"`
}
type RemoveTenantRoleMemberRes model.ManagedRoleDetail

type ListTenantRoleMemberCandidatesReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/roles/{roleId}/member-candidates" tags:"平台角色权限" method:"get" summary:"查询可加入目标租户角色的员工" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	RoleID   string `json:"roleId" in:"path" v:"required|length:26,26"`
	Keyword  string `json:"keyword" in:"query" v:"length:0,128"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListTenantRoleMemberCandidatesRes model.ManagedRoleMemberPage

type GetTenantPermissionTreeReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/role-options/permissions" tags:"平台角色权限" method:"get" summary:"查询目标租户可配置的权限树" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
}
type GetTenantPermissionTreeRes model.PermissionTree
