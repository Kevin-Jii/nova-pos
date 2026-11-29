package platformdining

import (
	platformDiningAPI "api-server/api/platform/dining"
	diningService "api-server/internal/service/dining"
	"api-server/internal/service/identity"
)

type ControllerV1 struct {
	service    diningService.Port
	management *identity.PlatformManagementService
}

// NewV1 构造平台桌台模块 v1 控制器。
func NewV1(service diningService.Port, management *identity.PlatformManagementService) *ControllerV1 {
	return &ControllerV1{service: service, management: management}
}

var _ platformDiningAPI.IDiningV1 = (*ControllerV1)(nil)
