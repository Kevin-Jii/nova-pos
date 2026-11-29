package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

// main 启动收银台桌面应用窗口，并绑定应用生命周期与云端客户端。
func main() {
	// 创建应用实例。
	app := NewApp()

	// 使用以下选项创建应用。
	err := wails.Run(&options.App{
		Title:     "Nova POS 收银台",
		Width:     1280,
		Height:    800,
		MinWidth:  1024,
		MinHeight: 700,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("应用启动失败：", err.Error())
	}
}
