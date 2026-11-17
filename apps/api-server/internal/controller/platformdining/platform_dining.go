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

func NewV1(service diningService.Port, management *identity.PlatformManagementService) *ControllerV1 {
	return &ControllerV1{service: service, management: management}
}

var _ platformDiningAPI.IDiningV1 = (*ControllerV1)(nil)
