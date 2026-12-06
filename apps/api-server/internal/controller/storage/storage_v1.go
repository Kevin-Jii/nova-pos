package storage

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	"api-server/api/storage/v1"
)

func (c *ControllerV1) requireService() error {
	if c.service == nil {
		return gerror.New("对象存储未启用：请设置 RUSTFS_ENABLED=true 并配置 RUSTFS_* 环境变量")
	}
	return nil
}

// Health 列主 bucket 根目录验证连通性。
func (c *ControllerV1) Health(ctx context.Context, req *v1.HealthReq) (*v1.HealthRes, error) {
	if err := c.requireService(); err != nil {
		return &v1.HealthRes{Enabled: false}, nil
	}
	objects, err := c.service.List("", false)
	if err != nil {
		return nil, err
	}
	return &v1.HealthRes{Enabled: true, Bucket: c.service.Bucket(), Objects: len(objects)}, nil
}

// PresignUpload 申请预签名上传 URL。
func (c *ControllerV1) PresignUpload(ctx context.Context, req *v1.PresignUploadReq) (*v1.PresignUploadRes, error) {
	if err := c.requireService(); err != nil {
		return nil, err
	}
	objectName := strings.TrimPrefix(strings.TrimSpace(req.ObjectName), "/")
	if objectName == "" {
		return nil, gerror.New("objectName 不能为空")
	}
	expires := req.ExpiresSeconds
	if expires <= 0 {
		expires = 900
	}
	if expires > 3600 {
		expires = 3600
	}
	uploadURL, err := c.service.GetPresignedPutURL(objectName, time.Duration(expires)*time.Second, req.ContentType)
	if err != nil {
		return nil, err
	}
	return &v1.PresignUploadRes{
		Bucket:     c.service.Bucket(),
		ObjectName: objectName,
		UploadURL:  uploadURL,
		PublicURL:  c.service.GetPublicURL(objectName),
		ExpiresIn:  expires,
	}, nil
}

// DeleteObject 删除主 bucket 中的对象。
func (c *ControllerV1) DeleteObject(ctx context.Context, req *v1.DeleteObjectReq) (*v1.DeleteObjectRes, error) {
	if err := c.requireService(); err != nil {
		return nil, err
	}
	objectName := strings.TrimPrefix(strings.TrimSpace(req.ObjectName), "/")
	if objectName == "" {
		return nil, gerror.New("objectName 不能为空")
	}
	if err := c.service.Delete(objectName); err != nil {
		return nil, err
	}
	return &v1.DeleteObjectRes{ObjectName: objectName, Deleted: true}, nil
}
