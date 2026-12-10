package finance

// 现金收款服务：收款权限与金额校验后登记现金支付（自 finance.go 拆分）。

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/notify"

	"github.com/gogf/gf/v2/errors/gerror"
)

// CreateCashPayment 校验收款权限并校验金额后为订单登记现金支付。
func (s *Service) CreateCashPayment(ctx context.Context, actor Actor, storeID string, in CreateCashPaymentInput) (model.CashPaymentResult, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashPaymentCreate); err != nil {
		return model.CashPaymentResult{}, err
	}
	in.OrderID, in.ShiftID, in.RequestID = strings.TrimSpace(in.OrderID), strings.TrimSpace(in.ShiftID), strings.TrimSpace(in.RequestID)
	if in.OrderID == "" || utf8.RuneCountInString(in.OrderID) > 26 || in.ShiftID == "" || utf8.RuneCountInString(in.ShiftID) > 26 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 || in.Amount <= 0 || in.ReceivedAmount < in.Amount {
		return model.CashPaymentResult{}, fail(consts.CodeInvalidRequest, "orderId、shiftId、requestId 或现金金额无效")
	}
	canonical := struct {
		TenantID        string `json:"tenantId"`
		StoreID         string `json:"storeId"`
		OrderID         string `json:"orderId"`
		ShiftID         string `json:"shiftId"`
		Amount          int64  `json:"amount"`
		ReceivedAmount  int64  `json:"receivedAmount"`
		ActorID         string `json:"actorId,omitempty"`
		PlatformActorID string `json:"platformActorId,omitempty"`
	}{actor.TenantID, storeID, in.OrderID, in.ShiftID, in.Amount, in.ReceivedAmount, actor.UserID, actor.PlatformAdminID}
	encoded, err := json.Marshal(canonical)
	if err != nil {
		return model.CashPaymentResult{}, gerror.WrapCode(consts.CodeInternal, err, "计算哈希规范化现金支付请求")
	}
	digest := sha256.Sum256(encoded)
	command := model.CashPaymentCommand{
		TenantID: actor.TenantID, StoreID: storeID, OrderID: in.OrderID, ShiftID: in.ShiftID,
		IntentID: s.newID(), AttemptID: s.newID(), TransactionID: s.newID(), MovementID: s.newID(),
		ActorID: actor.UserID, PlatformActorID: actor.PlatformAdminID, RequestID: in.RequestID, RequestSHA256: hex.EncodeToString(digest[:]),
		Amount: in.Amount, ReceivedAmount: in.ReceivedAmount, PaidAt: s.now().UTC(),
	}
	result, err := s.repository.CreateCashPayment(ctx, command)
	if err != nil {
		return model.CashPaymentResult{}, preserveCode(err, "创建现金支付")
	}
	if !result.Idempotent && s.printNotifier != nil {
		s.printNotifier.NotifyOrderPaid(ctx, actor.TenantID, storeID, in.OrderID)
	}
	if !result.Idempotent {
		s.publishEvent(notify.EventFloorChanged, actor.TenantID, storeID, in.OrderID)
	}
	return result, nil
}
