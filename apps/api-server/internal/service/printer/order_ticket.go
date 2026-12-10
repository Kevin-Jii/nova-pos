package printer

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

// 自动打印触发（订单确认出后厨单、支付入账出前台小票）。
// 本文件的方法实现 order / finance 服务定义的打印通知接口：调用方在订单状态
// 推进或支付入账成功后调用，方法内部异步执行并吞掉全部错误只记日志——打印是
// 订单流程的旁路，失败绝不回滚订单或支付。是否真正出单由门店打印设置开关与
// 对应用途的启用打印机共同决定。

// TicketRepository 是订单小票数据加载能力（可选能力）：由 MySQL 仓储实现，
// 未实现时自动打印静默跳过（与 order.PublicOrderRepository 同一模式）。
type TicketRepository interface {
	// LoadOrderTicket 加载一张小票所需的订单头、明细行与已付金额；订单不存在时返回 nil。
	LoadOrderTicket(ctx context.Context, tenantID, storeID, orderID string) (*orderTicket, error)
	// FindOrderByOutTradeNo 按微信商户订单号定位订单（支付回调上下文只有商户订单号）。
	FindOrderByOutTradeNo(ctx context.Context, tenantID, outTradeNo string) (storeID string, orderID string, err error)
}

// orderTicket 是一张小票的全部数据（金额单位：分）。
type orderTicket struct {
	OrderNo         string
	OrderType       string
	StoreName       string
	TableName       string
	GuestCount      uint
	Note            string
	CreatedAt       time.Time
	SubtotalAmount  int64
	DiscountAmount  int64
	ServiceAmount   int64
	PackagingAmount int64
	RoundingAmount  int64
	TotalAmount     int64
	PaidAmount      int64
	Items           []orderTicketItem
}

// orderTicketItem 是小票上的一行菜品。
type orderTicketItem struct {
	ProductName string
	SKUName     string
	SpecText    string
	Quantity    uint
	UnitPrice   int64
	Total       int64
	Note        string
	BatchNo     uint
}

// NotifyOrderConfirmed 订单确认后打印后厨单（门店开启自动打印后厨单时）。
func (s *Service) NotifyOrderConfirmed(ctx context.Context, tenantID, storeID, orderID string) {
	s.dispatchTicket(ctx, tenantID, storeID, orderID, model.PrinterPurposeKitchen, 0)
}

// NotifyOrderItemsAdded 加菜批次落单后打印该批次后厨单，只含新批次菜品。
func (s *Service) NotifyOrderItemsAdded(ctx context.Context, tenantID, storeID, orderID string, batchNo uint) {
	s.dispatchTicket(ctx, tenantID, storeID, orderID, model.PrinterPurposeKitchen, batchNo)
}

// NotifyOrderPaid 订单收到一笔支付后打印前台小票（门店开启自动打印前台小票时）。
// 混合支付的部分收款不打小票，结清的那一笔才出票（见 printOrderTicket）。
func (s *Service) NotifyOrderPaid(ctx context.Context, tenantID, storeID, orderID string) {
	s.dispatchTicket(ctx, tenantID, storeID, orderID, model.PrinterPurposeReceipt, 0)
}

// NotifyWechatOrderPaid 微信支付结算入账后打印前台小票：回调上下文只有商户
// 订单号，先定位订单再走与 NotifyOrderPaid 相同的路径。
func (s *Service) NotifyWechatOrderPaid(ctx context.Context, tenantID, outTradeNo string) {
	repo, ok := s.repository.(TicketRepository)
	if !ok || repo == nil || s.gateway == nil {
		return
	}
	storeID, orderID, err := repo.FindOrderByOutTradeNo(ctx, tenantID, outTradeNo)
	if err != nil {
		g.Log().Warningf(ctx, "自动打印：按商户订单号定位订单失败 tenant=%s outTradeNo=%s：%v", tenantID, outTradeNo, err)
		return
	}
	if orderID == "" {
		return
	}
	s.dispatchTicket(ctx, tenantID, storeID, orderID, model.PrinterPurposeReceipt, 0)
}

