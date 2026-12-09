package order

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

const (
	defaultStoreTimezone = "Asia/Shanghai"
	defaultCutoff        = "04:00:00"
	defaultOrderPageSize = 20
	maxOrderPageSize     = 100
)

// StoreCalendar 是计算营业日所需的门店时区和切换时间。
type StoreCalendar struct {
	Timezone string
	Cutoff   string
}

// ListOrdersInput 是历史订单列表的筛选条件。时间使用 RFC3339，营业日使用 YYYY-MM-DD。
type ListOrdersInput struct {
	OrderNo     string
	CreatedFrom string
	CreatedTo   string
	BusinessDay string
	Status      string
	Payment     string
	CashierID   string
	TableID     string
	SessionID   string
	Source      string
	Acceptance  string
	Incomplete  bool
	Held        *bool
	Page        int
	PageSize    int
}

// ListOrdersQuery 是已经校验并换成绝对时间后的仓储查询。CreatedTo 为开区间。
type ListOrdersQuery struct {
	OrderNoPrefix      string
	CreatedFrom        *time.Time
	CreatedToExclusive *time.Time
	Status             string
	PaymentStatus      string
	CashierID          string
	TableID            string
	SessionID          string
	Source             string
	Acceptance         string
	Incomplete         bool
	Held               *bool
	Page               int
	PageSize           int
}

// ListOrders 按已认证租户和当前门店分页查询历史订单。
func (s *Service) ListOrders(ctx context.Context, actor Actor, storeID string, in ListOrdersInput) (model.OrderPage, error) {
	if err := s.authorizePermission(ctx, actor, storeID, PermissionRead); err != nil {
		return model.OrderPage{}, err
	}
	query, calendar, empty, err := s.normalizeOrderList(ctx, actor.TenantID, storeID, in)
	if err != nil {
		return model.OrderPage{}, err
	}
	if empty {
		return model.OrderPage{Items: []model.OrderSummary{}, Page: query.Page, PageSize: query.PageSize}, nil
	}
	page, err := s.repository.ListOrders(ctx, actor.TenantID, storeID, query)
	if err != nil {
		return model.OrderPage{}, preserveCode(err, "查询历史订单")
	}
	if err = decorateOrderPage(&page, calendar); err != nil {
		return model.OrderPage{}, err
	}
	page.Page, page.PageSize = query.Page, query.PageSize
	return page, nil
}

