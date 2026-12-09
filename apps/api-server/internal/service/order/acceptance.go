package order

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

// DecideOrderAcceptance 收银员接单或拒单。接单不改变 confirmed，支付仍可继续。
// 拒单必须填写原因；订单已有成功收款时拒绝拒单，避免打断已入账的支付。
func (s *Service) DecideOrderAcceptance(ctx context.Context, actor Actor, storeID, orderID, decision, reason, requestID string) (model.OrderAcceptanceResult, error) {
	storeID = strings.TrimSpace(storeID)
	orderID = strings.TrimSpace(orderID)
	decision = strings.TrimSpace(decision)
	reason = strings.TrimSpace(reason)
	requestID = strings.TrimSpace(requestID)
	if orderID == "" || utf8.RuneCountInString(orderID) > 26 || requestID == "" || utf8.RuneCountInString(requestID) > 128 {
		return model.OrderAcceptanceResult{}, fail(consts.CodeInvalidRequest, "订单或幂等键无效")
	}
	switch decision {
	case "accept":
		if err := s.authorizePermission(ctx, actor, storeID, PermissionConfirm); err != nil {
			return model.OrderAcceptanceResult{}, err
		}
		reason = ""
	case "reject":
		if err := s.authorizePermission(ctx, actor, storeID, PermissionCancel); err != nil {
			return model.OrderAcceptanceResult{}, err
		}
		if reason == "" || utf8.RuneCountInString(reason) > 500 {
			return model.OrderAcceptanceResult{}, fail(consts.CodeInvalidRequest, "请填写拒单原因")
		}
	default:
		return model.OrderAcceptanceResult{}, fail(consts.CodeInvalidRequest, "接单决定无效")
	}
	repo, err := s.publicRepository()
	if err != nil {
		return model.OrderAcceptanceResult{}, err
	}
	hash, err := acceptanceRequestHash(actor, storeID, orderID, decision, reason)
	if err != nil {
		return model.OrderAcceptanceResult{}, gerror.WrapCode(consts.CodeInternal, err, "计算接单请求哈希")
	}
	result, err := repo.DecideOrderAcceptance(ctx, model.OrderAcceptanceCommand{
		TenantID: actor.TenantID, StoreID: storeID, OrderID: orderID, Decision: decision, Reason: reason,
		ActorID: actor.UserID, PlatformActorID: actor.PlatformAdminID, RequestID: requestID, RequestSHA256: hash,
		ChangedAt: s.now().UTC(),
	})
	if err != nil {
		return model.OrderAcceptanceResult{}, preserveCode(err, "处理扫码接单")
	}
	return result, nil
}

// acceptanceBlocksKitchen 判断待接单的扫码订单是否还不能进入制作、出餐或完成。
func acceptanceBlocksKitchen(acceptance, toStatus string) bool {
	if acceptance != model.OrderAcceptancePending {
		return false
	}
	switch toStatus {
	case model.OrderStatusPreparing, model.OrderStatusReady, model.OrderStatusCompleted:
		return true
	default:
		return false
	}
}

func acceptanceRequestHash(actor Actor, storeID, orderID, decision, reason string) (string, error) {
	encoded, err := json.Marshal(struct {
		TenantID        string `json:"tenantId"`
		StoreID         string `json:"storeId"`
		OrderID         string `json:"orderId"`
		Decision        string `json:"decision"`
		Reason          string `json:"reason"`
		ActorID         string `json:"actorId,omitempty"`
		PlatformActorID string `json:"platformActorId,omitempty"`
	}{actor.TenantID, storeID, orderID, decision, reason, actor.UserID, actor.PlatformAdminID})
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:]), nil
}
