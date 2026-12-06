package printer

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"api-server/api/printer/v1"
)

// Status 查询芯烨云打印机在线状态。
func (c *ControllerV1) Status(ctx context.Context, req *v1.StatusReq) (*v1.StatusRes, error) {
	if c.client == nil {
		return nil, gerror.New("芯烨云未配置：请设置 XPYUN_USER / XPYUN_USER_KEY 环境变量")
	}
	resp := c.client.QueryPrinterStatus(req.Sn)
	if resp == nil || resp.Content == nil {
		return nil, gerror.New("芯烨云无响应")
	}
	return &v1.StatusRes{
		Configured: true,
		Sn:         req.Sn,
		Code:       resp.Content.Code,
		Msg:        resp.Content.Msg,
		Data:       resp.Content.Data,
	}, nil
}
