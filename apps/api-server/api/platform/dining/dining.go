package dining

import (
	"api-server/api/platform/dining/v1"
	"context"
)

type IDiningV1 interface {
	ListAreas(context.Context, *v1.ListAreasReq) (*v1.ListAreasRes, error)
	CreateArea(context.Context, *v1.CreateAreaReq) (*v1.CreateAreaRes, error)
	ListTables(context.Context, *v1.ListTablesReq) (*v1.ListTablesRes, error)
	CreateTable(context.Context, *v1.CreateTableReq) (*v1.CreateTableRes, error)
	OpenSession(context.Context, *v1.OpenSessionReq) (*v1.OpenSessionRes, error)
	CloseSession(context.Context, *v1.CloseSessionReq) (*v1.CloseSessionRes, error)
}
