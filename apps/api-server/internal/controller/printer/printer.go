package printer

import (
	"api-server/internal/pkg/xpyun"
	printerService "api-server/internal/service/printer"
)

type ControllerV1 struct {
	client  *xpyun.Client
	service *printerService.Service
}

// NewV1 构造云打印机控制器；client 为 nil 表示芯烨云未配置（未设置 XPYUN_USER）。
func NewV1(client *xpyun.Client) *ControllerV1 {
	return &ControllerV1{client: client}
}

// NewV1WithService 构造带打印机配置服务的控制器（门店打印机维护接口）。
func NewV1WithService(client *xpyun.Client, service *printerService.Service) *ControllerV1 {
	return &ControllerV1{client: client, service: service}
}
