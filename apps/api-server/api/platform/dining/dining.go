package dining

import (
	"api-server/api/platform/dining/v1"
	"context"
)

type IDiningV1 interface {
	// ListAreas 以平台管理员身份列出目标租户指定门店的用餐区域。
	ListAreas(context.Context, *v1.ListAreasReq) (*v1.ListAreasRes, error)
	// CreateArea 以平台管理员身份在目标租户指定门店创建用餐区域。
	CreateArea(context.Context, *v1.CreateAreaReq) (*v1.CreateAreaRes, error)
	// ListTables 以平台管理员身份列出目标租户指定门店的桌台，可按区域过滤。
	ListTables(context.Context, *v1.ListTablesReq) (*v1.ListTablesRes, error)
	// CreateTable 以平台管理员身份在目标租户指定门店创建桌台。
	CreateTable(context.Context, *v1.CreateTableReq) (*v1.CreateTableRes, error)
	// OpenSession 以平台管理员身份为目标租户指定门店的桌台开台。
	OpenSession(context.Context, *v1.OpenSessionReq) (*v1.OpenSessionRes, error)
	// CloseSession 以平台管理员身份关闭目标租户指定门店的用餐会话。
	CloseSession(context.Context, *v1.CloseSessionReq) (*v1.CloseSessionRes, error)
}
