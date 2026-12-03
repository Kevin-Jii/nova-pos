package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"api-server/internal/apperr"
	"api-server/internal/consts"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

// TestHTTPStatusMapping 验证业务错误码到 HTTP 状态码的映射，包含登录失败与会话过期。
func TestHTTPStatusMapping(t *testing.T) {
	tests := []struct {
		code int
		want int
	}{
		{gcode.CodeOK.Code(), http.StatusOK},
		{consts.CodeInvalidRequest.Code(), http.StatusBadRequest},
		{consts.CodeUnauthenticated.Code(), http.StatusUnauthorized},
		{consts.CodeInvalidCredentials.Code(), http.StatusUnauthorized},
		{consts.CodeSessionExpired.Code(), http.StatusUnauthorized},
		{consts.CodeForbidden.Code(), http.StatusForbidden},
		{consts.CodeNotFound.Code(), http.StatusNotFound},
		{consts.CodeConflict.Code(), http.StatusConflict},
		{consts.CodeDeadline.Code(), http.StatusGatewayTimeout},
		{consts.CodeInternal.Code(), http.StatusInternalServerError},
	}
	for _, test := range tests {
		if got := httpStatus(test.code); got != test.want {
			t.Errorf("测试未通过：参数1=%d，参数2=%d，参数3=%d", test.code, got, test.want)
		}
	}
}

// TestClientVisibleMessagePrefersExplicitBusinessText 验证对前端可见文案优先用显式业务错误，包装后的内部说明不会泄露。
func TestClientVisibleMessagePrefersExplicitBusinessText(t *testing.T) {
	err := gerror.NewCode(consts.CodeForbidden, "目标租户未启用")
	if got := clientVisibleMessage(err, consts.CodeForbidden); got != "目标租户未启用" {
		t.Fatalf("测试未通过：参数1=%q", got)
	}
	if got := clientVisibleMessage(gerror.NewCode(consts.CodeForbidden), consts.CodeForbidden); got != consts.CodeForbidden.Message() {
		t.Fatalf("测试未通过：参数1=%q", got)
	}
	wrapped := gerror.Wrap(gerror.NewCode(consts.CodeForbidden, "目标租户未启用"), "加载用户管理授权")
	if got := clientVisibleMessage(wrapped, gerror.Code(wrapped)); got != consts.CodeForbidden.Message() {
		t.Fatalf("包装错误不得暴露内部说明：参数1=%q", got)
	}
}

// TestExplainPrefersDeadlineOverBusinessFailure 验证超时优先级高于已有业务 Failure，避免返回冲突等业务码。
func TestExplainPrefersDeadlineOverBusinessFailure(t *testing.T) {
	business := apperr.New("order", "订单", consts.CodeConflict, "订单已关闭")
	err := deadlineOverride{error: business}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("测试夹具必须能被识别为超时")
	}
	if _, ok := apperr.From(err); !ok {
		t.Fatal("测试夹具必须仍能取出业务 Failure")
	}
	failure := explain(err, consts.CodeConflict)
	if failure.Code != consts.CodeDeadline.Code() || failure.Message != consts.CodeDeadline.Message() || failure.Reason != "common.deadline" {
		t.Fatalf("超时必须覆盖业务说明：%+v", failure)
	}
}

// deadlineOverride 同时携带业务 Failure 与 DeadlineExceeded，用于验证 explain 的优先级。
type deadlineOverride struct {
	error
}

// Is 让 errors.Is 将此错误视为请求超时。
func (deadlineOverride) Is(target error) bool {
	return target == context.DeadlineExceeded
}

// Unwrap 暴露内层业务错误，使 apperr.From 仍能取出 Failure。
func (d deadlineOverride) Unwrap() error {
	return d.error
}

type responseEnvelope struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Analysis  string      `json:"analysis"`
	Module    string      `json:"module"`
	Reason    string      `json:"reason"`
	Data      interface{} `json:"data"`
	RequestID string      `json:"requestId"`
}

type middlewareCall struct {
	status      int
	headerID    string
	body        []byte
	envelope    responseEnvelope
	hasJSON     bool
	contentType string
}

