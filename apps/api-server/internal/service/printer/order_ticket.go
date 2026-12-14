package printer

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

// 自动打印触发（下单即出前台上菜单+后厨单，均不显示金额；结账小票按需打印）。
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

// dishPrintClaimer 是菜品单打印标记的可选仓储能力。
type dishPrintClaimer interface {
	ClaimDishTicketPrint(ctx context.Context, tenantID, storeID, orderID string, batchNo uint) (bool, error)
}

// claimDishPrint 占用打印标记；仓储未实现或标记失败时放行打印（宁可重复不可漏打后厨单）。
func (s *Service) claimDishPrint(ctx context.Context, tenantID, storeID, orderID string, batchNo uint) bool {
	repo, ok := s.repository.(dishPrintClaimer)
	if !ok || repo == nil {
		return true
	}
	claimed, err := repo.ClaimDishTicketPrint(ctx, tenantID, storeID, orderID, batchNo)
	if err != nil {
		g.Log().Warningf(ctx, "菜品单打印标记失败 tenant=%s store=%s order=%s：%v", tenantID, storeID, orderID, err)
		return true
	}
	return claimed
}

// NotifyOrderConfirmed 下单确认后前台与后厨各打一份菜品单（均不显示金额）：
// 前台上菜单供服务员核对上菜，后厨单供厨房制作。
func (s *Service) NotifyOrderConfirmed(ctx context.Context, tenantID, storeID, orderID string) {
	// 首批标记用批次 1，与加菜批次同一套标记，结算补打才能逐批判重。
	if !s.claimDishPrint(ctx, tenantID, storeID, orderID, 1) {
		return
	}
	s.dispatchTicket(ctx, tenantID, storeID, orderID, model.PrinterPurposeKitchen, 0)
	s.dispatchTicket(ctx, tenantID, storeID, orderID, model.PrinterPurposeReceipt, 0)
}

// printUnprintedBatches 支付成功后逐批补打未打过的菜品单：提交并支付的首单与
// 加菜批次下单时延迟打印，在此按批次占用标记后各打一份，已打批次跳过不重复。
func (s *Service) printUnprintedBatches(ctx context.Context, tenantID, storeID, orderID string) {
	repo, ok := s.repository.(TicketRepository)
	if !ok || repo == nil || s.gateway == nil {
		return
	}
	ticket, err := repo.LoadOrderTicket(ctx, tenantID, storeID, orderID)
	if err != nil || ticket == nil {
		return
	}
	seen := map[uint]bool{}
	batches := make([]uint, 0, 4)
	for _, item := range ticket.Items {
		if item.BatchNo >= 1 && !seen[item.BatchNo] {
			seen[item.BatchNo] = true
			batches = append(batches, item.BatchNo)
		}
	}
	sort.Slice(batches, func(i, j int) bool { return batches[i] < batches[j] })
	for _, batchNo := range batches {
		if !s.claimDishPrint(ctx, tenantID, storeID, orderID, batchNo) {
			continue
		}
		s.dispatchTicket(ctx, tenantID, storeID, orderID, model.PrinterPurposeKitchen, batchNo)
		s.dispatchTicket(ctx, tenantID, storeID, orderID, model.PrinterPurposeReceipt, batchNo)
	}
}

// NotifyOrderItemsAdded 加菜批次落单后前台与后厨各打该批次菜品单，只含新批次菜品。
func (s *Service) NotifyOrderItemsAdded(ctx context.Context, tenantID, storeID, orderID string, batchNo uint) {
	if !s.claimDishPrint(ctx, tenantID, storeID, orderID, batchNo) {
		return
	}
	s.dispatchTicket(ctx, tenantID, storeID, orderID, model.PrinterPurposeKitchen, batchNo)
	s.dispatchTicket(ctx, tenantID, storeID, orderID, model.PrinterPurposeReceipt, batchNo)
}

// NotifyOrderPaid 结账后不自动打结账小票（弹窗询问按需打印）；但提交并支付
// 后取消、改到收银台现金结账的订单下单时未打菜品单，收款成功在此补打
// （标记防重复，已打过的自动跳过）。
func (s *Service) NotifyOrderPaid(ctx context.Context, tenantID, storeID, orderID string) {
	s.printUnprintedBatches(ctx, tenantID, storeID, orderID)
}

