// Package migration 管理带版本的云端数据库结构迁移。
package migration

import (
	"context"
	"database/sql"
	"embed"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/pressly/goose/v3"
)

// Files 包含不可变且有序的 SQL 迁移。
//
//go:embed sql/*.sql
var Files embed.FS

// Open 验证连接并配置适用于迁移的 MySQL 句柄。
func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	if dsn == "" {
		return nil, fmt.Errorf("数据库 DSN 不能为空")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开数据库：%w", err)
	}
	if err = db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("连接数据库：%w", err)
	}
	return db, nil
}

// Run 对嵌入的迁移文件执行 goose 命令。
func Run(_ context.Context, db *sql.DB, command string) error {
	goose.SetBaseFS(Files)
	if err := goose.SetDialect("mysql"); err != nil {
		return fmt.Errorf("设置迁移方言：%w", err)
	}
	switch command {
	case "up":
		// 允许补跑乱序迁移：00033（桌码管理）编号小于先落地的 00034–00036（微信支付），
		// 数据库若已先应用了支付迁移，默认模式会以 missing migrations 拒绝补跑 00033。
		return goose.Up(db, "sql", goose.WithAllowMissing())
	case "down":
		return goose.Down(db, "sql")
	case "status":
		return goose.Status(db, "sql")
	default:
		return fmt.Errorf("不支持迁移命令 %q（请使用 up、down 或 status）", command)
	}
}
