package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// TableQRBatchItem 是一张待批量保存的桌码（文件名 + PNG 数据地址）。
type TableQRBatchItem struct {
	Filename string `json:"filename"`
	DataURL  string `json:"dataUrl"`
}

// TableQRBatchResult 是批量保存结果：写入目录与成功数量。
type TableQRBatchResult struct {
	Directory string `json:"directory"`
	Count     int    `json:"count"`
}

// SaveTableQRBatch 弹出目录选择框，把多张桌码 PNG 一次写入所选目录（同名文件覆盖）。
func (a *App) SaveTableQRBatch(items []TableQRBatchItem) (TableQRBatchResult, error) {
	if len(items) == 0 {
		return TableQRBatchResult{}, fmt.Errorf("没有可保存的桌码")
	}
	directory := ""
	if home, homeErr := os.UserHomeDir(); homeErr == nil {
		downloads := filepath.Join(home, "Downloads")
		if info, statErr := os.Stat(downloads); statErr == nil && info.IsDir() {
			directory = downloads
		}
	}
	selected, err := application.Get().Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:                "选择桌码保存目录",
		Directory:            directory,
		CanChooseDirectories: true,
		CanChooseFiles:       false,
	}).PromptForSingleSelection()
	if err != nil {
		return TableQRBatchResult{}, fmt.Errorf("打开目录选择窗口失败：%w", err)
	}
	if strings.TrimSpace(selected) == "" {
		return TableQRBatchResult{}, nil
	}
	written := 0
	for index, item := range items {
		payload, decodeErr := decodePNGDataURL(item.DataURL)
		if decodeErr != nil {
			return TableQRBatchResult{}, decodeErr
		}
		target := filepath.Join(selected, sanitizeQRFilename(item.Filename))
		if writeErr := os.WriteFile(target, payload, 0o644); writeErr != nil {
			return TableQRBatchResult{}, fmt.Errorf("写入桌码文件失败：%w", writeErr)
		}
		written++
		a.emitQRProgress(int(float64(index+1)/float64(len(items))*100), "正在保存桌码")
	}
	return TableQRBatchResult{Directory: selected, Count: written}, nil
}
