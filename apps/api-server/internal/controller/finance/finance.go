package finance

import (
	financeAPI "api-server/api/finance"
	financeService "api-server/internal/service/finance"
)

type ControllerV1 struct{ service *financeService.Service }

func NewV1(service *financeService.Service) *ControllerV1 { return &ControllerV1{service: service} }

var _ financeAPI.IFinanceV1 = (*ControllerV1)(nil)
