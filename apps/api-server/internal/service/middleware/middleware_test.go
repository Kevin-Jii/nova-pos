package middleware

import (
	"net/http"
	"testing"

	"api-server/internal/consts"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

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
		{consts.CodeInternal.Code(), http.StatusInternalServerError},
	}
	for _, test := range tests {
		if got := httpStatus(test.code); got != test.want {
			t.Errorf("测试未通过：参数1=%d，参数2=%d，参数3=%d", test.code, got, test.want)
		}
	}
}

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
