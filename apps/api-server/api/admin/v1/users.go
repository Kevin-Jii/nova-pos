package v1

import (
	"api-server/internal/model"
	"github.com/gogf/gf/v2/frame/g"
)

type ListUsersReq struct {
	g.Meta   `path:"/api/v1/admin/users" tags:"Admin users" method:"get" summary:"List tenant users" security:"Bearer"`
	Keyword  string `json:"keyword" in:"query" v:"length:0,128"`
	Status   uint   `json:"status" in:"query" v:"in:0,1,2"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListUsersRes model.ManagedUserPage

type GetUserReq struct {
	g.Meta `path:"/api/v1/admin/users/{userId}" tags:"Admin users" method:"get" summary:"Get tenant user" security:"Bearer"`
	UserID string `json:"userId" in:"path" v:"required|length:26,26"`
}
type GetUserRes model.ManagedUser

type CreateUserReq struct {
	g.Meta      `path:"/api/v1/admin/users" tags:"Admin users" method:"post" summary:"Create tenant user" security:"Bearer"`
	Username    string   `json:"username" v:"required|length:1,64"`
	DisplayName string   `json:"displayName" v:"required|length:1,128"`
	Phone       string   `json:"phone" v:"length:0,32"`
	Password    string   `json:"password" v:"required|length:10,72"`
	RoleIDs     []string `json:"roleIds"`
	StoreIDs    []string `json:"storeIds"`
}
type CreateUserRes model.ManagedUser

type UpdateUserReq struct {
	g.Meta      `path:"/api/v1/admin/users/{userId}" tags:"Admin users" method:"put" summary:"Update tenant user profile" security:"Bearer"`
	UserID      string `json:"userId" in:"path" v:"required|length:26,26"`
	DisplayName string `json:"displayName" v:"required|length:1,128"`
	Phone       string `json:"phone" v:"length:0,32"`
}
type UpdateUserRes model.ManagedUser

type SetUserStatusReq struct {
	g.Meta `path:"/api/v1/admin/users/{userId}/status" tags:"Admin users" method:"put" summary:"Enable or disable tenant user" security:"Bearer"`
	UserID string `json:"userId" in:"path" v:"required|length:26,26"`
	Status uint   `json:"status" v:"required|in:1,2"`
}
type SetUserStatusRes model.ManagedUser

type ResetUserPasswordReq struct {
	g.Meta   `path:"/api/v1/admin/users/{userId}/password" tags:"Admin users" method:"put" summary:"Reset tenant user password" security:"Bearer"`
	UserID   string `json:"userId" in:"path" v:"required|length:26,26"`
	Password string `json:"password" v:"required|length:10,72"`
}
type ResetUserPasswordRes struct {
	RevokedSessions bool `json:"revokedSessions"`
}

type ReplaceUserRolesReq struct {
	g.Meta  `path:"/api/v1/admin/users/{userId}/roles" tags:"Admin users" method:"put" summary:"Replace tenant user roles" security:"Bearer"`
	UserID  string   `json:"userId" in:"path" v:"required|length:26,26"`
	RoleIDs []string `json:"roleIds"`
}
type ReplaceUserRolesRes model.ManagedUser

type ReplaceUserStoresReq struct {
	g.Meta   `path:"/api/v1/admin/users/{userId}/stores" tags:"Admin users" method:"put" summary:"Replace tenant user stores" security:"Bearer"`
	UserID   string   `json:"userId" in:"path" v:"required|length:26,26"`
	StoreIDs []string `json:"storeIds"`
}
type ReplaceUserStoresRes model.ManagedUser

type ListRoleOptionsReq struct {
	g.Meta `path:"/api/v1/admin/user-options/roles" tags:"Admin users" method:"get" summary:"List assignable tenant roles" security:"Bearer"`
}
type ListRoleOptionsRes struct {
	Items []model.ManagedRole `json:"items"`
}
type ListStoreOptionsReq struct {
	g.Meta `path:"/api/v1/admin/user-options/stores" tags:"Admin users" method:"get" summary:"List assignable tenant stores" security:"Bearer"`
}
type ListStoreOptionsRes struct {
	Items []model.ManagedStore `json:"items"`
}
