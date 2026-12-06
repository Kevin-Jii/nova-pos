package bootstrap

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

const localEnvironmentFile = ".env"

// LoadLocalEnvironment 优先加载当前工作目录下的 .env，随后加载 .env.rustfs。
// 本地文件中的同名变量会覆盖进程环境变量；文件不存在时继续使用部署环境变量。
// RustFS 凭据单独放在 .env.rustfs（已加入 .gitignore），避免覆盖 .env 中已有的数据库等配置。
func LoadLocalEnvironment() error {
	if err := loadLocalEnvironment(localEnvironmentFile); err != nil {
		return err
	}
	return loadLocalEnvironment(".env.rustfs")
}

// loadLocalEnvironment 用指定路径的 .env 覆盖当前环境变量；文件不存在时忽略。
func loadLocalEnvironment(path string) error {
	if err := godotenv.Overload(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
