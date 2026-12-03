package store

import (
	"context"

	"api-server/api/store/v1"
	"api-server/internal/consts"
	appMiddleware "api-server/internal/service/middleware"
	storeService "api-server/internal/service/store"

	"github.com/gogf/gf/v2/net/ghttp"
)

// GetStoreSettings 校验已选门店后查询该门店的营业设置。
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

// UpdateStoreSettings 校验已选门店后更新营业设置，并带上请求 ID。
func (c *ControllerV1) UpdateStoreSettings(ctx context.Context, req *v1.UpdateStoreSettingsReq) (*v1.UpdateStoreSettingsRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.UpdateStoreSettings(ctx, actor, req.StoreID, storeService.UpdateStoreSettingsInput{
		Name: req.Name, Timezone: req.Timezone, BusinessDayCutoff: req.BusinessDayCutoff,
		BusinessHoursStart: req.BusinessHoursStart, BusinessHoursEnd: req.BusinessHoursEnd,
		ServiceChargeRateBasisPoints: req.ServiceChargeRateBasisPoints,
		PackagingFeeAmount:           req.PackagingFeeAmount,
		RoundingMode:                 req.RoundingMode,
		RefundApprovalRequired:       req.RefundApprovalRequired,
		RequestID:                    requestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.UpdateStoreSettingsRes(*value)
	return &response, nil
}

// SetStoreStatus 校验已选门店后更新门店启用状态。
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

// selectedActor 从上下文取出已登录且已选门店的操作者，否则返回未登录或禁止访问。
func selectedActor(ctx context.Context) (storeService.Actor, error) {
	claims, ok := appMiddleware.ClaimsFromContext(ctx)
	if !ok {
		return storeService.Actor{}, fail(consts.CodeUnauthenticated)
	}
	if claims.StoreID == "" {
		return storeService.Actor{}, fail(consts.CodeForbidden, "必须先选择门店")
	}
	return storeService.Actor{TenantID: claims.TenantID, UserID: claims.UserID, StoreID: claims.StoreID}, nil
}

// requestID 从当前请求头读取 X-Request-ID。
func requestID(ctx context.Context) string {
	if request := ghttp.RequestFromCtx(ctx); request != nil {
		return request.Header.Get("X-Request-ID")
	}
	return ""
}
