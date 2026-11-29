package platformcatalog

import (
	"api-server/internal/apperr"

	"github.com/gogf/gf/v2/errors/gcode"
)

// fail 构造菜单模块的业务错误，可选自定义文案。
func fail(code gcode.Code, text ...string) error {
	message := ""
	if len(text) > 0 {
		message = text[0]
	}
	return apperr.New("catalog", "菜单", code, message)
}