// dispatchTicket 异步执行一次自动打印：脱离请求上下文，避免调用方等待云打印
// 往返；内部错误只记日志。
func (s *Service) dispatchTicket(ctx context.Context, tenantID, storeID, orderID, purpose string, batchNo uint) {
	if s.gateway == nil || tenantID == "" || storeID == "" || orderID == "" {
		return
	}
	repo, ok := s.repository.(TicketRepository)
	if !ok || repo == nil {
		return
	}
	detached := context.WithoutCancel(ctx)
	go func() {
		printCtx, cancel := context.WithTimeout(detached, 30*time.Second)
		defer cancel()
		if err := s.printOrderTicket(printCtx, repo, tenantID, storeID, orderID, purpose, batchNo); err != nil {
			g.Log().Warningf(printCtx, "自动打印失败 tenant=%s store=%s order=%s purpose=%s：%v", tenantID, storeID, orderID, purpose, err)
		}
	}()
}

// printOrderTicket 按打印设置开关加载订单数据并向对应用途的每台启用打印机出单。
func (s *Service) printOrderTicket(ctx context.Context, repo TicketRepository, tenantID, storeID, orderID, purpose string, batchNo uint) error {
	settings, err := s.repository.GetPrintSettings(ctx, tenantID, storeID)
	if err != nil {
		return err
	}
	if settings == nil {
		return nil // 未保存过打印设置：默认全关
	}
	if purpose == model.PrinterPurposeKitchen && !settings.AutoPrintKitchen {
		return nil
	}
	if purpose == model.PrinterPurposeReceipt && !settings.AutoPrintReceipt {
		return nil
	}
	ticket, err := repo.LoadOrderTicket(ctx, tenantID, storeID, orderID)
	if err != nil {
		return err
	}
	if ticket == nil {
		return nil
	}
	if purpose == model.PrinterPurposeReceipt && ticket.PaidAmount < ticket.TotalAmount {
		return nil // 混合支付尚未结清：等结清的那一笔再打前台小票
	}
	printers, err := s.repository.ListPrinters(ctx, tenantID, storeID)
	if err != nil {
		return err
	}
	if purpose == model.PrinterPurposeKitchen && batchNo > 0 {
		batchItems := make([]orderTicketItem, 0, len(ticket.Items))
		for _, item := range ticket.Items {
			if item.BatchNo == batchNo {
				batchItems = append(batchItems, item)
			}
		}
		if len(batchItems) == 0 {
			return nil
		}
		ticket.Items = batchItems
	}
	content := formatReceiptTicket(ticket)
	if purpose == model.PrinterPurposeKitchen {
		content = formatKitchenTicket(ticket, batchNo)
	}
	for _, printer := range printers {
		if printer.Status != 1 || printer.Purpose != purpose {
			continue
		}
		copies := printer.Copies
		if copies < 1 {
			copies = 1
		}
		if err := s.gateway.PrintReceipt(printer.SN, content, copies); err != nil {
			g.Log().Warningf(ctx, "自动打印：打印机 %s(%s) 出单失败：%v", printer.Name, printer.SN, err)
		}
	}
	return nil
}

// formatKitchenTicket 生成后厨单内容（芯烨云标记格式）：桌台/单号/时间 + 菜品
// 数量与规格做法，不含价格。
func formatKitchenTicket(ticket *orderTicket, batchNo uint) string {
	var b strings.Builder
	if batchNo > 1 {
		fmt.Fprintf(&b, "<C><B>后厨单（加菜·第%d批）</B><BR></C>", batchNo)
	} else {
		b.WriteString("<C><B>后厨单</B><BR></C>")
	}
	b.WriteString("<L>单号：" + ticket.OrderNo + "<BR></L>")
	b.WriteString("<L>" + ticketPlaceLine(ticket) + "<BR></L>")
	b.WriteString("<L>时间：" + ticket.CreatedAt.Format("01-02 15:04") + "<BR></L>")
	b.WriteString("<L>--------------------------------<BR></L>")
	for _, item := range ticket.Items {
		fmt.Fprintf(&b, "<L><B>%s x%d</B><BR></L>", ticketItemName(item), item.Quantity)
		if item.SpecText != "" {
			b.WriteString("<L>  " + item.SpecText + "<BR></L>")
		}
		if item.Note != "" {
			b.WriteString("<L>  备注：" + item.Note + "<BR></L>")
		}
	}
	if ticket.Note != "" {
		b.WriteString("<L>--------------------------------<BR></L>")
		b.WriteString("<L>整单备注：" + ticket.Note + "<BR></L>")
	}
	return b.String()
}

