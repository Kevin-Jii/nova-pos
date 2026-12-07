package dining

import (
	"context"
	"strings"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

// PublicTableLookupRepository 是公开点餐校验桌码所需的可选仓储能力，由 MySQL
// 仓储实现（与 catalog 的 PublicStoreRepository 同一模式，主 Repository 接口不膨胀）。
type PublicTableLookupRepository interface {
	// FindTableByToken 按 token 解析桌台（校验租户/门店/桌台/桌码各级启用状态），
	// 无效或已停用时返回空；与 ResolveTableByToken 的区别是不累计扫码统计。
	FindTableByToken(context.Context, string) (*model.ResolvedTableContext, error)
}

// LookupTableContext 公开点餐链路的桌码校验：下单与订单查询都会调用。校验逻辑与
// ResolveTable 一致（双维度限流、各级停用统一按无效处理），但不写扫码统计——
// 订单状态页会轮询查询，计入扫码次数会污染统计口径。
func (s *Service) LookupTableContext(ctx context.Context, token string) (*model.ResolvedTableContext, error) {
	token = strings.TrimSpace(token)
	if token == "" || utf8.RuneCountInString(token) > 64 {
		return nil, fail(consts.CodeInvalidRequest, "桌码参数不正确")
	}
	repo, ok := s.repository.(PublicTableLookupRepository)
	if !ok || repo == nil {
		return nil, fail(consts.CodeInternal, "桌码校验仓储未启用")
	}
	now := s.now()
	clientIP := "unknown"
	if request := g.RequestFromCtx(ctx); request != nil {
		if ip := request.GetClientIp(); ip != "" {
			clientIP = ip
		}
	}
	if s.resolveLimits != nil {
		if !s.resolveLimits.allow("lookup-ip:"+clientIP, resolvePerIPLimit, now) || !s.resolveLimits.allow("lookup-token:"+token, resolvePerTokenLimit, now) {
			return nil, fail(consts.CodeTooManyRequests, "操作过于频繁，请稍后再试")
		}
	}
	value, err := repo.FindTableByToken(ctx, token)
	if err != nil {
		return nil, preserveCode(err, "校验桌码")
	}
	if value == nil {
		return nil, fail(consts.CodeNotFound, "桌码无效或已停用")
	}
	return value, nil
}
