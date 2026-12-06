package storage

import (
	"context"
	"fmt"
	"net/url"
	"time"
)

// Bucket 返回主 bucket 名称。
func (s *RustFSService) Bucket() string {
	return s.bucketName
}

// GetPresignedPutURL 生成预签名上传 URL（Nova POS 补充：tower-go 版本只有预签名下载）。
// 桌面端先向 API 申请该 URL，再直传 RustFS，避免文件流经 API 服务。
func (s *RustFSService) GetPresignedPutURL(objectName string, expires time.Duration, contentType string) (string, error) {
	ctx := context.Background()
	reqParams := make(url.Values)
	if contentType != "" {
		reqParams.Set("Content-Type", contentType)
	}
	u, err := s.client.PresignedPutObject(ctx, s.bucketName, objectName, expires, reqParams)
	if err != nil {
		return "", fmt.Errorf("生成预签名上传URL失败: %v", err)
	}
	return u.String(), nil
}
