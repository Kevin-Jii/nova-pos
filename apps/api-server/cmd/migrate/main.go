package main

import (
	"context"
	"fmt"
	"os"

	"api-server/internal/bootstrap"
	"api-server/internal/databaseconfig"
	"api-server/internal/migration"
)

// main 加载环境后按参数执行数据库迁移，默认命令为 up。
func main() {
	if err := bootstrap.LoadLocalEnvironment(); err != nil {
		fmt.Fprintf(os.Stderr, "加载本地 .env 失败：%v\n", err)
		os.Exit(1)
	}
	command := "up"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	ctx := context.Background()
	dsn, err := databaseconfig.DSNFromEnvironment()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	db, err := migration.Open(ctx, dsn)
	if err == nil {
		defer db.Close()
		err = migration.Run(ctx, db, command)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
