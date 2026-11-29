package middleware

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"testing"
	"time"

	"api-server/internal/consts"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

// TestHTTPStatusMapping 验证业务错误码到 HTTP 状态码的映射。
func TestHTTPStatusMapping(t *testing.T) {
	tests := []struct {
		code int
		want int
	}{
		{gcode.CodeOK.Code(), http.StatusOK},
		{consts.CodeInvalidRequest.Code(), http.StatusBadRequest},
		{consts.CodeUnauthenticated.Code(), http.StatusUnauthorized},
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

type responseEnvelope struct {
	Code     int    `json:"code"`
	Message  string `json:"message"`
	Analysis string `json:"analysis"`
	Module   string `json:"module"`
	Reason   string `json:"reason"`
}

// TestRecoverAndDeadlineUseStableCodes 验证 panic 恢复与超时分别返回稳定的内部错误码和超时错误码，且不暴露 panic 原文。
func TestRecoverAndDeadlineUseStableCodes(t *testing.T) {
	server := ghttp.GetServer(t.Name())
	server.SetPort(0)
	server.SetDumpRouterMap(false)
	server.Use(RequestContext, HandlerResponse, Deadline(40*time.Millisecond))
	server.BindHandler("/panic", func(r *ghttp.Request) { panic("boom") })
	server.BindHandler("/slow", func(r *ghttp.Request) {
		<-r.Context().Done()
		r.SetError(gerror.Wrap(r.Context().Err(), "查询餐桌"))
	})
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Shutdown() })

	base := "http://127.0.0.1:" + strconv.Itoa(server.GetListenedPort())
	client := &http.Client{Timeout: 2 * time.Second}
	panicResponse := call(t, client, base+"/panic")
	if panicResponse.status != http.StatusInternalServerError || panicResponse.envelope.Code != consts.CodeInternal.Code() || panicResponse.envelope.Message != consts.CodeInternal.Message() || panicResponse.envelope.Module != "common" || panicResponse.envelope.Analysis == "" || panicResponse.envelope.Analysis == "boom" {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", panicResponse.status, panicResponse.envelope)
	}
	slowResponse := call(t, client, base+"/slow")
	if slowResponse.status != http.StatusGatewayTimeout || slowResponse.envelope.Code != consts.CodeDeadline.Code() || slowResponse.envelope.Message != consts.CodeDeadline.Message() {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", slowResponse.status, slowResponse.envelope)
	}
}

type middlewareCall struct {
	status   int
	envelope responseEnvelope
}

// call 测试辅助：对指定 URL 发起 GET 并解析统一响应信封。
func call(t *testing.T, client *http.Client, url string) middlewareCall {
	t.Helper()
	response, err := client.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	var envelope responseEnvelope
	if err = json.Unmarshal(body, &envelope); err != nil {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", body, err)
	}
	return middlewareCall{status: response.StatusCode, envelope: envelope}
}
