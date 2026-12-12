package middleware

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"api-server/internal/consts"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// 全接口防重复提交（幂等中间件）：
// 写请求（POST/PUT/PATCH/DELETE）带 Idempotency-Key 时，先在
// api_idempotency_keys 占位再执行业务；同键同请求体重试直接重放原响应，
// 处理中重复提交返回 409，同键不同请求体返回 409。网络卡顿连点、
// 客户端重试、断线重发都不会产生第二次业务执行。
// 无幂等键的请求透传（兼容旧客户端）；登录/刷新等 auth 接口不参与，
// 避免令牌响应被重放。记录保留 24 小时，过期可被同键重新占位。

const (
	idempotencyHeader      = "Idempotency-Key"
	idempotencyMaxKeyLen   = 128
	idempotencyProcessing  = 0
	idempotencyDone        = 1
	idempotencyRecordTTL   = 24 * time.Hour
	idempotencyStaleAfter  = 60 * time.Second
)

var idempotencyMethods = map[string]bool{
	http.MethodPost: true, http.MethodPut: true,
	http.MethodPatch: true, http.MethodDelete: true,
}

// idempotencyScope 计算幂等作用域哈希：只绑定方法、路径与键，不绑令牌。
// 令牌会轮换（401 刷新、提前刷新、重启重登），绑令牌会让 pending 重试
// 被当成新请求重复执行；键是 128 位随机数且请求体哈希另行校验，
// 他人重放需同时知道键与完全相同的请求体，门槛足够。
func idempotencyScope(method, path, key string) string {
	sum := sha256.Sum256([]byte(method + "|" + path + "|" + key))
	return hex.EncodeToString(sum[:])
}

func idempotencyRequestHash(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// idempotencyApplicable 判断请求是否参与幂等保护。
func idempotencyApplicable(r *ghttp.Request) (string, bool) {
	if !idempotencyMethods[r.Method] {
		return "", false
	}
	key := strings.TrimSpace(r.Header.Get(idempotencyHeader))
	if key == "" || len(key) > idempotencyMaxKeyLen {
		return "", false
	}
	if strings.Contains(r.URL.Path, "/auth/") {
		return "", false
	}
	return key, true
}

type idempotencyRecord struct {
	RequestHash    string    `json:"request_hash"`
	Status         int       `json:"status"`
	ResponseStatus int       `json:"response_status"`
	ResponseBody   string    `json:"response_body"`
	CreatedAt      time.Time `json:"created_at"`
	ExpiresAt      time.Time `json:"expires_at"`
}

// Idempotency 是防重复提交中间件，位于 HandlerResponse 外层以捕获最终响应信封。
func Idempotency(r *ghttp.Request) {
	key, ok := idempotencyApplicable(r)
	if !ok {
		r.Middleware.Next()
		return
	}
	ctx := r.Context()
	scope := idempotencyScope(r.Method, r.URL.Path, key)
	requestHash := idempotencyRequestHash(r.GetBody())
	now := time.Now()
	expiresAt := now.Add(idempotencyRecordTTL)

	_, err := g.DB().Exec(ctx,
		"INSERT INTO api_idempotency_keys (scope_hash, request_hash, status, created_at, expires_at) VALUES (?, ?, ?, ?, ?)",
		scope, requestHash, idempotencyProcessing, now, expiresAt)
	if err != nil {
		// 占位失败多半是同键已存在：查记录决定重放、拒绝还是接管过期记录。
		var record idempotencyRecord
		scanErr := g.DB().GetScan(ctx, &record,
			"SELECT request_hash, status, response_status, COALESCE(response_body,'') AS response_body, created_at, expires_at FROM api_idempotency_keys WHERE scope_hash = ?",
			scope)
		if scanErr != nil {
			// 查不到记录说明占位失败是其他 DB 故障：不阻断业务，降级透传。
			g.Log().Warningf(ctx, "幂等占位失败且无记录，降级透传：%v", err)
			r.Middleware.Next()
			return
		}
		if record.RequestHash != requestHash {
			writeIdempotencyConflict(r, "幂等键已被其他请求使用，请勿重复提交")
			return
		}
		if record.Status == idempotencyDone && now.Before(record.ExpiresAt) {
			replayIdempotencyResponse(r, record)
			return
		}
		stale := record.Status == idempotencyProcessing && now.Sub(record.CreatedAt) > idempotencyStaleAfter
		expired := !now.Before(record.ExpiresAt)
		if !stale && !expired {
			writeIdempotencyConflict(r, "请求正在处理中，请勿重复提交")
			return
		}
		// 处理中超时（进程崩溃）或记录过期：接管占位后继续执行。
		if _, err := g.DB().Exec(ctx,
			"UPDATE api_idempotency_keys SET request_hash = ?, status = ?, response_status = 0, response_body = NULL, created_at = ?, expires_at = ? WHERE scope_hash = ?",
			requestHash, idempotencyProcessing, now, expiresAt, scope); err != nil {
			g.Log().Warningf(ctx, "幂等接管失败，降级透传：%v", err)
			r.Middleware.Next()
			return
		}
	}

	r.Middleware.Next()

	status := r.Response.Status
	if status == 0 {
		status = http.StatusOK
	}
	if status >= http.StatusInternalServerError || status == http.StatusUnauthorized || status == http.StatusForbidden {
		// 服务端错误与鉴权失败不落幂等记录：前者允许同键重试真正执行，
		// 后者避免令牌刷新后的重试被重放旧的 401/403。
		_, _ = g.DB().Exec(ctx, "DELETE FROM api_idempotency_keys WHERE scope_hash = ?", scope)
		return
	}
	_, _ = g.DB().Exec(ctx,
		"UPDATE api_idempotency_keys SET status = ?, response_status = ?, response_body = ? WHERE scope_hash = ?",
		idempotencyDone, status, string(r.Response.Buffer()), scope)
}

// replayIdempotencyResponse 重放已完成请求的原响应，仅刷新 requestId。
func replayIdempotencyResponse(r *ghttp.Request, record idempotencyRecord) {
	body := record.ResponseBody
	var envelope map[string]json.RawMessage
	if json.Unmarshal([]byte(body), &envelope) == nil {
		if requestID := r.Header.Get(requestIDHeader); requestID != "" {
			if encoded, err := json.Marshal(requestID); err == nil {
				envelope["requestId"] = encoded
				if rebuilt, err := json.Marshal(envelope); err == nil {
					body = string(rebuilt)
				}
			}
		}
	}
	r.Response.Status = record.ResponseStatus
	r.Response.Header().Set("Content-Type", "application/json; charset=utf-8")
	r.Response.Header().Set("X-Idempotent-Replay", "true")
	r.Response.Write(body)
}

// writeIdempotencyConflict 返回 409 冲突信封（与统一响应结构一致）。
func writeIdempotencyConflict(r *ghttp.Request, message string) {
	r.Response.Status = http.StatusConflict
	r.Response.WriteJson(Response{
		Code:      consts.CodeConflict.Code(),
		Message:   message,
		Data:      nil,
		RequestID: r.Header.Get(requestIDHeader),
	})
}
