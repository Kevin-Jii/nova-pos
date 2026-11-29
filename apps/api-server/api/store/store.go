package store

import (
	"context"

	"api-server/api/store/v1"
)

type IStoreV1 interface {
	// GetStoreSettings 查询指定门店的营业设置。
	GetStoreSettings(context.Context, *v1.GetStoreSettingsReq) (*v1.GetStoreSettingsRes, error)
	// UpdateStoreSettings 更新指定门店的营业设置。
	UpdateStoreSettings(context.Context, *v1.UpdateStoreSettingsReq) (*v1.UpdateStoreSettingsRes, error)
	// SetStoreStatus 更新指定门店的启用状态。
	SetStoreStatus(context.Context, *v1.SetStoreStatusReq) (*v1.SetStoreStatusRes, error)
}
