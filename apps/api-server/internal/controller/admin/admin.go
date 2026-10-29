package admin

import (
	adminAPI "api-server/api/admin"
	"api-server/internal/service/identity"
)

type ControllerV1 struct {
	service *identity.UserManagementService
}

func NewV1(service *identity.UserManagementService) *ControllerV1 {
	return &ControllerV1{service: service}
}

var _ adminAPI.IAdminV1 = (*ControllerV1)(nil)
