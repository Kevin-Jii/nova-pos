package printer

import "api-server/internal/pkg/xpyun"

type ControllerV1 struct {
	client *xpyun.Client
}

// NewV1 构造云打印机控制器；client 为 nil 表示芯烨云未配置（未设置 XPYUN_USER）。
func NewV1(client *xpyun.Client) *ControllerV1 {
	return &ControllerV1{client: client}
}