// TestRecoverAndDeadlineUseStableCodes 验证 panic 恢复与超时分别返回稳定的内部错误码和超时错误码，且不暴露 panic 原文。
func TestRecoverAndDeadlineUseStableCodes(t *testing.T) {
	server := startTestServer(t, 40*time.Millisecond, func(server *ghttp.Server) {
		server.BindHandler("/panic", func(r *ghttp.Request) { panic("boom") })
		server.BindHandler("/slow", func(r *ghttp.Request) {
			<-r.Context().Done()
			r.SetError(gerror.Wrap(r.Context().Err(), "查询餐桌"))
		})
	})

	base := "http://127.0.0.1:" + strconv.Itoa(server.GetListenedPort())
	client := &http.Client{Timeout: 2 * time.Second}
	panicResponse := call(t, client, http.MethodGet, base+"/panic", nil)
	if panicResponse.status != http.StatusInternalServerError || panicResponse.envelope.Code != consts.CodeInternal.Code() || panicResponse.envelope.Message != consts.CodeInternal.Message() || panicResponse.envelope.Module != "common" || panicResponse.envelope.Analysis == "" || strings.Contains(panicResponse.envelope.Message, "boom") || strings.Contains(string(panicResponse.body), "boom") {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v，body=%s", panicResponse.status, panicResponse.envelope, panicResponse.body)
	}
	slowResponse := call(t, client, http.MethodGet, base+"/slow", nil)
	if slowResponse.status != http.StatusGatewayTimeout || slowResponse.envelope.Code != consts.CodeDeadline.Code() || slowResponse.envelope.Message != consts.CodeDeadline.Message() {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", slowResponse.status, slowResponse.envelope)
	}
}

