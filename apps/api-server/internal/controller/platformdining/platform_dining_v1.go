package platformdining

import (
	"context"

	"api-server/api/platform/dining/v1"
	"api-server/internal/consts"
	diningService "api-server/internal/service/dining"
	appMiddleware "api-server/internal/service/middleware"
	"github.com/gogf/gf/v2/frame/g"
)

// ListAreas 以平台目标租户身份列出指定门店的用餐区域。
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

// CreateArea 以平台目标租户身份在指定门店创建用餐区域。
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

// UpdateArea 以平台目标租户身份更新指定门店的用餐区域。
func (c *ControllerV1) UpdateArea(ctx context.Context, req *v1.UpdateAreaReq) (*v1.UpdateAreaRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.UpdateArea(ctx, actor, req.StoreID, req.AreaID, diningService.UpdateAreaInput{Code: req.Code, Name: req.Name, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	res := v1.UpdateAreaRes(*value)
	return &res, nil
}

// ReorderAreas 以平台目标租户身份按给定顺序调整指定门店的全部用餐区域。
func (c *ControllerV1) ReorderAreas(ctx context.Context, req *v1.ReorderAreasReq) (*v1.ReorderAreasRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	items, err := c.service.ReorderAreas(ctx, actor, req.StoreID, req.AreaIDs)
	if err != nil {
		return nil, err
	}
	return &v1.ReorderAreasRes{Items: items}, nil
}

// SetAreaStatus 以平台目标租户身份启用或停用指定门店的用餐区域。
func (c *ControllerV1) SetAreaStatus(ctx context.Context, req *v1.SetAreaStatusReq) (*v1.SetAreaStatusRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SetAreaStatus(ctx, actor, req.StoreID, req.AreaID, req.Status)
	if err != nil {
		return nil, err
	}
	res := v1.SetAreaStatusRes(*value)
	return &res, nil
}

// ListTables 以平台目标租户身份列出指定门店的桌台，可按区域过滤。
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

// CreateTable 以平台目标租户身份在指定门店创建桌台。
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

// UpdateTable 以平台目标租户身份更新指定门店的桌台。
func (c *ControllerV1) UpdateTable(ctx context.Context, req *v1.UpdateTableReq) (*v1.UpdateTableRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.UpdateTable(ctx, actor, req.StoreID, req.TableID, diningService.UpdateTableInput{AreaID: req.AreaID, Code: req.Code, Name: req.Name, Capacity: req.Capacity, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	res := v1.UpdateTableRes(*value)
	return &res, nil
}

// SetTableStatus 以平台目标租户身份启用或停用指定门店的桌台。
func (c *ControllerV1) SetTableStatus(ctx context.Context, req *v1.SetTableStatusReq) (*v1.SetTableStatusRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SetTableStatus(ctx, actor, req.StoreID, req.TableID, req.Status)
	if err != nil {
		return nil, err
	}
	res := v1.SetTableStatusRes(*value)
	return &res, nil
}

// OpenSession 以平台目标租户身份为指定桌台开台。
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

// CloseSession 以平台目标租户身份关闭指定用餐会话。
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

// selectedActor 从平台管理员与目标租户上下文解析可操作的门店执行者；租户不可用或门店无效时拒绝。
func (c *ControllerV1) selectedActor(ctx context.Context) (diningService.Actor, error) {
	claims, ok := appMiddleware.PlatformClaimsFromContext(ctx)
	if !ok {
		return diningService.Actor{}, fail(consts.CodeUnauthenticated)
	}
	tenant, ok := appMiddleware.TargetTenantFromContext(ctx)
	if !ok || tenant.ID == "" || tenant.Status != 1 {
		return diningService.Actor{}, fail(consts.CodeForbidden, "未建立可信目标租户上下文")
	}
	storeID := g.RequestFromCtx(ctx).GetRouter("storeId").String()
	store, err := c.management.ResolveActiveStore(ctx, tenant.ID, storeID)
	if err != nil {
		return diningService.Actor{}, err
	}
	return diningService.Actor{TenantID: tenant.ID, PlatformAdminID: claims.PlatformAdminID, StoreID: store.ID}, nil
}
