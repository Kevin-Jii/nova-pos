package model

import "time"

// QuickOrderCommand 是快速收银金额单的落单命令：无菜品明细、无菜单快照、
// 无就餐会话，金额即订单总额，落单直接 confirmed 进入可支付状态。
// 金额来自收银员输入（接口层已校验范围），不经菜单定价与门店计费规则。
type QuickOrderCommand struct {
	TenantID        string
	StoreID         string
	OrderID         string
	RequestID       string
	RequestSHA256   string
	Amount          int64 // 收款金额（分）
	Note            string
	ActorID         string
	PlatformActorID string
	CreatedAt       time.Time
}

// QuickOrderResult 是金额单创建结果，同时作为幂等响应体落库，
// 幂等重放时原样返回（Idempotent 置 true）。
type QuickOrderResult struct {
	ID          string    `json:"id"`
	OrderNo     string    `json:"orderNo"`
	Status      string    `json:"status"`
	TotalAmount int64     `json:"totalAmount"`
	CreatedAt   time.Time `json:"createdAt"`
	Idempotent  bool      `json:"idempotent"`
}
