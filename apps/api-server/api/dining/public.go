package dining

import (
	"context"

	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

// ResolveTableReq 是顾客扫码后的公开桌码解析请求：免登录，qrToken 本身即凭证，
// 服务端按 token 做租户隔离解析并限流，路径与小程序 api/table.ts 的拟定契约一致。
type ResolveTableReq struct {
	g.Meta  `path:"/api/v1/public/tables/resolve" tags:"公开点餐" method:"post" summary:"解析桌码"`
	QRToken string `json:"qrToken" v:"required|length:1,64"`
}
type ResolveTableRes model.ResolvedTableContext

type IDiningPublicV1 interface {
	// ResolveTable 按桌码 token 解析租户、门店、桌台与已发布菜单版本。
	ResolveTable(context.Context, *ResolveTableReq) (*ResolveTableRes, error)
}
