package v1

import (
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

type MyMenusReq struct {
	g.Meta `path:"/api/v1/platform/me/menus" tags:"平台菜单" method:"get" summary:"获取平台管理员可见菜单树" security:"PlatformBearer"`
}
type MyMenusRes struct {
	Menus []*model.MenuNode `json:"menus"`
}

type ListMenusReq struct {
	g.Meta `path:"/api/v1/platform/menus" tags:"平台菜单" method:"get" summary:"查询全部菜单定义树" security:"PlatformBearer"`
}
type ListMenusRes struct {
	Items []*model.ManagedMenu `json:"items"`
}

type ListMenuPermissionOptionsReq struct {
	g.Meta `path:"/api/v1/platform/menu-options/permissions" tags:"平台菜单" method:"get" summary:"查询可关联的权限码" security:"PlatformBearer"`
}
type ListMenuPermissionOptionsRes struct {
	Items []model.ManagedPermission `json:"items"`
}

type CreateMenuReq struct {
	g.Meta         `path:"/api/v1/platform/menus" tags:"平台菜单" method:"post" summary:"创建菜单定义" security:"PlatformBearer"`
	Name           string `json:"name" v:"required|length:1,64"`
	Route          string `json:"route" v:"length:0,128"`
	Icon           string `json:"icon" v:"length:0,64"`
	ParentID       string `json:"parentId" v:"length:0,26"`
	MenuType       string `json:"menuType" v:"required|in:directory,page,action"`
	SortOrder      int    `json:"sortOrder" v:"min:0|max:9999"`
	Visible        *bool  `json:"visible"`
	PermissionCode string `json:"permissionCode" v:"length:0,128"`
	Audience       string `json:"audience" v:"required|in:platform,tenant,all"`
}
type CreateMenuRes model.ManagedMenu

type UpdateMenuReq struct {
	g.Meta         `path:"/api/v1/platform/menus/{menuId}" tags:"平台菜单" method:"put" summary:"更新菜单定义" security:"PlatformBearer"`
	MenuID         string `json:"menuId" in:"path" v:"required|length:26,26"`
	Name           string `json:"name" v:"required|length:1,64"`
	Route          string `json:"route" v:"length:0,128"`
	Icon           string `json:"icon" v:"length:0,64"`
	ParentID       string `json:"parentId" v:"length:0,26"`
	MenuType       string `json:"menuType" v:"required|in:directory,page,action"`
	SortOrder      int    `json:"sortOrder" v:"min:0|max:9999"`
	Visible        *bool  `json:"visible"`
	PermissionCode string `json:"permissionCode" v:"length:0,128"`
	Audience       string `json:"audience" v:"required|in:platform,tenant,all"`
}
type UpdateMenuRes model.ManagedMenu

type DeleteMenuReq struct {
	g.Meta `path:"/api/v1/platform/menus/{menuId}" tags:"平台菜单" method:"delete" summary:"删除菜单定义" security:"PlatformBearer"`
	MenuID string `json:"menuId" in:"path" v:"required|length:26,26"`
}
type DeleteMenuRes struct {
	Deleted bool `json:"deleted"`
}
