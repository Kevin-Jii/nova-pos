package order

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"

	"api-server/internal/consts"
	"api-server/internal/model"
)

// QuickOrderRepository 是快速收银金额单的可选仓储能力，由 MySQL 仓储实现。
type QuickOrderRepository interface {
	// CreateQuickOrder 以幂等键在事务内写入金额单（无明细行）与创建事件。
	CreateQuickOrder(context.Context, model.QuickOrderCommand) (*model.QuickOrderResult, error)
}

// quickRepository 返回金额单仓储，未实现时返回内部错误。
func (s *Service) quickRepository() (QuickOrderRepository, error) {
	repo, ok := s.repository.(QuickOrderRepository)
	if !ok || repo == nil {
		return nil, fail(consts.CodeInternal, "快速收银仓储未启用")
	}
	return repo, nil
}

// CreateQuickOrder 创建快速收银金额单：权限与门店校验同普通下单，金额由收银员
// 输入（接口层校验范围），不经菜单定价；落单直接 confirmed 以便紧接着收款。
func (s *Service) CreateQuickOrder(ctx context.Context, actor Actor, storeID, requestID string, amount int64, note string) (*model.QuickOrderResult, error) {
	if err := s.authorize(ctx, actor, storeID); err != nil {
		return nil, err
	}
	repo, err := s.quickRepository()
	if err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	note = strings.TrimSpace(note)
	digest := sha256.Sum256(mustJSON(struct {
		Amount int64  `json:"amount"`
		Note   string `json:"note"`
	}{amount, note}))
	result, err := repo.CreateQuickOrder(ctx, model.QuickOrderCommand{
		TenantID: actor.TenantID, StoreID: storeID, OrderID: s.newID(),
		RequestID: requestID, RequestSHA256: hex.EncodeToString(digest[:]),
		Amount: amount, Note: note,
		ActorID: actor.UserID, PlatformActorID: actor.PlatformAdminID,
		CreatedAt: s.now().UTC(),
	})
	if err != nil {
		return nil, preserveCode(err, "创建快速收银订单")
	}
	return result, nil
}

// mustJSON 编码幂等哈希入参；结构体字段固定，编码不会失败，失败时退化为空对象。
func mustJSON(value any) []byte {
	encoded, err := json.Marshal(value)
	if err != nil {
		return []byte("{}")
	}
	return encoded
}
