package system

import (
	"context"

	"api-server/api/system/v1"
)

// Health 返回 API 存活状态和固定的服务名。
func (c *ControllerV1) Health(ctx context.Context, req *v1.HealthReq) (*v1.HealthRes, error) {
	return &v1.HealthRes{
		Status:  "ok",
		Service: "nova-pos-api",
	}, nil
}
