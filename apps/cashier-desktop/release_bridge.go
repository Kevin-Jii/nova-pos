package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// AppReleaseDTO 是一条桌面端发布记录。
type AppReleaseDTO struct {
	ID           string `json:"id"`
	Version      string `json:"version"`
	ObjectName   string `json:"objectName"`
	DownloadURL  string `json:"downloadUrl"`
	FileName     string `json:"fileName"`
	FileSize     int64  `json:"fileSize"`
	ReleaseNotes string `json:"releaseNotes"`
	CreatedBy    string `json:"createdBy"`
	CreatedAt    string `json:"createdAt"`
}

// ListAppReleases 查询桌面版本发布历史（平台超管）。
func (c *CloudClient) ListAppReleases(ctx context.Context) ([]AppReleaseDTO, error) {
	var result struct {
		Items []AppReleaseDTO `json:"items"`
	}
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/platform/app-releases", nil, "", &result); err != nil {
		return nil, err
	}
	if result.Items == nil {
		result.Items = []AppReleaseDTO{}
	}
	return result.Items, nil
}

// UploadDesktopRelease 选更新包文件、直传文件服务并发布新版本（平台超管）。
// 版本号由后端自动生成；releaseNotes 支持 Markdown。用户取消选文件时返回空版本。
func (a *App) UploadDesktopRelease(releaseNotes string) (AppReleaseDTO, error) {
	app := application.Get()
	if app == nil {
		return AppReleaseDTO{}, fmt.Errorf("应用未就绪")
	}
	filePath, err := app.Dialog.OpenFile().
		SetTitle("选择桌面端更新包").
		PromptForSingleSelection()
	if err != nil {
		return AppReleaseDTO{}, err
	}
	if strings.TrimSpace(filePath) == "" {
		return AppReleaseDTO{}, nil // 用户取消
	}
	return a.cloud.publishDesktopRelease(a.ctx, filePath, releaseNotes)
}

func (c *CloudClient) publishDesktopRelease(ctx context.Context, filePath, releaseNotes string) (AppReleaseDTO, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return AppReleaseDTO{}, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return AppReleaseDTO{}, err
	}
	fileName := filepath.Base(filePath)

	var presign struct {
		ObjectName string `json:"objectName"`
		UploadURL  string `json:"uploadUrl"`
		PublicURL  string `json:"publicUrl"`
	}
	if err := c.request(ctx, http.MethodPost, apiBasePath+"/platform/app-releases/presign",
		map[string]string{"fileName": fileName}, "", &presign); err != nil {
		return AppReleaseDTO{}, err
	}

	uploadCtx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(uploadCtx, http.MethodPut, presign.UploadURL, file)
	if err != nil {
		return AppReleaseDTO{}, err
	}
	req.ContentLength = info.Size()
	req.Header.Set("Content-Type", "application/octet-stream")
	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		return AppReleaseDTO{}, fmt.Errorf("上传更新包到文件服务失败：%w", err)
	}
	resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return AppReleaseDTO{}, fmt.Errorf("上传更新包到文件服务失败：服务器返回 %d", resp.StatusCode)
	}

	var release AppReleaseDTO
	err = c.request(ctx, http.MethodPost, apiBasePath+"/platform/app-releases", map[string]any{
		"objectName":   presign.ObjectName,
		"downloadUrl":  presign.PublicURL,
		"fileName":     fileName,
		"fileSize":     info.Size(),
		"releaseNotes": releaseNotes,
	}, "", &release)
	return release, err
}
