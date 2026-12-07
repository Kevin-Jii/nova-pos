package catalog

import (
	"context"

	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

// GetPublicMenuReq 是顾客端获取已发布菜单的请求（免登录，路径即租户隔离边界）。
type GetPublicMenuReq struct {
	g.Meta   `path:"/api/v1/public/tenants/{tenantId}/stores/{storeId}/menu" tags:"公开点餐" method:"get" summary:"获取门店已发布菜单（顾客端）"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:1,26"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:1,26"`
}

type GetPublicMenuRes model.PublicMenu

// ICatalogPublicV1 是顾客端公开菜单接口。
type ICatalogPublicV1 interface {
	GetPublicMenu(ctx context.Context, req *GetPublicMenuReq) (res *GetPublicMenuRes, err error)
}
