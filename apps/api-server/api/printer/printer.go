package printer

import (
	"context"

	"api-server/api/printer/v1"
)

type IPrinterV1 interface {
	// Status 查询芯烨云打印机在线状态。
	Status(ctx context.Context, req *v1.StatusReq) (res *v1.StatusRes, err error)
}
