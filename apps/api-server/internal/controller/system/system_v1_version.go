package system

import (
	"context"

	"api-server/api/system/v1"
	releaseService "api-server/internal/service/apprelease"
)

// Version 返回服务版本、启动标识与桌面端最新版本信息。
func (c *ControllerV1) Version(ctx context.Context, req *v1.VersionReq) (*v1.VersionRes, error) {
	info := releaseService.SystemInfo(ctx)
	return &v1.VersionRes{
		BootID:               info.BootID,
		ServerVersion:        info.ServerVersion,
		DesktopLatestVersion: info.DesktopLatestVersion,
		DesktopDownloadURL:   info.DesktopDownloadURL,
		DesktopReleaseNotes:  info.DesktopReleaseNotes,
	}, nil
}
