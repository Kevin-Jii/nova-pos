package order

import (
	orderAPI "api-server/api/order"
	orderService "api-server/internal/service/order"
)

type ControllerV1 struct {
	service *orderService.Service
	payer   orderService.CashPayer
}

func NewV1(service *orderService.Service, payer orderService.CashPayer) *ControllerV1 {
	return &ControllerV1{service: service, payer: payer}
}

var _ orderAPI.IOrderV1 = (*ControllerV1)(nil)
