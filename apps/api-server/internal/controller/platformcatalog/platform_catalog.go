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

// NewV1 构造平台商品目录模块 v1 控制器。
func NewV1(service *catalogService.Service, management *identity.PlatformManagementService) *ControllerV1 {
	return &ControllerV1{service: service, management: management}
}

var _ platformCatalogAPI.ICatalogV1 = (*ControllerV1)(nil)
