// env.go 从当前目录逐级向上查找并加载 .env，
// 让 dbsrv 和 server 在不同工作目录下运行时共用同一份配置。
package cloudsqlite

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

// LoadEnv 从当前目录开始逐级向上查找并加载 .env，
// 这样在 gorm-basics/、gorm-basics/server/ 等目录运行都能读到同一份配置
func LoadEnv() error {
	dir, err := os.Getwd()
	fmt.Println("dir => ", dir)
	if err != nil {
		return err
	}
	for {
		p := filepath.Join(dir, ".env")
		fmt.Println("p => ", p)
		if _, err := os.Stat(p); err == nil {
			return godotenv.Load(p)
		} else if !os.IsNotExist(err) {
			return err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil // 没找到 .env 时继续使用环境变量
		}
		dir = parent
	}
}
