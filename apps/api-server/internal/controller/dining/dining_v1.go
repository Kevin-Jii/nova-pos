package dining

import (
	"context"

	"api-server/api/dining/v1"
	"api-server/internal/consts"
	diningService "api-server/internal/service/dining"
	appMiddleware "api-server/internal/service/middleware"

	"github.com/gogf/gf/v2/net/ghttp"
)

// ListAreas 校验已选门店后列出用餐区域。
func (c *ControllerV1) ListAreas(ctx context.Context, req *v1.ListAreasReq) (*v1.ListAreasRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	items, err := c.service.ListAreas(ctx, actor, req.StoreID)
	if err != nil {
		return nil, err
	}
	return &v1.ListAreasRes{Items: items}, nil
}

// CreateArea 校验已选门店后创建用餐区域。
func (c *ControllerV1) CreateArea(ctx context.Context, req *v1.CreateAreaReq) (*v1.CreateAreaRes, error) {
	actor, err := selectedActor(ctx)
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

// UpdateArea 校验已选门店后更新用餐区域。
func (c *ControllerV1) UpdateArea(ctx context.Context, req *v1.UpdateAreaReq) (*v1.UpdateAreaRes, error) {
	actor, err := selectedActor(ctx)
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

// ReorderAreas 校验已选门店后按给定顺序调整全部用餐区域。
func (c *ControllerV1) ReorderAreas(ctx context.Context, req *v1.ReorderAreasReq) (*v1.ReorderAreasRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	items, err := c.service.ReorderAreas(ctx, actor, req.StoreID, req.AreaIDs)
	if err != nil {
		return nil, err
	}
	return &v1.ReorderAreasRes{Items: items}, nil
}

// SetAreaStatus 校验已选门店后启用或停用用餐区域。
func (c *ControllerV1) SetAreaStatus(ctx context.Context, req *v1.SetAreaStatusReq) (*v1.SetAreaStatusRes, error) {
	actor, err := selectedActor(ctx)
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

// ListTables 校验已选门店后列出桌台，可按区域过滤。
func (c *ControllerV1) ListTables(ctx context.Context, req *v1.ListTablesReq) (*v1.ListTablesRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	items, err := c.service.ListTables(ctx, actor, req.StoreID, req.AreaID)
	if err != nil {
		return nil, err
	}
	return &v1.ListTablesRes{Items: items}, nil
}

// GetTableMiniCode 校验已选门店后生成桌台小程序码图片。
func (c *ControllerV1) GetTableMiniCode(ctx context.Context, req *v1.GetTableMiniCodeReq) (*v1.GetTableMiniCodeRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetTableMiniCode(ctx, actor, req.StoreID, req.TableID, req.Version)
	if err != nil {
		return nil, err
	}
	res := v1.GetTableMiniCodeRes(*value)
	return &res, nil
}

// SetTableQRStatus 校验已选门店后启用或停用桌码。
func (c *ControllerV1) SetTableQRStatus(ctx context.Context, req *v1.SetTableQRStatusReq) (*v1.SetTableQRStatusRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SetTableQRStatus(ctx, actor, req.StoreID, req.TableID, req.Status, requestID(ctx))
	if err != nil {
		return nil, err
	}
	res := v1.SetTableQRStatusRes(*value)
	return &res, nil
}

// ResetTableQR 校验已选门店后重置桌码 token。
func (c *ControllerV1) ResetTableQR(ctx context.Context, req *v1.ResetTableQRReq) (*v1.ResetTableQRRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.ResetTableQR(ctx, actor, req.StoreID, req.TableID, requestID(ctx))
	if err != nil {
		return nil, err
	}
	res := v1.ResetTableQRRes(*value)
	return &res, nil
}

// requestID 从当前请求头读取 X-Request-ID（审计用）。
func requestID(ctx context.Context) string {
	if request := ghttp.RequestFromCtx(ctx); request != nil {
		return request.Header.Get("X-Request-ID")
	}
	return ""
}

// CreateTable 校验已选门店后创建桌台。
func (c *ControllerV1) CreateTable(ctx context.Context, req *v1.CreateTableReq) (*v1.CreateTableRes, error) {
	actor, err := selectedActor(ctx)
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

// UpdateTable 校验已选门店后更新桌台的桌号、名称、容纳人数和所属区域。
func (c *ControllerV1) UpdateTable(ctx context.Context, req *v1.UpdateTableReq) (*v1.UpdateTableRes, error) {
	actor, err := selectedActor(ctx)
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

// SetTableStatus 校验已选门店后启用或停用桌台。
func (c *ControllerV1) SetTableStatus(ctx context.Context, req *v1.SetTableStatusReq) (*v1.SetTableStatusRes, error) {
	actor, err := selectedActor(ctx)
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

// OpenSession 校验已选门店后为指定桌台开台。
func (c *ControllerV1) OpenSession(ctx context.Context, req *v1.OpenSessionReq) (*v1.OpenSessionRes, error) {
	actor, err := selectedActor(ctx)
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

// CloseSession 校验已选门店后关闭指定用餐会话。
func (c *ControllerV1) CloseSession(ctx context.Context, req *v1.CloseSessionReq) (*v1.CloseSessionRes, error) {
	actor, err := selectedActor(ctx)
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

// TransferSession 校验已选门店后把会话整体转到目标空闲桌台。
func (c *ControllerV1) TransferSession(ctx context.Context, req *v1.TransferSessionReq) (*v1.TransferSessionRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.TransferSession(ctx, actor, req.StoreID, req.SessionID, diningService.TransferSessionInput{TargetTableID: req.TargetTableID})
	if err != nil {
		return nil, err
	}
	res := v1.TransferSessionRes(*value)
	return &res, nil
}

// MergeSession 校验已选门店后把源会话未结束订单合并到目标桌台会话。
func (c *ControllerV1) MergeSession(ctx context.Context, req *v1.MergeSessionReq) (*v1.MergeSessionRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.MergeSession(ctx, actor, req.StoreID, req.SessionID, diningService.MergeSessionInput{TargetTableID: req.TargetTableID})
	if err != nil {
		return nil, err
	}
	res := v1.MergeSessionRes(*value)
	return &res, nil
}

// selectedActor 从上下文取出已登录且已选门店的桌台操作者，否则返回未登录或禁止访问。
func selectedActor(ctx context.Context) (diningService.Actor, error) {
	claims, ok := appMiddleware.ClaimsFromContext(ctx)
	if !ok {
		return diningService.Actor{}, fail(consts.CodeUnauthenticated)
	}
	if claims.StoreID == "" {
		return diningService.Actor{}, fail(consts.CodeForbidden, "必须先选择门店")
	}
	return diningService.Actor{TenantID: claims.TenantID, UserID: claims.UserID, StoreID: claims.StoreID}, nil
}
