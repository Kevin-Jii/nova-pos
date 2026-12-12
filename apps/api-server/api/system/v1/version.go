package v1

import "github.com/gogf/gf/v2/frame/g"

// VersionReq 查询服务版本与桌面端最新版本（公开接口，登录页也可查更新）。
type VersionReq struct {
	g.Meta `path:"/system/version" tags:"系统" method:"get" summary:"服务与桌面端版本信息"`
}

type VersionRes struct {
	BootID               string `json:"bootId"`
	ServerVersion        string `json:"serverVersion"`
	DesktopLatestVersion string `json:"desktopLatestVersion"`
	DesktopDownloadURL   string `json:"desktopDownloadUrl"`
	DesktopReleaseNotes  string `json:"desktopReleaseNotes"`
}