func (s *Service) normalizeOrderList(ctx context.Context, tenantID, storeID string, in ListOrdersInput) (ListOrdersQuery, StoreCalendar, bool, error) {
	in.OrderNo = strings.TrimSpace(in.OrderNo)
	in.CreatedFrom = strings.TrimSpace(in.CreatedFrom)
	in.CreatedTo = strings.TrimSpace(in.CreatedTo)
	in.BusinessDay = strings.TrimSpace(in.BusinessDay)
	in.Status = strings.TrimSpace(in.Status)
	in.Payment = strings.TrimSpace(in.Payment)
	in.CashierID = strings.TrimSpace(in.CashierID)
	in.TableID = strings.TrimSpace(in.TableID)
	in.SessionID = strings.TrimSpace(in.SessionID)
	in.Source = strings.TrimSpace(in.Source)
	in.Acceptance = strings.TrimSpace(in.Acceptance)
	if in.Page == 0 {
		in.Page = 1
	}
	if in.PageSize == 0 {
		in.PageSize = defaultOrderPageSize
	}
	if utf8.RuneCountInString(in.OrderNo) > 64 || utf8.RuneCountInString(in.CashierID) > 26 || utf8.RuneCountInString(in.TableID) > 26 || utf8.RuneCountInString(in.SessionID) > 26 || in.Page < 1 || in.PageSize < 1 || in.PageSize > maxOrderPageSize {
		return ListOrdersQuery{}, StoreCalendar{}, false, fail(consts.CodeInvalidRequest, "订单号、收银员、桌台或分页参数无效")
	}
	if in.Status != "" && !knownOrderStatus(in.Status) {
		return ListOrdersQuery{}, StoreCalendar{}, false, fail(consts.CodeInvalidRequest, "订单状态无效")
	}
	if in.Payment != "" && !knownPaymentStatus(in.Payment) {
		return ListOrdersQuery{}, StoreCalendar{}, false, fail(consts.CodeInvalidRequest, "支付状态无效")
	}
	if in.Source != "" && !knownOrderSource(in.Source) {
		return ListOrdersQuery{}, StoreCalendar{}, false, fail(consts.CodeInvalidRequest, "订单来源无效")
	}
	if in.Acceptance != "" && !knownAcceptanceStatus(in.Acceptance) {
		return ListOrdersQuery{}, StoreCalendar{}, false, fail(consts.CodeInvalidRequest, "接单状态无效")
	}
	if in.Incomplete && (in.Status == model.OrderStatusCompleted || in.Status == model.OrderStatusCanceled) {
		return ListOrdersQuery{}, StoreCalendar{}, false, fail(consts.CodeInvalidRequest, "未完成订单不能同时按已完成或已取消筛选")
	}
	calendar, err := s.loadCalendar(ctx, tenantID, storeID)
	if err != nil {
		return ListOrdersQuery{}, StoreCalendar{}, false, err
	}
	var from, to *time.Time
	if in.BusinessDay != "" {
		start, end, rangeErr := BusinessDayRange(in.BusinessDay, calendar.Timezone, calendar.Cutoff)
		if rangeErr != nil {
			return ListOrdersQuery{}, StoreCalendar{}, false, fail(consts.CodeInvalidRequest, "营业日无效")
		}
		from, to = &start, &end
	}
	if in.CreatedFrom != "" {
		parsed, parseErr := time.Parse(time.RFC3339Nano, in.CreatedFrom)
		if parseErr != nil {
			return ListOrdersQuery{}, StoreCalendar{}, false, fail(consts.CodeInvalidRequest, "开始时间无效")
		}
		if from == nil || parsed.After(*from) {
			from = &parsed
		}
	}
	if in.CreatedTo != "" {
		parsed, parseErr := time.Parse(time.RFC3339Nano, in.CreatedTo)
		if parseErr != nil {
			return ListOrdersQuery{}, StoreCalendar{}, false, fail(consts.CodeInvalidRequest, "结束时间无效")
		}
		exclusive := parsed.Truncate(time.Millisecond).Add(time.Millisecond)
		if to == nil || exclusive.Before(*to) {
			to = &exclusive
		}
	}
	query := ListOrdersQuery{
		OrderNoPrefix: in.OrderNo, CreatedFrom: from, CreatedToExclusive: to,
		Status: in.Status, PaymentStatus: in.Payment, CashierID: in.CashierID, TableID: in.TableID, SessionID: in.SessionID, Source: in.Source, Acceptance: in.Acceptance,
		Incomplete: in.Incomplete, Held: in.Held, Page: in.Page, PageSize: in.PageSize,
	}
	if from != nil && to != nil && !from.Before(*to) {
		return query, calendar, true, nil
	}
	return query, calendar, false, nil
}

func (s *Service) loadCalendar(ctx context.Context, tenantID, storeID string) (StoreCalendar, error) {
	calendar, err := s.repository.LoadStoreCalendar(ctx, tenantID, storeID)
	if err != nil {
		return StoreCalendar{}, preserveCode(err, "查询门店营业日")
	}
	if calendar == nil {
		return StoreCalendar{}, fail(consts.CodeNotFound, "未找到门店")
	}
	return *calendar, nil
}

func (s *Service) decorateOrderDetail(ctx context.Context, tenantID, storeID string, detail *model.OrderDetail) error {
	normalizeOrderDetail(detail)
	detail.Payment.Status = ClassifyPaymentStatus(detail.TotalAmount, detail.Payment.PaidAmount, detail.Payment.RefundedAmount)
	if detail.Source == "" {
		detail.Source = model.OrderSourcePOS
	}
	if detail.CreatedAt.IsZero() {
		return nil
	}
	calendar, err := s.loadCalendar(ctx, tenantID, storeID)
	if err != nil {
		return err
	}
	day, err := BusinessDay(detail.CreatedAt, calendar.Timezone, calendar.Cutoff)
	if err != nil {
		return gerror.WrapCode(consts.CodeInternal, err, "计算订单营业日")
	}
	detail.BusinessDay = day
	return nil
}

