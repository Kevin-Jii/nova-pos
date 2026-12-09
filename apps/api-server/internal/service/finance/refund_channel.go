package finance

import (
	"context"

	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

// 本文件是 finance 域的退款渠道注册表：渠道判定与按渠道完成退款的分发只在这里维护，
// 业务代码查表分发，不再按渠道写 if/switch。新增退款渠道（如支付宝）时，
// 在此新增一个完成函数并登记进 autoRefundFinishers，同时把渠道加入 refundableChannels。

// refundableChannels 是可发起退款的支付渠道集合（退款申请入口的渠道门）。
var refundableChannels = map[string]bool{
	model.PayChannelCash:           true,
	model.PayChannelWechatJSAPI:    true,
	model.PayChannelWechatMicropay: true,
}

// isWechatPayChannel 判断支付是否走微信渠道（微信退款完成入口的渠道门）。
func isWechatPayChannel(channel string) bool {
	return channel == model.PayChannelWechatJSAPI || channel == model.PayChannelWechatMicropay
}

// autoRefundFinisher 按渠道完成一笔已批准退款，返回自动退款的聚合状态
// （completed/processing/approved/failed，与 model.AutoRefundResult 的状态口径一致）。
type autoRefundFinisher func(ctx context.Context, s *Service, actor Actor, storeID, orderID, refundID, requestID string) string

// autoRefundFinishers 是退菜联动自动退款的渠道完成注册表，键为支付渠道（model.PayChannel*）。
var autoRefundFinishers = map[string]autoRefundFinisher{
	model.PayChannelWechatJSAPI:    finishAutoRefundWechat,
	model.PayChannelWechatMicropay: finishAutoRefundWechat,
	model.PayChannelCash:           finishAutoRefundCash,
}

// finishAutoRefundWechat 微信渠道完成：原路提交退款，按渠道状态折算聚合状态。
func finishAutoRefundWechat(ctx context.Context, s *Service, actor Actor, storeID, orderID, refundID, requestID string) string {
	wxResult, err := s.completeWechatRefund(ctx, actor, storeID, refundID, requestID)
	if err != nil {
		g.Log().Warningf(ctx, "退菜自动退款微信提交失败 refund=%s err=%v", refundID, err)
		return "failed"
	}
	if wxResult.ChannelStatus == model.RefundChannelStatusSuccess {
		return "completed"
	}
	return "processing"
}

// finishAutoRefundCash 现金渠道完成：定位操作人当班班次记钱箱完成；无开启班次时留待人工完成。
func finishAutoRefundCash(ctx context.Context, s *Service, actor Actor, storeID, orderID, refundID, requestID string) string {
	finder, ok := s.repository.(openShiftFinder)
	if !ok {
		return "approved"
	}
	shiftID, err := finder.FindOpenShiftID(ctx, actor.TenantID, storeID, actor.UserID)
	if err != nil {
		g.Log().Warningf(ctx, "退菜自动退款查询班次失败 order=%s err=%v", orderID, err)
		return "approved"
	}
	if shiftID == "" {
		return "approved"
	}
	if _, err := s.completeCashRefund(ctx, actor, storeID, refundID, CompleteCashRefundInput{ShiftID: shiftID, RequestID: requestID}); err != nil {
		g.Log().Warningf(ctx, "退菜自动退款现金完成失败 refund=%s err=%v", orderID, err)
		return "failed"
	}
	return "completed"
}
