package printer

import (
	"fmt"

	"api-server/internal/apperr"
	"api-server/internal/consts"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

// fail 构造打印机模块的业务错误，可选自定义文案。
func fail(code gcode.Code, text ...string) error {
	message := ""
	if len(text) > 0 {
		message = text[0]
	}
	return apperr.New("printer", "打印机", code, message)
}

// failf 按格式化文案构造打印机模块的业务错误。
func failf(code gcode.Code, format string, args ...any) error {
	return fail(code, fmt.Sprintf(format, args...))
}

// preserveCode 保留已有业务错误码，否则包装为内部错误。
func preserveCode(err error, message string) error {
	if err == nil {
		return nil
	}
	switch gerror.Code(err).Code() {
	case consts.CodeInvalidRequest.Code(), consts.CodeUnauthenticated.Code(), consts.CodeForbidden.Code(), consts.CodeNotFound.Code(), consts.CodeConflict.Code():
		return err
	default:
		return gerror.WrapCode(consts.CodeInternal, err, message)
	}
}
