package bootstrap

import (
	"context"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"api-server/internal/databaseconfig"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// InitDatabaseConfig 根据 DB_* 环境变量设置 GoFrame 数据库连接，
// 避免把数据库凭据写入 GoFrame 配置文件。
func InitDatabaseConfig() error {
	dsn, err := databaseconfig.DSNFromEnvironment()
	if err != nil {
		return err
	}
	gdb.SetConfigGroup(gdb.DefaultGroupName, gdb.ConfigGroup{{Link: "mysql:" + dsn}})
	return nil
}

const databasePingTimeout = 5 * time.Second

var databaseDSNPattern = regexp.MustCompile(`[^\s:]+:[^\s@]+@(?:tcp|unix)\([^)]*\)(?:/[^\s]*)?`)

// CheckDatabaseConnection 在 HTTP 服务启动前验证当前配置的远程数据库是否可用。
// 失败信息会保留排障原因，但会先隐藏可能夹带在驱动错误中的完整 DSN。
func CheckDatabaseConnection(ctx context.Context, successOutput io.Writer) error {
	pingCtx, cancel := context.WithTimeout(ctx, databasePingTimeout)
	defer cancel()

	return checkDatabaseConnection(successOutput, func() error {
		return g.DB().Ctx(pingCtx).PingMaster()
	})
}

// checkDatabaseConnection 执行 ping，成功则向输出写入提示，失败则返回已脱敏的连接错误。
func checkDatabaseConnection(successOutput io.Writer, ping func() error) error {
	if err := ping(); err != nil {
		return gerror.Newf("远程数据库连接失败：%s", sanitizeDatabaseConnectionError(err))
	}
	_, _ = io.WriteString(successOutput, "远程数据库连接成功\n")
	return nil
}

// sanitizeDatabaseConnectionError 从数据库错误中去掉 DSN 和已配置密码，避免把认证信息打到控制台。
func sanitizeDatabaseConnectionError(err error) string {
	reason := strings.TrimSpace(err.Error())
	if reason == "" {
		return "未知错误"
	}

	// 部分驱动错误会回显完整 DSN；无论其来源如何，都不能把认证信息写入控制台。
	reason = databaseDSNPattern.ReplaceAllString(reason, "[数据库连接信息已隐藏]")
	if password := os.Getenv("DB_PASSWORD"); password != "" {
		reason = strings.ReplaceAll(reason, password, "[数据库密码已隐藏]")
	}
	return reason
}
