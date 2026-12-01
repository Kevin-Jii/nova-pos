package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

// main 启动收银台桌面应用窗口，并绑定应用生命周期与云端客户端。
func main() {
	desktopApp := NewApp()

	app := application.New(application.Options{
		Name:        "Nova POS 收银台",
		Description: "Nova POS 收银台",
		Services: []application.Service{
			application.NewService(desktopApp),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Nova POS 收银台",
		Width:            1280,
		Height:           800,
		MinWidth:         1024,
		MinHeight:        700,
		BackgroundColour: application.NewRGB(27, 38, 54),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal("应用启动失败：", err)
	}
}
