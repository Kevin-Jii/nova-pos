package apprelease

import (
	"context"

	"api-server/api/apprelease/v1"
)

type IAppReleaseV1 interface {
	// PresignReleaseUpload 申请更新包直传文件服务的预签名地址。
	PresignReleaseUpload(ctx context.Context, req *v1.PresignReleaseUploadReq) (res *v1.PresignReleaseUploadRes, err error)
	// CreateRelease 发布桌面新版本（版本号自动生成）并广播更新通知。
	CreateRelease(ctx context.Context, req *v1.CreateReleaseReq) (res *v1.ReleaseRes, err error)
	// ListReleases 查询发布历史。
	ListReleases(ctx context.Context, req *v1.ListReleasesReq) (res *v1.ListReleasesRes, err error)
}
