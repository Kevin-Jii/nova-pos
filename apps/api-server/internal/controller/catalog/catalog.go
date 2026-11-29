package catalog

import (
	catalogAPI "api-server/api/catalog"
	catalogService "api-server/internal/service/catalog"
)

type ControllerV1 struct{ service *catalogService.Service }

// NewV1 构造门店商品目录模块 v1 控制器。
func NewV1(service *catalogService.Service) *ControllerV1 { return &ControllerV1{service: service} }

var _ catalogAPI.ICatalogV1 = (*ControllerV1)(nil)
