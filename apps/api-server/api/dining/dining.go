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
	// ListTables 列出指定门店的桌台，可按区域过滤。
	ListTables(context.Context, *v1.ListTablesReq) (*v1.ListTablesRes, error)
	// CreateTable 在指定门店创建桌台。
	CreateTable(context.Context, *v1.CreateTableReq) (*v1.CreateTableRes, error)
	// OpenSession 为指定桌台开台。
	OpenSession(context.Context, *v1.OpenSessionReq) (*v1.OpenSessionRes, error)
	// CloseSession 关闭指定用餐会话。
	CloseSession(context.Context, *v1.CloseSessionReq) (*v1.CloseSessionRes, error)
}
