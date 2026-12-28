// 本文件实现一个极简的 .env 读取器：不引第三方依赖，
// 只做「把文件里的 KEY=VALUE 塞进进程环境变量」这一件事。
package config

import (
	"bufio"
	"bytes"
	"os"
	"strings"
)

// envFile 是默认读取的配置文件名，相对当前工作目录（即 cex-go/）。
// 可用环境变量 CEX_ENV_FILE 覆盖：Docker 单镜像部署时，配置目录是挂载进来的
// ./cex-go，路径为 /app/data/.env，而容器的工作目录是 /app。
const envFile = ".env"

// utf8BOM 是 UTF-8 文件开头的字节序标记。
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// loadDotEnv 读取 path 指向的 .env 并写入进程环境变量。
//
// 约定与常见工具（godotenv、docker compose）一致：
//   - 已存在的环境变量优先，文件里的值不覆盖它，
//     所以生产上照样能用真实环境变量压过 .env；
//   - 文件不存在、或某行没有 = 时直接跳过，不报错，调用方继续用默认值；
//   - 空行和 # 开头的行忽略；值两侧成对的引号会去掉。
func loadDotEnv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}

	// 记事本另存为 UTF-8 时会带 BOM，不剥掉会粘在第一个键名上。
	// 按行扫描（而非按换行符切分）顺带处理掉 Windows 的 CRLF。
	sc := bufio.NewScanner(bytes.NewReader(bytes.TrimPrefix(data, utf8BOM)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		_ = os.Setenv(key, unquote(strings.TrimSpace(value)))
	}
}

// unquote 去掉值两侧成对的单/双引号，便于写含空格的值。
func unquote(v string) string {
	if len(v) >= 2 {
		if (v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'') {
			return v[1 : len(v)-1]
		}
	}
	return v
}