// NotifyWechatOrderPaid 微信结算后不自动打结账小票（按需打印）；但提交并支付
// 的订单下单时未打菜品单，结算成功在此补打前台上菜单+后厨单（标记防重复，
// 只提交稍后付的订单下单已打、此处占用失败自动跳过）。
func (s *Service) NotifyWechatOrderPaid(ctx context.Context, tenantID, outTradeNo string) {
	repo, ok := s.repository.(TicketRepository)
	if !ok || repo == nil || s.gateway == nil {
		return
	}
	storeID, orderID, err := repo.FindOrderByOutTradeNo(ctx, tenantID, outTradeNo)
	if err != nil || orderID == "" {
		return
	}
	s.printUnprintedBatches(ctx, tenantID, storeID, orderID)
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
	printers, err := s.repository.ListPrinters(ctx, tenantID, storeID)
	if err != nil {
		return err
	}
	if batchNo > 0 {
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
	content := formatFrontTicket(ticket, batchNo)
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
		fmt.Fprintf(&b, "<CB>后厨单（加菜·第%d批）</CB><BR>", batchNo)
	} else {
		b.WriteString("<CB>后厨单</CB><BR>")
	}
	b.WriteString("<L>单号：" + ticket.OrderNo + "<BR></L>")
	b.WriteString("<L>" + ticketPlaceLine(ticket) + "<BR></L>")
	b.WriteString("<L>时间：" + ticket.CreatedAt.Format("01-02 15:04") + "<BR></L>")
	b.WriteString("<L>--------------------------------<BR></L>")
	for _, item := range ticket.Items {
		// 后厨单菜品加粗放大行距，方便厨房远看；不显示金额。
		fmt.Fprintf(&b, "<L><HB><BOLD>%s x%d</BOLD></HB><BR><BR></L>", ticketItemName(item), item.Quantity)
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

// formatFrontTicket 生成前台上菜单内容：桌台/单号/时间 + 菜品数量与规格，
// 不显示金额，供前台人员核对哪些菜已上、哪些未上。
func formatFrontTicket(ticket *orderTicket, batchNo uint) string {
	var b strings.Builder
	if batchNo > 1 {
		fmt.Fprintf(&b, "<C><BOLD>上菜单（加菜·第%d批）</BOLD><BR></C>", batchNo)
	} else {
		b.WriteString("<C><BOLD>上菜单</BOLD><BR></C>")
	}
	b.WriteString("<L>单号：" + ticket.OrderNo + "<BR></L>")
	b.WriteString("<L>" + ticketPlaceLine(ticket) + "<BR></L>")
	b.WriteString("<L>时间：" + ticket.CreatedAt.Format("01-02 15:04") + "<BR></L>")
	b.WriteString("<L>--------------------------------<BR></L>")
	for _, item := range ticket.Items {
		fmt.Fprintf(&b, "<L>□ %s x%d<BR></L>", ticketItemName(item), item.Quantity)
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

// PrintReceiptPublic 顾客小程序按需打印结账小票：调用方已校验桌码与订单归属，
// 这里只校验订单已结清，未结清不打结账小票。
func (s *Service) PrintReceiptPublic(ctx context.Context, tenantID, storeID, orderID string) error {
	if s.gateway == nil {
		return nil
	}
	repo, ok := s.repository.(TicketRepository)
	if !ok || repo == nil {
		return nil
	}
	ticket, err := repo.LoadOrderTicket(ctx, tenantID, storeID, orderID)
	if err != nil {
		return err
	}
	if ticket == nil || ticket.PaidAmount < ticket.TotalAmount {
		return nil
	}
	printers, err := s.repository.ListPrinters(ctx, tenantID, storeID)
	if err != nil {
		return err
	}
	for _, printer := range printers {
		if printer.Status != 1 || printer.Purpose != model.PrinterPurposeReceipt {
			continue
		}
		copies := printer.Copies
		if copies < 1 {
			copies = 1
		}
		content := s.receiptContent(ctx, tenantID, storeID, printer.ID, ticket)
		if err := s.gateway.PrintReceipt(printer.SN, content, copies); err != nil {
			g.Log().Warningf(ctx, "小程序按需打印结账小票：打印机 %s(%s) 出单失败：%v", printer.Name, printer.SN, err)
		}
	}
	return nil
}

// PrintReceiptOnDemand 按需打印结账小票（带金额）：结账后收银台/小程序弹窗
// 询问顾客，需要时调用；打到前台类型打印机，不受自动打印开关限制。
func (s *Service) PrintReceiptOnDemand(ctx context.Context, actor Actor, storeID, orderID string) error {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return err
	}
	if s.gateway == nil {
		return nil
	}
	repo, ok := s.repository.(TicketRepository)
	if !ok || repo == nil {
		return nil
	}
	ticket, err := repo.LoadOrderTicket(ctx, actor.TenantID, storeID, orderID)
	if err != nil {
		return err
	}
	if ticket == nil {
		return nil
	}
	printers, err := s.repository.ListPrinters(ctx, actor.TenantID, storeID)
	if err != nil {
		return err
	}
	for _, printer := range printers {
		if printer.Status != 1 || printer.Purpose != model.PrinterPurposeReceipt {
			continue
		}
		copies := printer.Copies
		if copies < 1 {
			copies = 1
		}
		content := s.receiptContent(ctx, actor.TenantID, storeID, printer.ID, ticket)
		if err := s.gateway.PrintReceipt(printer.SN, content, copies); err != nil {
			g.Log().Warningf(ctx, "按需打印结账小票：打印机 %s(%s) 出单失败：%v", printer.Name, printer.SN, err)
		}
	}
	return nil
}

// formatReceiptTicket 生成前台结账小票内容（芯烨云标记格式）：门店名 + 菜品
// 金额 + 应付/已付汇总。
func formatReceiptTicket(ticket *orderTicket) string {
	var b strings.Builder
	if ticket.StoreName != "" {
		b.WriteString("<CB>" + ticket.StoreName + "</CB><BR>")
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
	b.WriteString("<L><BOLD>应付：" + formatYuan(ticket.TotalAmount) + "</BOLD><BR></L>")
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

// receiptTemplateElement 是小票模板编辑器的一个元素（与前端 JSON 契约一致）。
type receiptTemplateElement struct {
	Kind  string  `json:"kind"`
	Text  string  `json:"text"`
	Field string  `json:"field"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Size  float64 `json:"size"`
	Bold  bool    `json:"bold"`
	Align string  `json:"align"`
}

// receiptContent 按门店模板渲染结账小票；未配置或模板无效时回退默认版式。
func (s *Service) receiptContent(ctx context.Context, tenantID, storeID, printerID string, ticket *orderTicket) string {
	// 优先该打印机的默认模板，其次门店模板，最后默认版式。
	templateJSON := ""
	if repo, ok := s.templates(); ok && printerID != "" {
		if content, err := repo.DefaultPrinterTemplate(ctx, tenantID, storeID, printerID); err == nil {
			templateJSON = content
		}
	}
	if strings.TrimSpace(templateJSON) == "" {
		if settings, err := s.repository.GetPrintSettings(ctx, tenantID, storeID); err == nil && settings != nil {
			templateJSON = settings.ReceiptTemplate
		}
	}
	if strings.TrimSpace(templateJSON) == "" {
		return formatReceiptTicket(ticket)
	}
	var elements []receiptTemplateElement
	if err := json.Unmarshal([]byte(templateJSON), &elements); err != nil || len(elements) == 0 {
		return formatReceiptTicket(ticket)
	}
	sort.SliceStable(elements, func(i, j int) bool {
		if elements[i].Y != elements[j].Y {
			return elements[i].Y < elements[j].Y
		}
		return elements[i].X < elements[j].X
	})
	var b strings.Builder
	for _, el := range elements {
		lines := receiptTemplateLines(ticket, el)
		for _, line := range lines {
			if line == "" {
				continue
			}
			tag := "L"
			if el.Align == "center" {
				tag = "C"
			} else if el.Align == "right" {
				tag = "R"
			}
			// 芯烨云标签：<B> 是放大一倍、加粗是 <BOLD>；字号滑杆按档映射
			// （≤14 正常、15-17 <HB> 变高、≥18 <B> 放大，居中用 <CB>）。
			content := line
			if el.Bold {
				content = "<BOLD>" + content + "</BOLD>"
			}
			switch {
			case el.Size >= 18 && el.Align == "center":
				fmt.Fprintf(&b, "<CB>%s</CB><BR>", content)
			case el.Size >= 18:
				fmt.Fprintf(&b, "<%s><B>%s</B><BR></%s>", tag, content, tag)
			case el.Size >= 15:
				fmt.Fprintf(&b, "<%s><HB>%s</HB><BR></%s>", tag, content, tag)
			default:
				fmt.Fprintf(&b, "<%s>%s<BR></%s>", tag, content, tag)
			}
		}
	}
	if b.Len() == 0 {
		return formatReceiptTicket(ticket)
	}
	return b.String()
}

// receiptTemplateLines 把一个模板元素展开为打印行（菜品明细整块逐行展开，
// 金额为零的优惠/备注等字段自动省略）。
func receiptTemplateLines(ticket *orderTicket, el receiptTemplateElement) []string {
	switch el.Kind {
	case "text":
		return []string{el.Text}
	case "divider":
		return []string{"--------------------------------"}
	case "items":
		lines := make([]string, 0, len(ticket.Items))
		for _, item := range ticket.Items {
			lines = append(lines, fmt.Sprintf("%s x%d %s", ticketItemName(item), item.Quantity, formatYuan(item.Total)))
			if item.SpecText != "" {
				lines = append(lines, "  "+item.SpecText)
			}
		}
		return lines
	}
	switch el.Field {
	case "storeName":
		return []string{ticket.StoreName}
	case "orderNo":
		return []string{"单号：" + ticket.OrderNo}
	case "table":
		return []string{ticketPlaceLine(ticket)}
	case "time":
		return []string{"时间：" + ticket.CreatedAt.Format("2006-01-02 15:04")}
	case "total":
		return []string{"应付：" + formatYuan(ticket.TotalAmount)}
	case "paid":
		return []string{"已付：" + formatYuan(ticket.PaidAmount)}
	case "change":
		change := ticket.PaidAmount - ticket.TotalAmount
		if change < 0 {
			change = 0
		}
		return []string{"找零：" + formatYuan(change)}
	case "discount":
		if ticket.DiscountAmount == 0 {
			return nil
		}
		return []string{"优惠：-" + formatYuan(ticket.DiscountAmount)}
	case "note":
		if ticket.Note == "" {
			return nil
		}
		return []string{"备注：" + ticket.Note}
	case "guestCount":
		if ticket.GuestCount == 0 {
			return nil
		}
		return []string{fmt.Sprintf("%d人用餐", ticket.GuestCount)}
	}
	return nil
}