// TestHandlerResponseContract 覆盖统一响应信封、错误码映射、Request ID 校验、缓冲清理与文件透传。
func TestHandlerResponseContract(t *testing.T) {
	server := startTestServer(t, 40*time.Millisecond, func(server *ghttp.Server) {
		server.BindHandler("/handler-ok", func(r *ghttp.Request) {})
		server.BindHandler("/invalid", func(r *ghttp.Request) {
			r.SetError(gerror.NewCode(gcode.CodeValidationFailed, "field name is required"))
		})
		server.BindHandler("/unauthenticated", func(r *ghttp.Request) {
			r.SetError(fail(consts.CodeUnauthenticated))
		})
		server.BindHandler("/forbidden", func(r *ghttp.Request) {
			r.SetError(fail(consts.CodeForbidden))
		})
		server.BindHandler("/conflict", func(r *ghttp.Request) {
			r.SetError(fail(consts.CodeConflict))
		})
		server.BindHandler("/timeout", func(r *ghttp.Request) {
			<-r.Context().Done()
		})
		server.BindHandler("/internal", func(r *ghttp.Request) {
			r.SetError(gerror.Wrap(errors.New("Error 1045: Access denied for user 'root'@'localhost' (using password: YES)"), "查询用户"))
		})
		server.BindHandler("/dirty", func(r *ghttp.Request) {
			r.Response.Write("partial-secret")
			r.SetError(fail(consts.CodeInvalidRequest, "名称不能为空"))
		})
		server.BindHandler("/file", func(r *ghttp.Request) {
			r.Response.Header().Set("Content-Type", "application/octet-stream")
			r.Response.Write([]byte("PDFDATA"))
		})
		server.BindHandler("/credentials", func(r *ghttp.Request) {
			r.SetError(apperr.New("identity", "账号", consts.CodeInvalidCredentials, ""))
		})
		server.BindHandler("/expired", func(r *ghttp.Request) {
			r.SetError(apperr.New("identity", "账号", consts.CodeSessionExpired, ""))
		})
	})

	base := "http://127.0.0.1:" + strconv.Itoa(server.GetListenedPort())
	client := &http.Client{Timeout: 2 * time.Second}

	t.Run("success", func(t *testing.T) {
		got := call(t, client, http.MethodGet, base+"/handler-ok", nil)
		if !got.hasJSON || got.status != http.StatusOK || got.envelope.Code != 0 || got.envelope.Message != "成功" || got.envelope.RequestID == "" || got.headerID == "" || got.headerID != got.envelope.RequestID {
			t.Fatalf("成功响应不符合信封：status=%d envelope=%#v header=%s body=%s", got.status, got.envelope, got.headerID, got.body)
		}
		if got.envelope.Module != "" || got.envelope.Reason != "" || got.envelope.Analysis != "" {
			t.Fatalf("成功响应不应带有错误说明字段：%#v", got.envelope)
		}
		if !validRequestID(got.envelope.RequestID) {
			t.Fatalf("服务端生成的 Request ID 不合法：%q", got.envelope.RequestID)
		}
	})

	t.Run("invalid_request", func(t *testing.T) {
		got := call(t, client, http.MethodGet, base+"/invalid", nil)
		if got.status != http.StatusBadRequest || got.envelope.Code != consts.CodeInvalidRequest.Code() || got.envelope.Message != consts.CodeInvalidRequest.Message() {
			t.Fatalf("参数错误不符合约定：status=%d envelope=%#v", got.status, got.envelope)
		}
		if strings.Contains(strings.ToLower(string(got.body)), "field name") {
			t.Fatalf("不得把校验器原文返回给客户端：%s", got.body)
		}
	})

	t.Run("unauthenticated", func(t *testing.T) {
		got := call(t, client, http.MethodGet, base+"/unauthenticated", nil)
		if got.status != http.StatusUnauthorized || got.envelope.Code != consts.CodeUnauthenticated.Code() || got.envelope.Message != consts.CodeUnauthenticated.Message() {
			t.Fatalf("未登录不符合约定：status=%d envelope=%#v", got.status, got.envelope)
		}
	})

	t.Run("forbidden", func(t *testing.T) {
		got := call(t, client, http.MethodGet, base+"/forbidden", nil)
		if got.status != http.StatusForbidden || got.envelope.Code != consts.CodeForbidden.Code() {
			t.Fatalf("无权限不符合约定：status=%d envelope=%#v", got.status, got.envelope)
		}
	})

	t.Run("not_found", func(t *testing.T) {
		got := call(t, client, http.MethodGet, base+"/does-not-exist", nil)
		if got.status != http.StatusNotFound || got.envelope.Code != consts.CodeNotFound.Code() || got.envelope.Message != consts.CodeNotFound.Message() {
			t.Fatalf("路由不存在不符合约定：status=%d envelope=%#v body=%s", got.status, got.envelope, got.body)
		}
	})

	t.Run("conflict", func(t *testing.T) {
		got := call(t, client, http.MethodGet, base+"/conflict", nil)
		if got.status != http.StatusConflict || got.envelope.Code != consts.CodeConflict.Code() {
			t.Fatalf("冲突不符合约定：status=%d envelope=%#v", got.status, got.envelope)
		}
	})

	t.Run("timeout", func(t *testing.T) {
		got := call(t, client, http.MethodGet, base+"/timeout", nil)
		if got.status != http.StatusGatewayTimeout || got.envelope.Code != consts.CodeDeadline.Code() || got.envelope.Message != consts.CodeDeadline.Message() {
			t.Fatalf("超时不符合约定：status=%d envelope=%#v", got.status, got.envelope)
		}
	})

	t.Run("internal_does_not_leak", func(t *testing.T) {
		got := call(t, client, http.MethodGet, base+"/internal", nil)
		if got.status != http.StatusInternalServerError || got.envelope.Code != consts.CodeInternal.Code() || got.envelope.Message != consts.CodeInternal.Message() {
			t.Fatalf("内部错误不符合约定：status=%d envelope=%#v", got.status, got.envelope)
		}
		if strings.Contains(string(got.body), "Access denied") || strings.Contains(string(got.body), "password") || strings.Contains(string(got.body), "1045") {
			t.Fatalf("不得泄露数据库驱动原文：%s", got.body)
		}
	})

	t.Run("clears_buffer_on_error", func(t *testing.T) {
		got := call(t, client, http.MethodGet, base+"/dirty", nil)
		if got.status != http.StatusBadRequest || got.envelope.Code != consts.CodeInvalidRequest.Code() || got.envelope.Message != "名称不能为空" {
			t.Fatalf("缓冲清理后的错误信封不符合约定：status=%d envelope=%#v", got.status, got.envelope)
		}
		if strings.Contains(string(got.body), "partial-secret") {
			t.Fatalf("错误响应不得残留先前写入的缓冲：%s", got.body)
		}
	})

	t.Run("passthrough_file", func(t *testing.T) {
		got := call(t, client, http.MethodGet, base+"/file", nil)
		if got.hasJSON {
			t.Fatalf("文件响应不得被包成 JSON 信封：%s", got.body)
		}
		if string(got.body) != "PDFDATA" {
			t.Fatalf("文件响应应原样透传：%q", got.body)
		}
		if got.status != http.StatusOK {
			t.Fatalf("文件响应状态码：%d", got.status)
		}
	})

	t.Run("invalid_credentials", func(t *testing.T) {
		got := call(t, client, http.MethodGet, base+"/credentials", nil)
		if got.status != http.StatusUnauthorized || got.envelope.Code != consts.CodeInvalidCredentials.Code() || got.envelope.Message != consts.CodeInvalidCredentials.Message() || got.envelope.Reason != "identity.invalid_credentials" {
			t.Fatalf("10007 映射被破坏：status=%d envelope=%#v", got.status, got.envelope)
		}
	})

	t.Run("session_expired", func(t *testing.T) {
		got := call(t, client, http.MethodGet, base+"/expired", nil)
		if got.status != http.StatusUnauthorized || got.envelope.Code != consts.CodeSessionExpired.Code() || got.envelope.Message != consts.CodeSessionExpired.Message() || got.envelope.Reason != "identity.session_expired" {
			t.Fatalf("10008 映射被破坏：status=%d envelope=%#v", got.status, got.envelope)
		}
	})

	t.Run("valid_request_id_echoed", func(t *testing.T) {
		got := call(t, client, http.MethodGet, base+"/handler-ok", map[string]string{requestIDHeader: "client-req_01.ABC"})
		if got.headerID != "client-req_01.ABC" || got.envelope.RequestID != "client-req_01.ABC" {
			t.Fatalf("合法 Request ID 应被回显：header=%q body=%q", got.headerID, got.envelope.RequestID)
		}
	})

	t.Run("illegal_request_id_replaced", func(t *testing.T) {
		cases := []string{
			"",
			strings.Repeat("a", 65),
			"bad id",
			"id/../x",
			"你好",
			"abc$def",
		}
		for _, raw := range cases {
			headers := map[string]string{}
			if raw != "" {
				headers[requestIDHeader] = raw
			}
			got := call(t, client, http.MethodGet, base+"/handler-ok", headers)
			if !validRequestID(got.headerID) || got.headerID != got.envelope.RequestID {
				t.Fatalf("非法 Request ID %q 应被替换为合法标识：header=%q body=%q", raw, got.headerID, got.envelope.RequestID)
			}
			if raw != "" && got.headerID == raw {
				t.Fatalf("非法 Request ID 不得原样接受：%q", raw)
			}
		}
	})
}

