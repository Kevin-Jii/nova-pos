package v1

import (
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

// CreateQuickOrderReq 是快速收银金额单创建接口：收银员直接输入金额生成订单，
// 无菜品明细、无菜单快照，落单即已确认可支付；后续收款、退款走订单既有通道。
type CreateQuickOrderReq struct {
	g.Meta         `path:"/stores/{storeId}/quick-orders" tags:"订单管理" method:"post" summary:"创建快速收银金额单" security:"Bearer"`
	StoreID        string `json:"storeId" in:"path" v:"required|length:1,26"`
	IdempotencyKey string `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
	Amount         int64  `json:"amount" v:"required|min:1|max:100000000#收款金额必须在 0.01 元到 1000000 元之间"`
	Note           string `json:"note" v:"length:0,500"`
}
type CreateQuickOrderRes model.QuickOrderResult
