package system

type ControllerV1 struct{}

// NewV1 构造系统模块 v1 控制器。
func NewV1() *ControllerV1 {
	return &ControllerV1{}
}