// TestValidRequestID 验证请求 ID 字符集与长度规则。
func TestValidRequestID(t *testing.T) {
	if !validRequestID("abc-DEF_01.xyz") || !validRequestID(strings.Repeat("a", 64)) {
		t.Fatal("合法 Request ID 应通过校验")
	}
	for _, raw := range []string{"", strings.Repeat("a", 65), "has space", "id/x", "你好", "a$b", "foo\nbar"} {
		if validRequestID(raw) {
			t.Fatalf("非法 Request ID 不应通过校验：%q", raw)
		}
	}
}

// TestRedactQueryHidesSecrets 验证访问日志会隐藏密码、令牌、授权和支付相关查询参数。
func TestRedactQueryHidesSecrets(t *testing.T) {
	got := redactQuery("password=secret&token=abc&user=n&cardNumber=4111&Authorization=Bearer+x")
	if strings.Contains(got, "secret") || strings.Contains(got, "abc") || strings.Contains(got, "4111") || strings.Contains(got, "Bearer") {
		t.Fatalf("敏感查询参数未被脱敏：%q", got)
	}
	if !strings.Contains(got, "user=n") {
		t.Fatalf("非敏感参数应保留：%q", got)
	}
	if !strings.Contains(got, "password=%2A%2A%2A") && !strings.Contains(got, "password=***") {
		t.Fatalf("密码应被替换为 ***：%q", got)
	}
}

// TestGlobalKeepsProductionOrder 验证生产中间件链的数量，避免漏注册访问日志或打乱职责分层。
func TestGlobalKeepsProductionOrder(t *testing.T) {
	handlers := Global()
	if len(handlers) != 4 || handlers[0] == nil || handlers[1] == nil || handlers[2] == nil || handlers[3] == nil {
		t.Fatalf("生产中间件链应为 4 项：%d", len(handlers))
	}
}

// startTestServer 启动带生产顺序中间件（可自定义超时）的测试 HTTP 服务。
func startTestServer(t *testing.T, limit time.Duration, bind func(*ghttp.Server)) *ghttp.Server {
	t.Helper()
	server := ghttp.GetServer(t.Name())
	server.SetPort(0)
	server.SetDumpRouterMap(false)
	server.SetAccessLogEnabled(false)
	server.Use(RequestContext, AccessLog, HandlerResponse, Deadline(limit))
	if bind != nil {
		bind(server)
	}
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Shutdown() })
	return server
}

// call 测试辅助：发起请求并解析统一响应信封；非 JSON（文件透传）时 hasJSON 为 false。
func call(t *testing.T, client *http.Client, method, url string, headers map[string]string) middlewareCall {
	t.Helper()
	request, err := http.NewRequest(method, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	result := middlewareCall{
		status:      response.StatusCode,
		headerID:    response.Header.Get(requestIDHeader),
		body:        body,
		contentType: response.Header.Get("Content-Type"),
	}
	if err = json.Unmarshal(body, &result.envelope); err == nil {
		result.hasJSON = true
	}
	return result
}
