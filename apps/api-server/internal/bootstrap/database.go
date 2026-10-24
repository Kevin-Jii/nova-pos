package bootstrap

import (
	"os"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
)

// InitDatabaseConfig lets deployments inject the same standard MySQL DSN used
// by migrations without checking credentials into a GoFrame configuration file.
// When unset, the active file or Apollo database configuration remains in use.
func InitDatabaseConfig() error {
	dsn := strings.TrimSpace(os.Getenv("NOVA_POS_DATABASE_DSN"))
	if dsn == "" {
		return nil
	}
	if strings.HasPrefix(strings.ToLower(dsn), "mysql:") {
		return gerror.New("NOVA_POS_DATABASE_DSN must use go-sql-driver/mysql format without the mysql: prefix")
	}
	gdb.SetConfigGroup(gdb.DefaultGroupName, gdb.ConfigGroup{{Link: "mysql:" + dsn}})
	return nil
}
