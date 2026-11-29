package platformorder

import (
	platformOrderAPI "api-server/api/platform/order"
	"api-server/internal/service/identity"
	orderService "api-server/internal/service/order"
)

type ControllerV1 struct {
	service    orderService.Port
	management *identity.PlatformManagementService
}

// NewV1 构造平台订单模块 v1 控制器。
func NewV1(service orderService.Port, management *identity.PlatformManagementService) *ControllerV1 {
	return &ControllerV1{service: service, management: management}
}

var _ platformOrderAPI.IOrderV1 = (*ControllerV1)(nil)
