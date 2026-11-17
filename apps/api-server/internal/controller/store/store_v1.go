package store

import (
	"context"

	"api-server/api/store/v1"
	"api-server/internal/consts"
	appMiddleware "api-server/internal/service/middleware"
	storeService "api-server/internal/service/store"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) GetStoreSettings(ctx context.Context, req *v1.GetStoreSettingsReq) (*v1.GetStoreSettingsRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetStoreSettings(ctx, actor, req.StoreID)
	if err != nil {
		return nil, err
	}
	response := v1.GetStoreSettingsRes(*value)
	return &response, nil
}

func (c *ControllerV1) UpdateStoreSettings(ctx context.Context, req *v1.UpdateStoreSettingsReq) (*v1.UpdateStoreSettingsRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.UpdateStoreSettings(ctx, actor, req.StoreID, storeService.UpdateStoreSettingsInput{
		Name: req.Name, Timezone: req.Timezone, BusinessDayCutoff: req.BusinessDayCutoff,
		BusinessHoursStart: req.BusinessHoursStart, BusinessHoursEnd: req.BusinessHoursEnd, RequestID: requestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.UpdateStoreSettingsRes(*value)
	return &response, nil
}

func (c *ControllerV1) SetStoreStatus(ctx context.Context, req *v1.SetStoreStatusReq) (*v1.SetStoreStatusRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SetStoreStatus(ctx, actor, req.StoreID, req.Status, requestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.SetStoreStatusRes(*value)
	return &response, nil
}

func selectedActor(ctx context.Context) (storeService.Actor, error) {
	claims, ok := appMiddleware.ClaimsFromContext(ctx)
	if !ok {
		return storeService.Actor{}, gerror.NewCode(consts.CodeUnauthenticated)
	}
	if claims.StoreID == "" {
		return storeService.Actor{}, gerror.NewCode(consts.CodeForbidden, "必须先选择门店")
	}
	return storeService.Actor{TenantID: claims.TenantID, UserID: claims.UserID, StoreID: claims.StoreID}, nil
}

func requestID(ctx context.Context) string {
	if request := ghttp.RequestFromCtx(ctx); request != nil {
		return request.Header.Get("X-Request-ID")
	}
	return ""
}
