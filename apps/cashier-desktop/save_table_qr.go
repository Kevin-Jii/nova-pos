package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const tableQRSaveProgressEvent = "table-qr-save-progress"

// init 向 Wails 注册桌码保存进度事件及其数据类型，便于生成类型化前端绑定。
func init() {
	application.RegisterEvent[tableQRSaveProgress](tableQRSaveProgressEvent)
}

type tableQRSaveProgress struct {
	Percent int    `json:"percent"`
	Label   string `json:"label"`
}

// SaveTableQR 弹出保存对话框，把桌码 PNG 数据地址保存为本地图片文件。
func (a *App) SaveTableQR(filename, dataURL string) (string, error) {
	name := sanitizeQRFilename(filename)
	payload, err := decodePNGDataURL(dataURL)
	if err != nil {
		return "", err
	}
	a.emitQRProgress(8, "正在选择保存位置")
	directory := ""
	if home, homeErr := os.UserHomeDir(); homeErr == nil {
		downloads := filepath.Join(home, "Downloads")
		if info, statErr := os.Stat(downloads); statErr == nil && info.IsDir() {
			directory = downloads
		}
	}
	selected, err := application.Get().Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Title:                "保存桌码",
		Directory:            directory,
		Filename:             name,
		CanCreateDirectories: true,
		Filters: []application.FileFilter{{
			DisplayName: "PNG 图片 (*.png)",
			Pattern:     "*.png",
		}},
	}).PromptForSingleSelection()
	if err != nil {
		return "", fmt.Errorf("打开保存窗口失败：%w", err)
	}
	if strings.TrimSpace(selected) == "" {
		return "", nil
	}
	if !strings.EqualFold(filepath.Ext(selected), ".png") {
		selected += ".png"
	}
	a.emitQRProgress(28, "正在写入本地文件")
	file, err := os.OpenFile(selected, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return "", fmt.Errorf("创建文件失败：%w", err)
	}
	defer file.Close()
	const chunk = 4096
	written := 0
	for written < len(payload) {
		end := written + chunk
		if end > len(payload) {
			end = len(payload)
		}
		n, writeErr := file.Write(payload[written:end])
		if writeErr != nil {
			return "", fmt.Errorf("写入文件失败：%w", writeErr)
		}
		written += n
		percent := 28 + int(float64(written)/float64(len(payload))*62)
		a.emitQRProgress(percent, "正在写入本地文件")
	}
	if err = file.Sync(); err != nil {
		return "", fmt.Errorf("保存文件失败：%w", err)
	}
	info, err := os.Stat(selected)
	if err != nil || info.IsDir() || info.Size() != int64(len(payload)) {
		return "", fmt.Errorf("文件未能完整保存")
	}
	a.emitQRProgress(100, "保存完成")
	return selected, nil
}

// emitQRProgress 向界面发送桌码保存进度事件，进度会被限制在 0 到 100。
func (a *App) emitQRProgress(percent int, label string) {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	if app := application.Get(); app != nil {
		app.Event.Emit(tableQRSaveProgressEvent, tableQRSaveProgress{Percent: percent, Label: label})
	}
}

// sanitizeQRFilename 清理桌码文件名中的非法字符，并确保以 .png 结尾。
func sanitizeQRFilename(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "桌码.png"
	}
	replacer := strings.NewReplacer("/", "-", "\\", "-", ":", "-", "*", "-", "?", "-", "\"", "-", "<", "-", ">", "-", "|", "-")
	name = replacer.Replace(name)
	if !strings.EqualFold(filepath.Ext(name), ".png") {
		name += ".png"
	}
	return name
}

// decodePNGDataURL 解码 PNG 的 data URL，格式不正确时返回错误。
func decodePNGDataURL(value string) ([]byte, error) {
	value = strings.TrimSpace(value)
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(strings.ToLower(value), prefix) {
		return nil, fmt.Errorf("桌码图片格式不正确")
	}
	raw := value[len(prefix):]
	payload, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(payload) == 0 {
		return nil, fmt.Errorf("桌码图片无法读取")
	}
	return payload, nil
}
