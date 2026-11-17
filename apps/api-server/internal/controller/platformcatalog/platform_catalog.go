package platformcatalog

import (
	platformCatalogAPI "api-server/api/platform/catalog"
	catalogService "api-server/internal/service/catalog"
	"api-server/internal/service/identity"
)

type ControllerV1 struct {
	service    *catalogService.Service
	management *identity.PlatformManagementService
}

func NewV1(service *catalogService.Service, management *identity.PlatformManagementService) *ControllerV1 {
	return &ControllerV1{service: service, management: management}
}

var _ platformCatalogAPI.ICatalogV1 = (*ControllerV1)(nil)
