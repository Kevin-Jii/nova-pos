package storage

import storageService "api-server/internal/service/storage"

type ControllerV1 struct {
	service *storageService.RustFSService
}

// NewV1 构造对象存储控制器；service 为 nil 表示 RustFS 未启用，接口会返回明确错误。
func NewV1(service *storageService.RustFSService) *ControllerV1 {
	return &ControllerV1{service: service}
}
