package storage

import (
	"context"

	"api-server/api/storage/v1"
)

type IStorageV1 interface {
	// Health 检查 RustFS 连通性并返回主 bucket 根目录对象数。
	Health(ctx context.Context, req *v1.HealthReq) (res *v1.HealthRes, err error)
	// PresignUpload 申请预签名上传 URL，客户端凭此直传 RustFS。
	PresignUpload(ctx context.Context, req *v1.PresignUploadReq) (res *v1.PresignUploadRes, err error)
	// DeleteObject 删除主 bucket 中的对象。
	DeleteObject(ctx context.Context, req *v1.DeleteObjectReq) (res *v1.DeleteObjectRes, err error)
}
