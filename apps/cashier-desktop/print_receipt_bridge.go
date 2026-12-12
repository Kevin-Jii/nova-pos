package main

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// PrintOrderReceipt 按需打印结账小票：结账后弹窗询问顾客，需要时调用，
// 打到前台类型打印机（服务端 PrintReceiptOnDemand）。
func (a *App) PrintOrderReceipt(orderID string) error {
	return a.cloud.PrintOrderReceipt(a.ctx, orderID)
}

// PrintOrderReceipt 调用服务端按需打印接口。
func (c *CloudClient) PrintOrderReceipt(ctx context.Context, orderID string) error {
	store, err := c.selectedStoreID()
	if err != nil {
		return err
	}
	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		return fmt.Errorf("缺少订单")
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(orderID) + "/print-receipt"
	return c.request(ctx, "POST", path, map[string]any{}, "", nil)
}
