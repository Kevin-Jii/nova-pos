package middleware

import (
	"net/http"
	"testing"

	"api-server/internal/consts"

	"github.com/gogf/gf/v2/errors/gcode"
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
			t.Errorf("httpStatus(%d) = %d, want %d", test.code, got, test.want)
		}
	}
}
