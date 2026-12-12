// Package notify 提供收银台事件流（SSE）接口：业务变更由服务端主动推送，
// 替代前端轮询。长连接不走统一响应信封，响应中间件对已写原始响应透传。
package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	releaseService "api-server/internal/service/apprelease"
	"api-server/internal/consts"
	appMiddleware "api-server/internal/service/middleware"
	"api-server/internal/service/notify"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

// StoreAccessChecker 判断用户是否可访问指定门店，由授权服务实现。
type StoreAccessChecker interface {
	CanAccessStore(ctx context.Context, tenantID, userID, storeID string) (bool, error)
}

// EventsHandler 返回门店事件流处理器。须挂在已鉴权的路由组下：
// 租户与用户来自令牌声明，门店来自路由并校验访问范围。
func EventsHandler(hub *notify.Hub, access StoreAccessChecker) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		claims, ok := appMiddleware.ClaimsFromContext(r.Context())
		if !ok {
			r.SetError(gerror.NewCode(consts.CodeUnauthenticated))
			return
		}
		storeID := strings.TrimSpace(r.GetRouter("storeId").String())
		if storeID == "" || (claims.StoreID != "" && claims.StoreID != storeID) {
			r.SetError(gerror.NewCode(consts.CodeForbidden))
			return
		}
		allowed, err := access.CanAccessStore(r.Context(), claims.TenantID, claims.UserID, storeID)
		if err != nil {
			r.SetError(gerror.WrapCode(consts.CodeInternal, err, "校验门店访问范围"))
			return
		}
		if !allowed {
			r.SetError(gerror.NewCode(consts.CodeForbidden))
			return
		}

		events, unsubscribe := hub.Subscribe(claims.TenantID, storeID)
		defer unsubscribe()

		header := r.Response.Header()
		header.Set("Content-Type", "text/event-stream")
		header.Set("Cache-Control", "no-cache")
		header.Set("Connection", "keep-alive")
		header.Set("X-Accel-Buffering", "no")
		r.Response.WriteHeader(200)
		r.Response.Write(": connected\n\n")
		// system_hello 携带启动标识与版本信息：桌面端据 bootId 变化感知
		// 服务重启（全局弹窗提示重新登录），据桌面最新版本提示在线更新。
		if hello, err := json.Marshal(releaseService.SystemInfo(r.Context())); err == nil {
			r.Response.Write(fmt.Sprintf("event: system_hello\ndata: %s\n\n", hello))
		}
		r.Response.Flush()

		heartbeat := time.NewTicker(25 * time.Second)
		defer heartbeat.Stop()
		// 断开感知用原始请求上下文：全局 Deadline 中间件给业务上下文套了 15 秒超时，
		// 长连接不能被它掐断（Deadline 已对本路径豁免，这里双保险）。
		done := r.Request.Context().Done()
		for {
			select {
			case <-done:
				return
			case <-heartbeat.C:
				r.Response.Write(": ping\n\n")
				r.Response.Flush()
			case event := <-events:
				payload, err := json.Marshal(event)
				if err != nil {
					continue
				}
				r.Response.Write(fmt.Sprintf("event: %s\ndata: %s\n\n", event.Type, payload))
				r.Response.Flush()
			}
		}
	}
}
