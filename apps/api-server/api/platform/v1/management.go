package v1

import (
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

type ListTenantsReq struct {
	g.Meta   `path:"/api/v1/platform/tenants" tags:"平台租户管理" method:"get" summary:"查询所有租户" security:"PlatformBearer"`
	Keyword  string `json:"keyword" in:"query" v:"length:0,128"`
	Status   uint   `json:"status" in:"query" v:"in:0,1,2"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListTenantsRes model.ManagedTenantPage

type GetTenantReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}" tags:"平台租户管理" method:"get" summary:"获取租户详情" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
}
type GetTenantRes model.ManagedTenant

type ListTenantUsersReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/users" tags:"平台员工管理" method:"get" summary:"查询目标租户员工" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	Keyword  string `json:"keyword" in:"query" v:"length:0,128"`
	Status   uint   `json:"status" in:"query" v:"in:0,1,2"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListTenantUsersRes model.ManagedUserPage

type GetTenantUserReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/users/{userId}" tags:"平台员工管理" method:"get" summary:"获取目标租户员工详情" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	UserID   string `json:"userId" in:"path" v:"required|length:26,26"`
}
type GetTenantUserRes model.ManagedUser

type CreateTenantUserReq struct {
	g.Meta       `path:"/api/v1/platform/tenants/{tenantId}/users" tags:"平台员工管理" method:"post" summary:"创建目标租户员工" security:"PlatformBearer"`
	TenantID     string   `json:"tenantId" in:"path" v:"required|length:26,26"`
	Username     string   `json:"username" v:"required|length:1,64"`
	DisplayName  string   `json:"displayName" v:"required|length:1,128"`
	Phone        string   `json:"phone" v:"length:0,32"`
	Password     string   `json:"password" v:"required|length:10,72"`
	RoleIDs      []string `json:"roleIds"`
	StoreIDs     []string `json:"storeIds"`
	DepartmentID string   `json:"departmentId"`
}
type CreateTenantUserRes model.ManagedUser

type UpdateTenantUserReq struct {
	g.Meta       `path:"/api/v1/platform/tenants/{tenantId}/users/{userId}" tags:"平台员工管理" method:"put" summary:"更新目标租户员工" security:"PlatformBearer"`
	TenantID     string `json:"tenantId" in:"path" v:"required|length:26,26"`
	UserID       string `json:"userId" in:"path" v:"required|length:26,26"`
	DisplayName  string `json:"displayName" v:"required|length:1,128"`
	Phone        string `json:"phone" v:"length:0,32"`
	DepartmentID string `json:"departmentId"`
}
type UpdateTenantUserRes model.ManagedUser

type SetTenantUserStatusReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/users/{userId}/status" tags:"平台员工管理" method:"put" summary:"启用或停用目标租户员工" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	UserID   string `json:"userId" in:"path" v:"required|length:26,26"`
	Status   uint   `json:"status" v:"required|in:1,2"`
}
type SetTenantUserStatusRes model.ManagedUser

type ResetTenantUserPasswordReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/users/{userId}/password" tags:"平台员工管理" method:"put" summary:"重置目标租户员工密码" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	UserID   string `json:"userId" in:"path" v:"required|length:26,26"`
	Password string `json:"password" v:"required|length:10,72"`
}
type ResetTenantUserPasswordRes struct {
	RevokedSessions bool `json:"revokedSessions"`
}

type ReplaceTenantUserRolesReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/users/{userId}/roles" tags:"平台员工管理" method:"put" summary:"更新目标租户员工角色" security:"PlatformBearer"`
	TenantID string   `json:"tenantId" in:"path" v:"required|length:26,26"`
	UserID   string   `json:"userId" in:"path" v:"required|length:26,26"`
	RoleIDs  []string `json:"roleIds"`
}
type ReplaceTenantUserRolesRes model.ManagedUser

type ReplaceTenantUserStoresReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/users/{userId}/stores" tags:"平台员工管理" method:"put" summary:"更新目标租户员工门店" security:"PlatformBearer"`
	TenantID string   `json:"tenantId" in:"path" v:"required|length:26,26"`
	UserID   string   `json:"userId" in:"path" v:"required|length:26,26"`
	StoreIDs []string `json:"storeIds"`
}
type ReplaceTenantUserStoresRes model.ManagedUser

type ListTenantRoleOptionsReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/user-options/roles" tags:"平台员工管理" method:"get" summary:"查询目标租户可分配角色" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
}
type ListTenantRoleOptionsRes struct {
	Items []model.ManagedRole `json:"items"`
}

type ListTenantStoreOptionsReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/user-options/stores" tags:"平台员工管理" method:"get" summary:"查询目标租户门店" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
}
type ListTenantStoreOptionsRes struct {
	Items []model.ManagedStore `json:"items"`
}

type CreateTenantStoreInput struct {
	Name              string `json:"name" v:"required|length:1,128"`
	BusinessDayCutoff string `json:"businessDayCutoff" v:"length:0,8"`
}

type CreateTenantReq struct {
	g.Meta `path:"/api/v1/platform/tenants" tags:"平台租户管理" method:"post" summary:"创建餐厅租户" security:"PlatformBearer"`
	Name   string                 `json:"name" v:"required|length:1,128"`
	Store  CreateTenantStoreInput `json:"store" v:"required"`
}
type CreateTenantRes model.ManagedTenant

type UpdateTenantReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}" tags:"平台租户管理" method:"put" summary:"更新餐厅资料" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	Name     string `json:"name" v:"required|length:1,128"`
}
type UpdateTenantRes model.ManagedTenant

type SetTenantStatusReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/status" tags:"平台租户管理" method:"put" summary:"启用或停用餐厅" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	Status   uint   `json:"status" v:"required|in:1,2"`
}
type SetTenantStatusRes model.ManagedTenant

type ListTenantStoresReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores" tags:"平台门店管理" method:"get" summary:"查询餐厅全部门店" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
}
type ListTenantStoresRes struct {
	Items []model.ManagedStore `json:"items"`
}

type CreateTenantStoreReq struct {
	g.Meta            `path:"/api/v1/platform/tenants/{tenantId}/stores" tags:"平台门店管理" method:"post" summary:"为餐厅创建门店" security:"PlatformBearer"`
	TenantID          string `json:"tenantId" in:"path" v:"required|length:26,26"`
	Name              string `json:"name" v:"required|length:1,128"`
	BusinessDayCutoff string `json:"businessDayCutoff" v:"length:0,8"`
}
type CreateTenantStoreRes model.ManagedStore

type UpdateTenantStoreReq struct {
	g.Meta            `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}" tags:"平台门店管理" method:"put" summary:"更新餐厅门店" security:"PlatformBearer"`
	TenantID          string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID           string `json:"storeId" in:"path" v:"required|length:26,26"`
	Name              string `json:"name" v:"required|length:1,128"`
	BusinessDayCutoff string `json:"businessDayCutoff" v:"length:0,8"`
}
type UpdateTenantStoreRes model.ManagedStore

type SetTenantStoreStatusReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/status" tags:"平台门店管理" method:"put" summary:"启用或停用餐厅门店" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:26,26"`
	Status   uint   `json:"status" v:"required|in:1,2"`
}
type SetTenantStoreStatusRes model.ManagedStore
