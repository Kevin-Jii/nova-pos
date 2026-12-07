package dining

import (
	"context"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

const (
	// resolvePerIPLimit / resolvePerTokenLimit 是公开解析接口每分钟的固定窗口上限：
	// 正常扫码远低于此，批量猜测 token 会被挡住。
	resolvePerIPLimit    = 120
	resolvePerTokenLimit = 240
)

// resolveLimiter 是公开桌码解析的进程内固定窗口限流器（多实例部署时各实例独立计数，
// 作为防猜测的第一道闸已足够；更严格的全局限流随公开接口统一治理补强）。
type resolveLimiter struct {
	mu      sync.Mutex
	windows map[string]*resolveWindow
}

type resolveWindow struct {
	start time.Time
	count int
}

func newResolveLimiter() *resolveLimiter {
	return &resolveLimiter{windows: make(map[string]*resolveWindow)}
}

// allow 判断 key 在当前一分钟窗口内是否还可放行，并顺带清理过期窗口防内存膨胀。
func (l *resolveLimiter) allow(key string, limit int, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.windows) > 4096 {
		for k, w := range l.windows {
			if now.Sub(w.start) >= time.Minute {
				delete(l.windows, k)
			}
		}
	}
	w, ok := l.windows[key]
	if !ok || now.Sub(w.start) >= time.Minute {
		l.windows[key] = &resolveWindow{start: now, count: 1}
		return true
	}
	if w.count >= limit {
		return false
	}
	w.count++
	return true
}

// SetTableQRStatus 校验管理权限后启用或停用桌码；桌码停用只让扫码解析失效，不影响桌台开台。
func (s *Service) SetTableQRStatus(ctx context.Context, actor Actor, storeID, tableID string, status uint8, requestID string) (*model.DiningTable, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionManage); err != nil {
		return nil, err
	}
	tableID = strings.TrimSpace(tableID)
	if tableID == "" || utf8.RuneCountInString(tableID) > 26 || !validDiningStatus(status) {
		return nil, fail(consts.CodeInvalidRequest, "必须提供有效的桌台和桌码状态")
	}
	updated, err := s.repository.SetTableQRStatus(ctx, actor.TenantID, storeID, tableID, status, s.now(), actor.UserID, actor.PlatformAdminID, requestID)
	if err != nil {
		return nil, preserveCode(err, "更新桌码状态")
	}
	if updated == nil {
		return nil, fail(consts.CodeNotFound, "未找到餐桌")
	}
	updated.FloorStatus = deriveFloorStatus(*updated)
	return updated, nil
}

// ResetTableQR 校验管理权限后轮换桌码 token：旧 token 立即失效（已打印的旧桌码随之作废），扫码统计清零。
func (s *Service) ResetTableQR(ctx context.Context, actor Actor, storeID, tableID string, requestID string) (*model.DiningTable, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionManage); err != nil {
		return nil, err
	}
	tableID = strings.TrimSpace(tableID)
	if tableID == "" || utf8.RuneCountInString(tableID) > 26 {
		return nil, fail(consts.CodeInvalidRequest, "必须提供有效的桌台")
	}
	token, err := newTableQRToken()
	if err != nil {
		return nil, preserveCode(err, "生成新桌码")
	}
	updated, err := s.repository.ResetTableQRToken(ctx, actor.TenantID, storeID, tableID, token, s.now(), actor.UserID, actor.PlatformAdminID, requestID)
	if err != nil {
		return nil, preserveCode(err, "重置桌码")
	}
	if updated == nil {
		return nil, fail(consts.CodeNotFound, "未找到餐桌")
	}
	updated.FloorStatus = deriveFloorStatus(*updated)
	return updated, nil
}

// ResolveTable 公开解析桌码：先按来源 IP 与 token 双维度限流，再由仓储在租户隔离下
// 校验租户/门店/桌台/桌码状态并记录扫码统计。接口免登录，token 本身即凭证。
func (s *Service) ResolveTable(ctx context.Context, token string) (*model.ResolvedTableContext, error) {
	token = strings.TrimSpace(token)
	if token == "" || utf8.RuneCountInString(token) > 64 {
		return nil, fail(consts.CodeInvalidRequest, "桌码参数不正确")
	}
	now := s.now()
	clientIP := "unknown"
	if request := g.RequestFromCtx(ctx); request != nil {
		if ip := request.GetClientIp(); ip != "" {
			clientIP = ip
		}
	}
	if s.resolveLimits != nil {
		if !s.resolveLimits.allow("ip:"+clientIP, resolvePerIPLimit, now) || !s.resolveLimits.allow("token:"+token, resolvePerTokenLimit, now) {
			return nil, fail(consts.CodeTooManyRequests, "扫码过于频繁，请稍后再试")
		}
	}
	value, err := s.repository.ResolveTableByToken(ctx, token, now)
	if err != nil {
		return nil, preserveCode(err, "解析桌码")
	}
	if value == nil {
		return nil, fail(consts.CodeNotFound, "桌码无效或已停用")
	}
	return value, nil
}
