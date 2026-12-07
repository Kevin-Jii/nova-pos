package catalog

import (
	"context"

	catalogAPI "api-server/api/catalog"
	catalogService "api-server/internal/service/catalog"
)

// PublicControllerV1 是顾客端公开菜单控制器（免登录）。
type PublicControllerV1 struct{ service *catalogService.Service }

// NewPublicV1 构造公开菜单控制器。
func NewPublicV1(service *catalogService.Service) *PublicControllerV1 {
	return &PublicControllerV1{service: service}
}

var _ catalogAPI.ICatalogPublicV1 = (*PublicControllerV1)(nil)

// GetPublicMenu 返回门店最新已发布菜单（服务端快照价，叠加实时沽清与库存）。
func (c *PublicControllerV1) GetPublicMenu(ctx context.Context, req *catalogAPI.GetPublicMenuReq) (*catalogAPI.GetPublicMenuRes, error) {
	value, err := c.service.GetPublicMenu(ctx, req.TenantID, req.StoreID)
	if err != nil {
		return nil, err
	}
	res := catalogAPI.GetPublicMenuRes(*value)
	return &res, nil
}