// formatReceiptTicket 生成前台结账小票内容（芯烨云标记格式）：门店名 + 菜品
// 金额 + 应付/已付汇总。
func formatReceiptTicket(ticket *orderTicket) string {
	var b strings.Builder
	if ticket.StoreName != "" {
		b.WriteString("<C><B>" + ticket.StoreName + "</B><BR></C>")
	}
	b.WriteString("<C>结账小票<BR></C>")
	b.WriteString("<L>单号：" + ticket.OrderNo + "<BR></L>")
	b.WriteString("<L>" + ticketPlaceLine(ticket) + "<BR></L>")
	b.WriteString("<L>时间：" + ticket.CreatedAt.Format("2006-01-02 15:04") + "<BR></L>")
	b.WriteString("<L>--------------------------------<BR></L>")
	for _, item := range ticket.Items {
		fmt.Fprintf(&b, "<L>%s x%d %s<BR></L>", ticketItemName(item), item.Quantity, formatYuan(item.Total))
		if item.SpecText != "" {
			b.WriteString("<L>  " + item.SpecText + "<BR></L>")
		}
	}
	b.WriteString("<L>--------------------------------<BR></L>")
	if ticket.DiscountAmount != 0 {
		b.WriteString("<L>优惠：-" + formatYuan(ticket.DiscountAmount) + "<BR></L>")
	}
	if ticket.ServiceAmount != 0 {
		b.WriteString("<L>服务费：" + formatYuan(ticket.ServiceAmount) + "<BR></L>")
	}
	if ticket.PackagingAmount != 0 {
		b.WriteString("<L>打包费：" + formatYuan(ticket.PackagingAmount) + "<BR></L>")
	}
	if ticket.RoundingAmount != 0 {
		b.WriteString("<L>抹零：" + formatYuan(ticket.RoundingAmount) + "<BR></L>")
	}
	b.WriteString("<L><B>应付：" + formatYuan(ticket.TotalAmount) + "</B><BR></L>")
	b.WriteString("<L>已付：" + formatYuan(ticket.PaidAmount) + "<BR></L>")
	if ticket.Note != "" {
		b.WriteString("<L>备注：" + ticket.Note + "<BR></L>")
	}
	b.WriteString("<C>谢谢惠顾<BR></C>")
	return b.String()
}

// ticketPlaceLine 是小票的就餐位置行：堂食显示桌台与人数，其余显示订单类型。
func ticketPlaceLine(ticket *orderTicket) string {
	if ticket.TableName != "" {
		if ticket.GuestCount > 0 {
			return fmt.Sprintf("桌台：%s（%d人）", ticket.TableName, ticket.GuestCount)
		}
		return "桌台：" + ticket.TableName
	}
	return "类型：" + orderTypeLabel(ticket.OrderType)
}

// ticketItemName 拼菜品展示名：规格名非默认时以括号附在品名后。
func ticketItemName(item orderTicketItem) string {
	if item.SKUName != "" && item.SKUName != "默认规格" {
		return item.ProductName + "（" + item.SKUName + "）"
	}
	return item.ProductName
}

func orderTypeLabel(orderType string) string {
	switch orderType {
	case model.OrderTypeDineIn:
		return "堂食"
	case model.OrderTypeTakeaway:
		return "外带"
	case model.OrderTypeQuickSale:
		return "快速收银"
	default:
		return orderType
	}
}

// formatYuan 把分格式化为 ¥ 元字符串（支持负数，如抹零）。
func formatYuan(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%s¥%d.%02d", sign, cents/100, cents%100)
}

// ticketSpecText 把订单行的规格/加料/套餐快照拼成一行展示文本（如「大杯，加珍珠」），
// 与 order 服务的 orderItemSpecText 同口径，另附套餐组成品名。
func ticketSpecText(specSnapshot, modifierSnapshot, comboSnapshot string) string {
	parts := make([]string, 0, 4)
	if specSnapshot != "" {
		var specs []model.OrderItemSpec
		if json.Unmarshal([]byte(specSnapshot), &specs) == nil {
			for _, spec := range specs {
				if spec.ValueName != "" {
					parts = append(parts, spec.ValueName)
				}
			}
		}
	}
	if modifierSnapshot != "" {
		var groups []model.OrderItemModifierGroup
		if json.Unmarshal([]byte(modifierSnapshot), &groups) == nil {
			for _, group := range groups {
				for _, selection := range group.Selections {
					if selection.Name != "" {
						parts = append(parts, selection.Name)
					}
				}
			}
		}
	}
	if comboSnapshot != "" {
		var groups []model.OrderItemComboGroup
		if json.Unmarshal([]byte(comboSnapshot), &groups) == nil {
			for _, group := range groups {
				for _, selection := range group.Selections {
					if selection.ProductName != "" {
						parts = append(parts, selection.ProductName)
					}
				}
			}
		}
	}
	return strings.Join(parts, "，")
}
