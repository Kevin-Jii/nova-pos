// Package migration owns versioned cloud database schema migrations.
package migration

import (
	"context"
	"database/sql"
	"embed"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/pressly/goose/v3"
)

// Files contains immutable, ordered SQL migrations.
//
//go:embed sql/*.sql
var Files embed.FS

// Open validates connectivity and configures a MySQL handle suitable for migrations.
func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	if dsn == "" {
		return nil, fmt.Errorf("NOVA_POS_DATABASE_DSN is required")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err = db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("connect database: %w", err)
	}
	return db, nil
}

// Run executes a goose command against the embedded migration files.
func Run(_ context.Context, db *sql.DB, command string) error {
	goose.SetBaseFS(Files)
	if err := goose.SetDialect("mysql"); err != nil {
		return fmt.Errorf("set migration dialect: %w", err)
	}
	switch command {
	case "up":
		return goose.Up(db, "sql")
	case "down":
		return goose.Down(db, "sql")
	case "status":
		return goose.Status(db, "sql")
	default:
		return fmt.Errorf("unsupported migration command %q (use up, down or status)", command)
	}
}