func decorateOrderPage(page *model.OrderPage, calendar StoreCalendar) error {
	if page.Items == nil {
		page.Items = []model.OrderSummary{}
	}
	for i := range page.Items {
		item := &page.Items[i]
		item.PaymentStatus = ClassifyPaymentStatus(item.TotalAmount, item.PaidAmount, item.RefundedAmount)
		if item.Source == "" {
			item.Source = model.OrderSourcePOS
		}
		if item.CreatedAt.IsZero() {
			continue
		}
		day, err := BusinessDay(item.CreatedAt, calendar.Timezone, calendar.Cutoff)
		if err != nil {
			return gerror.WrapCode(consts.CodeInternal, err, "计算订单营业日")
		}
		item.BusinessDay = day
	}
	return nil
}

func normalizeOrderDetail(detail *model.OrderDetail) {
	if detail.Items == nil {
		detail.Items = []model.OrderLine{}
	}
	if detail.Payment.Payments == nil {
		detail.Payment.Payments = []model.CashPaymentTransaction{}
	}
	if detail.Refund.Refunds == nil {
		detail.Refund.Refunds = []model.CashRefund{}
	}
	if detail.Events == nil {
		detail.Events = []model.OrderTimelineEvent{}
	}
	if detail.Returns == nil {
		detail.Returns = []model.OrderItemReturnView{}
	}
}

// ClassifyPaymentStatus 根据订单应付、已成功收款和已完成退款给出支付状态。
// 只要存在已完成退款就记为已退款；否则按未支付、部分支付和已付清区分。
func ClassifyPaymentStatus(total, paid, refunded int64) string {
	if refunded > 0 {
		return model.OrderPaymentRefunded
	}
	if paid <= 0 {
		return model.OrderPaymentUnpaid
	}
	if paid < total {
		return model.OrderPaymentPartial
	}
	return model.OrderPaymentPaid
}

// BusinessDay 按门店时区和营业日切换时间，把下单时刻归到营业日。切换点本身属于新的一天。
func BusinessDay(created time.Time, timezone, cutoff string) (string, error) {
	loc, shift, err := storeDayRules(timezone, cutoff)
	if err != nil {
		return "", err
	}
	return created.In(loc).Add(-shift).Format("2006-01-02"), nil
}

// BusinessDayRange 返回某个营业日对应的下单时刻区间，左闭右开。
func BusinessDayRange(day, timezone, cutoff string) (time.Time, time.Time, error) {
	loc, shift, err := storeDayRules(timezone, cutoff)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	parsed, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(day), loc)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	start := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, loc).Add(shift)
	next := parsed.AddDate(0, 0, 1)
	end := time.Date(next.Year(), next.Month(), next.Day(), 0, 0, 0, 0, loc).Add(shift)
	return start, end, nil
}

func storeDayRules(timezone, cutoff string) (*time.Location, time.Duration, error) {
	timezone = strings.TrimSpace(timezone)
	if timezone == "" {
		timezone = defaultStoreTimezone
	}
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return nil, 0, err
	}
	shift, err := parseCutoff(cutoff)
	if err != nil {
		return nil, 0, err
	}
	return loc, shift, nil
}

func parseCutoff(value string) (time.Duration, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		value = defaultCutoff
	}
	parsed, err := time.Parse("15:04:05", value)
	if err != nil {
		return 0, err
	}
	return time.Duration(parsed.Hour())*time.Hour + time.Duration(parsed.Minute())*time.Minute + time.Duration(parsed.Second())*time.Second, nil
}

func knownOrderStatus(status string) bool {
	switch status {
	case model.OrderStatusDraft, model.OrderStatusConfirmed, model.OrderStatusPreparing, model.OrderStatusReady, model.OrderStatusCompleted, model.OrderStatusCanceled:
		return true
	default:
		return false
	}
}

func knownPaymentStatus(status string) bool {
	switch status {
	case model.OrderPaymentUnpaid, model.OrderPaymentPartial, model.OrderPaymentPaid, model.OrderPaymentRefunded:
		return true
	default:
		return false
	}
}

func knownAcceptanceStatus(status string) bool {
	switch status {
	case model.OrderAcceptanceNone, model.OrderAcceptancePending, model.OrderAcceptanceAccepted, model.OrderAcceptanceRejected:
		return true
	default:
		return false
	}
}

func knownOrderSource(source string) bool {
	switch source {
	case model.OrderSourcePOS, model.OrderSourceWaiter, model.OrderSourceQROrder, model.OrderSourceDelivery, model.OrderSourceOpenAPI:
		return true
	default:
		return false
	}
}
