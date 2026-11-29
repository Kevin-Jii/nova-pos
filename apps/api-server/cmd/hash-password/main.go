// hash-password 按 Nova POS 当前规则生成 bcrypt 密码哈希。
// 密码从标准输入读取，避免出现在命令行参数和 shell 历史中。
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"api-server/internal/service/identity"
)

// main 从标准输入读取密码并输出哈希；参数为 verify 时校验密码与哈希是否匹配。
func main() {
	reader := bufio.NewReader(os.Stdin)
	password, err := readLine(reader, "读取密码失败")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(password) < 10 || len(password) > 72 {
		fmt.Fprintln(os.Stderr, "密码长度必须在 10 到 72 字节之间")
		os.Exit(1)
	}
	if len(os.Args) == 2 && os.Args[1] == "verify" {
		hash, hashErr := readLine(reader, "读取密码哈希失败")
		if hashErr != nil {
			fmt.Fprintln(os.Stderr, hashErr)
			os.Exit(1)
		}
		if !identity.VerifyPassword(hash, password) {
			fmt.Fprintln(os.Stderr, "密码与哈希不匹配")
			os.Exit(1)
		}
		fmt.Println("密码与哈希匹配")
		return
	}
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "用法：hash-password [verify]")
		os.Exit(1)
	}
	hash, err := identity.HashPassword(password)
	if err != nil {
		fmt.Fprintln(os.Stderr, "生成密码哈希失败：", err)
		os.Exit(1)
	}
	fmt.Println(hash)
}

// readLine 从输入读取一行并去掉换行符，失败时带上给定说明。
func readLine(reader *bufio.Reader, message string) (string, error) {
	value, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("%s：%w", message, err)
	}
	return strings.TrimSuffix(strings.TrimSuffix(value, "\n"), "\r"), nil
}
