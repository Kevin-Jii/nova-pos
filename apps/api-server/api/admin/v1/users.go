package v1

import (
	"api-server/internal/model"
	"github.com/gogf/gf/v2/frame/g"
)

type ListUsersReq struct {
	g.Meta   `path:"/api/v1/admin/users" tags:"用户管理" method:"get" summary:"查询租户用户列表" security:"Bearer"`
	Keyword  string `json:"keyword" in:"query" v:"length:0,128"`
	Status   uint   `json:"status" in:"query" v:"in:0,1,2"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListUsersRes model.ManagedUserPage

type GetUserReq struct {
	g.Meta `path:"/api/v1/admin/users/{userId}" tags:"用户管理" method:"get" summary:"获取租户用户详情" security:"Bearer"`
	UserID string `json:"userId" in:"path" v:"required|length:26,26"`
}
type GetUserRes model.ManagedUser

type CreateUserReq struct {
	g.Meta       `path:"/api/v1/admin/users" tags:"用户管理" method:"post" summary:"创建租户用户" security:"Bearer"`
	Username     string   `json:"username" v:"required|length:1,64"`
	DisplayName  string   `json:"displayName" v:"required|length:1,128"`
	Phone        string   `json:"phone" v:"length:0,32"`
	Password     string   `json:"password" v:"required|length:10,72"`
	RoleIDs      []string `json:"roleIds"`
	StoreIDs     []string `json:"storeIds"`
	DepartmentID string   `json:"departmentId"`
}
type CreateUserRes model.ManagedUser

type UpdateUserReq struct {
	g.Meta       `path:"/api/v1/admin/users/{userId}" tags:"用户管理" method:"put" summary:"更新租户用户资料" security:"Bearer"`
	UserID       string `json:"userId" in:"path" v:"required|length:26,26"`
	DisplayName  string `json:"displayName" v:"required|length:1,128"`
	Phone        string `json:"phone" v:"length:0,32"`
	DepartmentID string `json:"departmentId"`
}
type UpdateUserRes model.ManagedUser

type SetUserStatusReq struct {
	g.Meta `path:"/api/v1/admin/users/{userId}/status" tags:"用户管理" method:"put" summary:"启用或停用租户用户" security:"Bearer"`
	UserID string `json:"userId" in:"path" v:"required|length:26,26"`
	Status uint   `json:"status" v:"required|in:1,2"`
}
type SetUserStatusRes model.ManagedUser

type ResetUserPasswordReq struct {
	g.Meta   `path:"/api/v1/admin/users/{userId}/password" tags:"用户管理" method:"put" summary:"重置租户用户密码" security:"Bearer"`
	UserID   string `json:"userId" in:"path" v:"required|length:26,26"`
	Password string `json:"password" v:"required|length:10,72"`
}
type ResetUserPasswordRes struct {
	RevokedSessions bool `json:"revokedSessions"`
}

type ReplaceUserRolesReq struct {
	g.Meta  `path:"/api/v1/admin/users/{userId}/roles" tags:"用户管理" method:"put" summary:"更新租户用户角色" security:"Bearer"`
	UserID  string   `json:"userId" in:"path" v:"required|length:26,26"`
	RoleIDs []string `json:"roleIds"`
}
type ReplaceUserRolesRes model.ManagedUser

type ReplaceUserStoresReq struct {
	g.Meta   `path:"/api/v1/admin/users/{userId}/stores" tags:"用户管理" method:"put" summary:"更新租户用户门店范围" security:"Bearer"`
	UserID   string   `json:"userId" in:"path" v:"required|length:26,26"`
	StoreIDs []string `json:"storeIds"`
}
type ReplaceUserStoresRes model.ManagedUser

type ListRoleOptionsReq struct {
	g.Meta `path:"/api/v1/admin/user-options/roles" tags:"用户管理" method:"get" summary:"查询可分配的租户角色" security:"Bearer"`
}
type ListRoleOptionsRes struct {
	Items []model.ManagedRole `json:"items"`
}
type ListStoreOptionsReq struct {
	g.Meta `path:"/api/v1/admin/user-options/stores" tags:"用户管理" method:"get" summary:"查询可分配的租户门店" security:"Bearer"`
}
type ListStoreOptionsRes struct {
	Items []model.ManagedStore `json:"items"`
}
