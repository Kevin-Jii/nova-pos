package apprelease

import (
	"context"
	"fmt"
	"path"
	"strings"
	"time"

	"api-server/api/apprelease/v1"
	appMiddleware "api-server/internal/service/middleware"
	releaseService "api-server/internal/service/apprelease"
	"api-server/internal/service/notify"
	"api-server/internal/service/storage"

	"github.com/gogf/gf/v2/errors/gerror"
)

// ControllerV1 平台版本发布控制器：更新包存文件服务，发布后广播订阅通知。
type ControllerV1 struct {
	storage *storage.RustFSService
	hub     *notify.Hub
}

func NewV1(storageService *storage.RustFSService, hub *notify.Hub) *ControllerV1 {
	return &ControllerV1{storage: storageService, hub: hub}
}

func toReleaseRes(release *releaseService.Release) *v1.ReleaseRes {
	return &v1.ReleaseRes{
		ID:           release.ID,
		Version:      release.Version,
		ObjectName:   release.ObjectName,
		DownloadURL:  release.DownloadURL,
		FileName:     release.FileName,
		FileSize:     release.FileSize,
		ReleaseNotes: release.ReleaseNotes,
		CreatedBy:    release.CreatedBy,
		CreatedAt:    release.CreatedAt.Format(time.RFC3339),
	}
}

// PresignReleaseUpload 申请更新包直传文件服务的预签名地址。
func (c *ControllerV1) PresignReleaseUpload(ctx context.Context, req *v1.PresignReleaseUploadReq) (*v1.PresignReleaseUploadRes, error) {
	if c.storage == nil {
		return nil, gerror.New("文件服务未启用：请配置 RUSTFS_* 环境变量")
	}
	fileName := path.Base(strings.TrimSpace(req.FileName))
	objectName := fmt.Sprintf("releases/desktop/%s-%s", time.Now().Format("20060102150405"), fileName)
	uploadURL, err := c.storage.GetPresignedPutURL(objectName, time.Hour, "application/octet-stream")
	if err != nil {
		return nil, err
	}
	return &v1.PresignReleaseUploadRes{
		ObjectName: objectName,
		UploadURL:  uploadURL,
		PublicURL:  c.storage.GetPublicURL(objectName),
		ExpiresIn:  3600,
	}, nil
}

// CreateRelease 发布桌面新版本（版本号自动生成）并广播更新通知。
func (c *ControllerV1) CreateRelease(ctx context.Context, req *v1.CreateReleaseReq) (*v1.ReleaseRes, error) {
	createdBy := ""
	if claims, ok := appMiddleware.ClaimsFromContext(ctx); ok {
		createdBy = claims.UserID
	}
	release, err := releaseService.Create(ctx, req.ObjectName, req.DownloadURL, req.FileName, req.FileSize, req.ReleaseNotes, createdBy)
	if err != nil {
		return nil, err
	}
	// 广播给全部在线收银台：桥接收到后查最新版本并弹更新提示，无需重启服务。
	c.hub.PublishAll(notify.Event{Type: notify.EventAppRelease})
	return toReleaseRes(release), nil
}

// ListReleases 查询发布历史。
func (c *ControllerV1) ListReleases(ctx context.Context, req *v1.ListReleasesReq) (*v1.ListReleasesRes, error) {
	rows, err := releaseService.List(ctx, 50)
	if err != nil {
		return nil, err
	}
	items := make([]v1.ReleaseRes, 0, len(rows))
	for i := range rows {
		items = append(items, *toReleaseRes(&rows[i]))
	}
	return &v1.ListReleasesRes{Items: items}, nil
}
