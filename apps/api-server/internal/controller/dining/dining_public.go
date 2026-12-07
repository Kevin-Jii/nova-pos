package dining

import (
	"context"

	diningAPI "api-server/api/dining"
	diningService "api-server/internal/service/dining"
)

// PublicControllerV1 是顾客扫码点餐的公开控制器（免登录，桌码 token 即凭证）。
type PublicControllerV1 struct{ service *diningService.Service }

// NewPublicV1 构造公开桌码控制器。
func NewPublicV1(service *diningService.Service) *PublicControllerV1 {
	return &PublicControllerV1{service: service}
}

var _ diningAPI.IDiningPublicV1 = (*PublicControllerV1)(nil)

// ResolveTable 按桌码 token 解析桌台（限流、租户隔离与扫码统计在服务层完成）。
func (c *PublicControllerV1) ResolveTable(ctx context.Context, req *diningAPI.ResolveTableReq) (*diningAPI.ResolveTableRes, error) {
	value, err := c.service.ResolveTable(ctx, req.QRToken)
	if err != nil {
		return nil, err
	}
	res := diningAPI.ResolveTableRes(*value)
	return &res, nil
}
