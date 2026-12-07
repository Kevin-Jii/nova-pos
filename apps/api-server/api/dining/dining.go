package dining

import (
	"api-server/api/dining/v1"
	"context"
)

type IDiningV1 interface {
	// ListAreas 列出指定门店的用餐区域。
	ListAreas(context.Context, *v1.ListAreasReq) (*v1.ListAreasRes, error)
	// CreateArea 在指定门店创建用餐区域。
	CreateArea(context.Context, *v1.CreateAreaReq) (*v1.CreateAreaRes, error)
	// UpdateArea 更新指定门店的用餐区域。
	UpdateArea(context.Context, *v1.UpdateAreaReq) (*v1.UpdateAreaRes, error)
	// ReorderAreas 按给定顺序调整指定门店的全部用餐区域。
	ReorderAreas(context.Context, *v1.ReorderAreasReq) (*v1.ReorderAreasRes, error)
	// SetAreaStatus 启用或停用指定门店的用餐区域。
	SetAreaStatus(context.Context, *v1.SetAreaStatusReq) (*v1.SetAreaStatusRes, error)
	// ListTables 列出指定门店的桌台，可按区域过滤。
	ListTables(context.Context, *v1.ListTablesReq) (*v1.ListTablesRes, error)
	// CreateTable 在指定门店创建桌台。
	CreateTable(context.Context, *v1.CreateTableReq) (*v1.CreateTableRes, error)
	// UpdateTable 更新指定门店的桌台。
	UpdateTable(context.Context, *v1.UpdateTableReq) (*v1.UpdateTableRes, error)
	// SetTableStatus 启用或停用指定门店的桌台。
	SetTableStatus(context.Context, *v1.SetTableStatusReq) (*v1.SetTableStatusRes, error)
	// GetTableMiniCode 生成指定桌台的小程序码图片。
	GetTableMiniCode(context.Context, *v1.GetTableMiniCodeReq) (*v1.GetTableMiniCodeRes, error)
	// SetTableQRStatus 启用或停用指定桌台的桌码。
	SetTableQRStatus(context.Context, *v1.SetTableQRStatusReq) (*v1.SetTableQRStatusRes, error)
	// ResetTableQR 重置指定桌台的桌码 token。
	ResetTableQR(context.Context, *v1.ResetTableQRReq) (*v1.ResetTableQRRes, error)
	// OpenSession 为指定桌台开台。
	OpenSession(context.Context, *v1.OpenSessionReq) (*v1.OpenSessionRes, error)
	// CloseSession 关闭指定用餐会话。
	CloseSession(context.Context, *v1.CloseSessionReq) (*v1.CloseSessionRes, error)
}
