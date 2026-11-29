package main

import (
	"fmt"
	"os"

	"api-server/internal/bootstrap"
	_ "api-server/internal/packed"

	"github.com/gogf/gf/v2/os/gctx"

	"api-server/internal/cmd"
)

// main 加载环境与数据库配置，确认远程库可用后启动 HTTP 服务。
func main() {
	ctx := gctx.GetInitCtx()
	if err := bootstrap.LoadLocalEnvironment(); err != nil {
		fmt.Fprintf(os.Stderr, "加载本地 .env 失败：%v\n", err)
		os.Exit(1)
	}
	if err := bootstrap.InitDatabaseConfig(); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	// 在开放 HTTP 端口前确认远程数据库可用，让部署故障在控制台中立即可见。
	if err := bootstrap.CheckDatabaseConnection(ctx, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	cmd.Main.Run(ctx)
}
