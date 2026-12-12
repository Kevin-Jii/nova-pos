package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// AppVersion 是桌面端版本号，发布时用 -ldflags "-X main.AppVersion=x.y.z" 注入。
var AppVersion = "0.1.0"

// SystemVersionDTO 是服务端下发的版本信息。
type SystemVersionDTO struct {
	BootID               string `json:"bootId"`
	ServerVersion        string `json:"serverVersion"`
	DesktopLatestVersion string `json:"desktopLatestVersion"`
	DesktopDownloadURL   string `json:"desktopDownloadUrl"`
	DesktopReleaseNotes  string `json:"desktopReleaseNotes"`
}

// UpdateCheckDTO 是桌面端更新检查结果。
type UpdateCheckDTO struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	HasUpdate      bool   `json:"hasUpdate"`
	DownloadURL    string `json:"downloadUrl"`
	ReleaseNotes   string `json:"releaseNotes"`
	ServerVersion  string `json:"serverVersion"`
}

// GetAppVersion 返回桌面端当前版本号。
func (c *CloudClient) GetAppVersion() string { return AppVersion }

// CheckForUpdate 向服务端查询桌面端最新版本并与本机比对。
func (c *CloudClient) CheckForUpdate(ctx context.Context) (UpdateCheckDTO, error) {
	var info SystemVersionDTO
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/system/version", nil, "", &info); err != nil {
		return UpdateCheckDTO{}, err
	}
	return UpdateCheckDTO{
		CurrentVersion: AppVersion,
		LatestVersion:  info.DesktopLatestVersion,
		HasUpdate:      compareVersions(info.DesktopLatestVersion, AppVersion) > 0 && info.DesktopDownloadURL != "",
		DownloadURL:    info.DesktopDownloadURL,
		ReleaseNotes:   info.DesktopReleaseNotes,
		ServerVersion:  info.ServerVersion,
	}, nil
}

// compareVersions 比较语义化版本（忽略 v 前缀与预发布后缀），a>b 返回 1。
func compareVersions(a, b string) int {
	parse := func(v string) []int {
		v = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(v), "v"))
		if idx := strings.IndexAny(v, "-+"); idx >= 0 {
			v = v[:idx]
		}
		parts := strings.Split(v, ".")
		nums := make([]int, len(parts))
		for i, part := range parts {
			nums[i], _ = strconv.Atoi(part)
		}
		return nums
	}
	left, right := parse(a), parse(b)
	for i := 0; i < len(left) || i < len(right); i++ {
		var l, r int
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			r = right[i]
		}
		if l != r {
			if l > r {
				return 1
			}
			return -1
		}
	}
	return 0
}

// DownloadUpdate 下载桌面端更新包到用户下载目录，返回保存路径。
// 只接受 HTTPS 地址（本机回环除外），文件名取 URL 路径末段。
func (c *CloudClient) DownloadUpdate(ctx context.Context, downloadURL string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(downloadURL))
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Hostname() != "127.0.0.1" && u.Hostname() != "localhost") {
		return "", fmt.Errorf("更新包地址无效")
	}
	name := filepath.Base(u.Path)
	if name == "" || name == "." || name == "/" {
		name = "nova-pos-update.pkg"
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, "Downloads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return "", err
	}
	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("下载更新包失败：%w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载更新包失败：服务器返回 %d", resp.StatusCode)
	}
	target := filepath.Join(dir, name)
	tmp := target + ".part"
	file, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(file, resp.Body); err != nil {
		file.Close()
		os.Remove(tmp)
		return "", fmt.Errorf("保存更新包失败：%w", err)
	}
	if err := file.Close(); err != nil {
		os.Remove(tmp)
		return "", err
	}
	if err := os.Rename(tmp, target); err != nil {
		return "", err
	}
	return target, nil
}
