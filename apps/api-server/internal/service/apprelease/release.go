// Package apprelease 管理桌面端版本发布：更新包存文件服务（RustFS），
// 版本号后端自动生成（在最新版本上递增补丁号），说明支持 Markdown。
package apprelease

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"api-server/internal/bootstrap"

	"github.com/gogf/gf/v2/frame/g"
)

// Release 是一条桌面端发布记录。
type Release struct {
	ID           string    `json:"id"`
	Version      string    `json:"version"`
	ObjectName   string    `json:"objectName"`
	DownloadURL  string    `json:"downloadUrl"`
	FileName     string    `json:"fileName"`
	FileSize     int64     `json:"fileSize"`
	ReleaseNotes string    `json:"releaseNotes"`
	CreatedBy    string    `json:"createdBy"`
	CreatedAt    time.Time `json:"createdAt"`
}

const releaseColumns = "id, version, object_name AS objectName, download_url AS downloadUrl, file_name AS fileName, file_size AS fileSize, COALESCE(release_notes,'') AS releaseNotes, created_by AS createdBy, created_at AS createdAt"

// Latest 返回最新发布；无记录或表未迁移时返回 nil。
func Latest(ctx context.Context) (*Release, error) {
	var rows []Release
	err := g.DB().GetScan(ctx, &rows, "SELECT "+releaseColumns+" FROM app_releases ORDER BY created_at DESC, id DESC LIMIT 1")
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	return &rows[0], nil
}

// List 返回发布历史（最新在前）。
func List(ctx context.Context, limit int) ([]Release, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var rows []Release
	err := g.DB().GetScan(ctx, &rows, "SELECT "+releaseColumns+" FROM app_releases ORDER BY created_at DESC, id DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []Release{}
	}
	return rows, nil
}

// NextVersion 在最新版本上递增补丁号；无历史时从 0.1.1 开始
// （桌面端内置版本 0.1.0，首发必须更高才能触发更新提示）。
func NextVersion(latest string) string {
	parts := strings.Split(strings.TrimPrefix(strings.TrimSpace(latest), "v"), ".")
	nums := []int{0, 1, 0}
	for i := 0; i < len(parts) && i < 3; i++ {
		if value, err := strconv.Atoi(parts[i]); err == nil {
			nums[i] = value
		}
	}
	nums[2]++
	return fmt.Sprintf("%d.%d.%d", nums[0], nums[1], nums[2])
}

// Create 写入一条发布记录，版本号自动生成。
func Create(ctx context.Context, objectName, downloadURL, fileName string, fileSize int64, releaseNotes, createdBy string) (*Release, error) {
	latest, err := Latest(ctx)
	if err != nil {
		return nil, err
	}
	latestVersion := ""
	if latest != nil {
		latestVersion = latest.Version
	}
	var buf [13]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return nil, err
	}
	release := Release{
		ID:           strings.ToUpper(hex.EncodeToString(buf[:])),
		Version:      NextVersion(latestVersion),
		ObjectName:   objectName,
		DownloadURL:  downloadURL,
		FileName:     fileName,
		FileSize:     fileSize,
		ReleaseNotes: releaseNotes,
		CreatedBy:    createdBy,
		CreatedAt:    time.Now(),
	}
	_, err = g.DB().Exec(ctx,
		"INSERT INTO app_releases (id, version, object_name, download_url, file_name, file_size, release_notes, created_by) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		release.ID, release.Version, release.ObjectName, release.DownloadURL, release.FileName, release.FileSize, release.ReleaseNotes, release.CreatedBy)
	if err != nil {
		return nil, err
	}
	return &release, nil
}

// SystemInfo 合并环境配置与最新发布记录：有发布记录时以记录为准，
// 否则回退 .env 的 NOVA_DESKTOP_* 配置。表未迁移时不报错、只回退。
func SystemInfo(ctx context.Context) bootstrap.SystemInfo {
	info := bootstrap.LoadSystemInfo()
	latest, err := Latest(ctx)
	if err == nil && latest != nil {
		info.DesktopLatestVersion = latest.Version
		info.DesktopDownloadURL = latest.DownloadURL
		info.DesktopReleaseNotes = latest.ReleaseNotes
	}
	return info
}
