package platformdining

import (
	"context"

	"api-server/api/platform/dining/v1"
	"api-server/internal/consts"
	diningService "api-server/internal/service/dining"
	appMiddleware "api-server/internal/service/middleware"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) ListAreas(ctx context.Context, req *v1.ListAreasReq) (*v1.ListAreasRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	items, err := c.service.ListAreas(ctx, actor, req.StoreID)
	if err != nil {
		return nil, err
	}
	return &v1.ListAreasRes{Items: items}, nil
}
func (c *ControllerV1) CreateArea(ctx context.Context, req *v1.CreateAreaReq) (*v1.CreateAreaRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.CreateArea(ctx, actor, req.StoreID, diningService.CreateAreaInput{Code: req.Code, Name: req.Name, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	res := v1.CreateAreaRes(*value)
	return &res, nil
}
func (c *ControllerV1) ListTables(ctx context.Context, req *v1.ListTablesReq) (*v1.ListTablesRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	items, err := c.service.ListTables(ctx, actor, req.StoreID, req.AreaID)
	if err != nil {
		return nil, err
	}
	return &v1.ListTablesRes{Items: items}, nil
}
func (c *ControllerV1) CreateTable(ctx context.Context, req *v1.CreateTableReq) (*v1.CreateTableRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.CreateTable(ctx, actor, req.StoreID, diningService.CreateTableInput{AreaID: req.AreaID, Code: req.Code, Name: req.Name, Kind: req.Kind, Capacity: req.Capacity, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	res := v1.CreateTableRes(*value)
	return &res, nil
}
func (c *ControllerV1) OpenSession(ctx context.Context, req *v1.OpenSessionReq) (*v1.OpenSessionRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.OpenSession(ctx, actor, req.StoreID, req.TableID, diningService.OpenSessionInput{GuestCount: req.GuestCount, ServiceMode: req.ServiceMode, Note: req.Note})
	if err != nil {
		return nil, err
	}
	res := v1.OpenSessionRes(*value)
	return &res, nil
}
func (c *ControllerV1) CloseSession(ctx context.Context, req *v1.CloseSessionReq) (*v1.CloseSessionRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.CloseSession(ctx, actor, req.StoreID, req.SessionID)
	if err != nil {
		return nil, err
	}
	res := v1.CloseSessionRes(*value)
	return &res, nil
}
func (c *ControllerV1) selectedActor(ctx context.Context) (diningService.Actor, error) {
	claims, ok := appMiddleware.PlatformClaimsFromContext(ctx)
	if !ok {
		return diningService.Actor{}, gerror.NewCode(consts.CodeUnauthenticated)
	}
	tenant, ok := appMiddleware.TargetTenantFromContext(ctx)
	if !ok || tenant.ID == "" || tenant.Status != 1 {
		return diningService.Actor{}, gerror.NewCode(consts.CodeForbidden, "未建立可信目标租户上下文")
	}
	storeID := g.RequestFromCtx(ctx).GetRouter("storeId").String()
	store, err := c.management.ResolveActiveStore(ctx, tenant.ID, storeID)
	if err != nil {
		return diningService.Actor{}, err
	}
	return diningService.Actor{TenantID: tenant.ID, PlatformAdminID: claims.PlatformAdminID, StoreID: store.ID}, nil
}
