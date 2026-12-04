package order

import (
	"api-server/internal/consts"
	"api-server/internal/model"
)

// orderCharges 是按门店规则重算后的订单头金额。金额单位为分。
type orderCharges struct {
	SubtotalAmount      int64
	DiscountAmount      int64
	ServiceChargeAmount int64
	PackagingFeeAmount  int64
	TaxAmount           int64
	RoundingAmount      int64
	TotalAmount         int64
}

// applyStoreCharges 用同一公式计算服务费、打包费和抹零。
// 应付 = 小计 - 优惠 + 服务费 + 打包费 + 税额 + 抹零。
// 堂食按小计扣除优惠后的金额计服务费，外带和快餐计固定打包费。税额沿用已写入的值，本项不新增税规则。
// 抹零只改变抹零额和应付，不回写已完成订单。
func applyStoreCharges(subtotal, discount, tax int64, fulfillment string, rules model.StorePricingRules) (orderCharges, error) {
	if subtotal < 0 || discount < 0 || tax < 0 || discount > subtotal {
		return orderCharges{}, fail(consts.CodeConflict, "订单金额无法按门店规则重算")
	}
	if rules.ServiceChargeRateBasisPoints < 0 || rules.ServiceChargeRateBasisPoints > 10000 || rules.PackagingFeeAmount < 0 {
		return orderCharges{}, fail(consts.CodeConflict, "门店计价规则无效")
	}
	mode := rules.RoundingMode
	if mode == "" {
		mode = model.StoreRoundingModeNone
	}
	if mode != model.StoreRoundingModeNone && mode != model.StoreRoundingModeRoundDownToYuan {
		return orderCharges{}, fail(consts.CodeConflict, "门店抹零规则无效")
	}
	net := subtotal - discount
	var service int64
	if fulfillment == model.OrderTypeDineIn && rules.ServiceChargeRateBasisPoints > 0 {
		product, ok := safeMul(net, int64(rules.ServiceChargeRateBasisPoints))
		if !ok {
			return orderCharges{}, amountOverflow()
		}
		service = product / 10000
	}
	var packaging int64
	if fulfillment == model.OrderTypeTakeaway {
		packaging = rules.PackagingFeeAmount
	}
	before, ok := safeAdd(net, service)
	if !ok {
		return orderCharges{}, amountOverflow()
	}
	before, ok = safeAdd(before, packaging)
	if !ok {
		return orderCharges{}, amountOverflow()
	}
	before, ok = safeAdd(before, tax)
	if !ok {
		return orderCharges{}, amountOverflow()
	}
	rounding := int64(0)
	if mode == model.StoreRoundingModeRoundDownToYuan {
		remainder := before % 100
		if remainder < 0 {
			remainder += 100
		}
		rounding = -remainder
	}
	total, ok := safeAdd(before, rounding)
	if !ok || total < 0 {
		return orderCharges{}, fail(consts.CodeConflict, "订单应付金额无效")
	}
	return orderCharges{
		SubtotalAmount: subtotal, DiscountAmount: discount,
		ServiceChargeAmount: service, PackagingFeeAmount: packaging,
		TaxAmount: tax, RoundingAmount: rounding, TotalAmount: total,
	}, nil
}

// chargesAfterItemReturn 按原明细成交价扣减退菜金额后，用与加菜相同的门店公式重算订单头。
// 退菜金额来自下单时的成交价，不是新的菜单价，也不是现金退款。
func chargesAfterItemReturn(subtotal, discount, tax, returnAmount int64, fulfillment string, rules model.StorePricingRules) (orderCharges, error) {
	if returnAmount < 0 || subtotal < returnAmount {
		return orderCharges{}, fail(consts.CodeConflict, "退菜金额超过订单剩余金额")
	}
	return applyStoreCharges(subtotal-returnAmount, discount, tax, fulfillment, rules)
}

// assignCharges 把公式结果写到订单头，不改明细。
func assignCharges(order *model.Order, charges orderCharges) {
	order.SubtotalAmount = charges.SubtotalAmount
	order.DiscountAmount = charges.DiscountAmount
	order.ServiceChargeAmount = charges.ServiceChargeAmount
	order.PackagingFeeAmount = charges.PackagingFeeAmount
	order.TaxAmount = charges.TaxAmount
	order.RoundingAmount = charges.RoundingAmount
	order.TotalAmount = charges.TotalAmount
}
