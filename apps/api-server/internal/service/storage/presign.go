package storage

import (
	"context"
	"fmt"
	"time"
)

// Bucket 返回主 bucket 名称。
func (s *RustFSService) Bucket() string {
	return s.bucketName
}

// GetPresignedPutURL 生成预签名上传 URL（Nova POS 补充：tower-go 版本只有预签名下载）。
// 桌面端先向 API 申请该 URL，再直传 RustFS，避免文件流经 API 服务。
// 注意：minio-go v7 的 PresignedPutObject 不支持把 Content-Type 签进 URL，
// contentType 参数保留给调用方签名兼容，上传方在 PUT 请求头里自行设置即可。
func (s *RustFSService) GetPresignedPutURL(objectName string, expires time.Duration, contentType string) (string, error) {
	ctx := context.Background()
	u, err := s.client.PresignedPutObject(ctx, s.bucketName, objectName, expires)
	if err != nil {
		return "", fmt.Errorf("生成预签名上传URL失败: %v", err)
	}
	return u.String(), nil
}
