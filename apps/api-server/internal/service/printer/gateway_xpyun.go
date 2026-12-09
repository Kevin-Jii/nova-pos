package printer

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"api-server/internal/pkg/xpyun"
	xpmodel "api-server/internal/pkg/xpyun/model"
)

// 本文件是芯烨云 SDK 的隔离适配层：把原始客户端（协议响应 *XPYunResp）适配为
// 服务层的语义 Gateway（Go error + 语义返回值）。协议响应码、状态字段解析等
// SDK 细节只在这里出现，服务层不再接触 SDK 类型。打印类调用不做自动重试：
// 云打印提交结果未知时重试可能重复出单，失败由调用方按业务语义处理。

// xpyunGateway 是 Gateway 的芯烨云实现。
type xpyunGateway struct {
	client *xpyun.Client
}

// NewXpyunGateway 把芯烨云原始客户端包装为打印机服务的 Gateway（cmd 装配用）；
// client 为 nil 时返回 nil（未配置芯烨云，服务层按无网关处理）。
func NewXpyunGateway(client *xpyun.Client) Gateway {
	if client == nil {
		return nil
	}
	return &xpyunGateway{client: client}
}

func (g *xpyunGateway) AddPrinter(sn, name string) error {
	return gatewayError(g.client.AddPrinter(sn, name))
}

func (g *xpyunGateway) DelPrinter(snList []string) error {
	return gatewayError(g.client.DelPrinter(snList))
}

func (g *xpyunGateway) UpdatePrinter(sn, name string) error {
	return gatewayError(g.client.UpdatePrinter(sn, name))
}

func (g *xpyunGateway) PrintReceipt(sn, content string, copies int) error {
	return gatewayError(g.client.PrintReceipt(sn, content, copies))
}

// QueryPrinterStatus 查询在线状态（0 离线 / 1 在线正常 / 2 在线异常）；
// 查询失败返回 -1 与 error，状态字段无法解析时返回 -1 与 nil（视为未知）。
func (g *xpyunGateway) QueryPrinterStatus(sn string) (int, error) {
	resp := g.client.QueryPrinterStatus(sn)
	if err := gatewayError(resp); err != nil {
		return -1, err
	}
	switch value := resp.Content.Data.(type) {
	case float64:
		return int(value), nil
	case int:
		return value, nil
	case string:
		if parsed, err := strconv.Atoi(strings.TrimSpace(value)); err == nil {
			return parsed, nil
		}
	}
	return -1, nil
}

// gatewayError 把芯烨云协议响应统一映射为 error：成功（code=0）返回 nil；
// 无响应内容时按传输失败处理；业务失败带芯烨云返回的消息（缺失时用错误码）。
func gatewayError(resp *xpmodel.XPYunResp) error {
	if resp == nil || resp.Content == nil {
		return errors.New("芯烨云无响应")
	}
	if resp.Content.Code == 0 {
		return nil
	}
	if msg := strings.TrimSpace(resp.Content.Msg); msg != "" {
		return errors.New(msg)
	}
	return fmt.Errorf("芯烨云返回错误码 %d", resp.Content.Code)
}
