package bootstrap

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

const localEnvironmentFile = ".env"

// LoadLocalEnvironment 优先加载当前工作目录下的 .env。
// 本地文件中的同名变量会覆盖进程环境变量；文件不存在时继续使用部署环境变量。
func LoadLocalEnvironment() error {
	return loadLocalEnvironment(localEnvironmentFile)
}

// loadLocalEnvironment 用指定路径的 .env 覆盖当前环境变量；文件不存在时忽略。
func loadLocalEnvironment(path string) error {
	if err := godotenv.Overload(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
