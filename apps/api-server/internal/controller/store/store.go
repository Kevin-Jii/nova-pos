package store

import (
	storeAPI "api-server/api/store"
	storeService "api-server/internal/service/store"
)

type ControllerV1 struct{ service *storeService.Service }

func NewV1(service *storeService.Service) *ControllerV1 { return &ControllerV1{service: service} }

var _ storeAPI.IStoreV1 = (*ControllerV1)(nil)
