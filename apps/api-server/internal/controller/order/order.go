package order

import (
	orderAPI "api-server/api/order"
	orderService "api-server/internal/service/order"
)

type ControllerV1 struct{ service *orderService.Service }

func NewV1(service *orderService.Service) *ControllerV1 { return &ControllerV1{service: service} }

var _ orderAPI.IOrderV1 = (*ControllerV1)(nil)
