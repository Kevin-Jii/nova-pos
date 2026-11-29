package finance

import (
	financeAPI "api-server/api/finance"
	financeService "api-server/internal/service/finance"
)

type ControllerV1 struct{ service *financeService.Service }

// NewV1 构造收银财务模块 v1 控制器。
func NewV1(service *financeService.Service) *ControllerV1 { return &ControllerV1{service: service} }

var _ financeAPI.IFinanceV1 = (*ControllerV1)(nil)
