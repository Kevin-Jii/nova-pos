package main

import (
	"fmt"
	"os"

	"api-server/internal/bootstrap"
	_ "api-server/internal/packed"

	"github.com/gogf/gf/v2/os/gctx"

	"api-server/internal/cmd"
)

func main() {
	ctx := gctx.GetInitCtx()
	if err := bootstrap.InitConfig(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	if err := bootstrap.InitDatabaseConfig(); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	cmd.Main.Run(ctx)
}
