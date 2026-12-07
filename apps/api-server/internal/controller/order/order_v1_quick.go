package order

import (
	"context"

	"api-server/api/order/v1"
)

// CreateQuickOrder 校验已选门店后按幂等键创建快速收银金额单。
func (c *ControllerV1) CreateQuickOrder(ctx context.Context, req *v1.CreateQuickOrderReq) (*v1.CreateQuickOrderRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.CreateQuickOrder(ctx, actor, req.StoreID, req.IdempotencyKey, req.Amount, req.Note)
	if err != nil {
		return nil, err
	}
	response := v1.CreateQuickOrderRes(*result)
	return &response, nil
}
