package store

import (
	"context"

	"api-server/api/store/v1"
)

type IStoreV1 interface {
	GetStoreSettings(context.Context, *v1.GetStoreSettingsReq) (*v1.GetStoreSettingsRes, error)
	UpdateStoreSettings(context.Context, *v1.UpdateStoreSettingsReq) (*v1.UpdateStoreSettingsRes, error)
	SetStoreStatus(context.Context, *v1.SetStoreStatusReq) (*v1.SetStoreStatusRes, error)
}
