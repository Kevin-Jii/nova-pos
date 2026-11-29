package dining

import (
	diningAPI "api-server/api/dining"
	diningService "api-server/internal/service/dining"
)

type ControllerV1 struct{ service *diningService.Service }

// NewV1 构造门店桌台模块 v1 控制器。
func NewV1(service *diningService.Service) *ControllerV1 { return &ControllerV1{service: service} }

var _ diningAPI.IDiningV1 = (*ControllerV1)(nil)
