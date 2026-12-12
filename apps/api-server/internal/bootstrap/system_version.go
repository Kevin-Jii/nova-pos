package bootstrap

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"strings"
	"sync"
)

// SystemInfo 是服务版本与桌面端更新信息，经 /system/version 接口与
// SSE system_hello 事件下发：桌面端据 BootID 变化感知服务重启（提示重新登录），
// 据 DesktopLatestVersion 与本机版本比对提示在线更新。
type SystemInfo struct {
	BootID               string `json:"bootId"`
	ServerVersion        string `json:"serverVersion"`
	DesktopLatestVersion string `json:"desktopLatestVersion"`
	DesktopDownloadURL   string `json:"desktopDownloadUrl"`
	DesktopReleaseNotes  string `json:"desktopReleaseNotes"`
}

var (
	systemInfoOnce sync.Once
	systemInfo     SystemInfo
)

// LoadSystemInfo 读取版本配置（进程内只生成一次 BootID，重启即变化）。
// 发布桌面新版时在服务器 .env 更新 NOVA_DESKTOP_LATEST_VERSION 与
// NOVA_DESKTOP_DOWNLOAD_URL 并重启服务，桌面端订阅即收到更新提示。
func LoadSystemInfo() SystemInfo {
	systemInfoOnce.Do(func() {
		var buf [8]byte
		bootID := "boot"
		if _, err := rand.Read(buf[:]); err == nil {
			bootID = hex.EncodeToString(buf[:])
		}
		systemInfo = SystemInfo{
			BootID:               bootID,
			ServerVersion:        envOr("NOVA_SERVER_VERSION", "dev"),
			DesktopLatestVersion: strings.TrimSpace(os.Getenv("NOVA_DESKTOP_LATEST_VERSION")),
			DesktopDownloadURL:   strings.TrimSpace(os.Getenv("NOVA_DESKTOP_DOWNLOAD_URL")),
			DesktopReleaseNotes:  strings.TrimSpace(os.Getenv("NOVA_DESKTOP_RELEASE_NOTES")),
		}
	})
	return systemInfo
}

func envOr(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
