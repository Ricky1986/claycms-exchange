package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeEnvFile 在临时目录写一份 .env，返回它的路径。
func writeEnvFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("写测试用 .env 失败: %v", err)
	}
	return path
}

// clearEnv 注册测试结束后的变量恢复，并在当前测试内先清空它，
// 让 loadDotEnv 有机会写入（否则会被「已存在的环境变量优先」规则挡住）。
func clearEnv(t *testing.T, key string) {
	t.Helper()
	t.Setenv(key, "")
	os.Unsetenv(key)
}

func TestLoadDotEnvReadsValues(t *testing.T) {
	clearEnv(t, "CEX_DB_USER")
	clearEnv(t, "CEX_DB_PASS")

	path := writeEnvFile(t, `# 注释行

CEX_DB_USER=alice
CEX_DB_PASS="p@ss word"
这行没有等号
`)
	loadDotEnv(path)

	if got := os.Getenv("CEX_DB_USER"); got != "alice" {
		t.Errorf("CEX_DB_USER = %q，期望 alice", got)
	}
	if got := os.Getenv("CEX_DB_PASS"); got != "p@ss word" {
		t.Errorf("CEX_DB_PASS = %q，期望 p@ss word（两侧引号应被去掉）", got)
	}
}

func TestLoadDotEnvDoesNotOverrideExistingEnv(t *testing.T) {
	t.Setenv("CEX_DB_PASS", "from-environment")

	loadDotEnv(writeEnvFile(t, "CEX_DB_PASS=from-file\n"))

	if got := os.Getenv("CEX_DB_PASS"); got != "from-environment" {
		t.Errorf("CEX_DB_PASS = %q，期望 from-environment（环境变量优先于 .env）", got)
	}
}

// TestLoadUsesDotEnvInWorkingDirectory 覆盖真实启动路径：
// 切换到放有 .env 的目录后调用 Load，账号密码应进到配置与连接串里。
func TestLoadUsesDotEnvInWorkingDirectory(t *testing.T) {
	clearEnv(t, "CEX_DB_USER")
	clearEnv(t, "CEX_DB_PASS")
	clearEnv(t, "CEX_DB_NAME")

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("CEX_DB_USER=alice\nCEX_DB_PASS=secret\nCEX_DB_NAME=probe_db\n"), 0o600); err != nil {
		t.Fatalf("写测试用 .env 失败: %v", err)
	}

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("取当前目录失败: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("切换目录失败: %v", err)
	}
	defer os.Chdir(wd)

	cfg := Load()
	if cfg.DBUser != "alice" || cfg.DBPass != "secret" {
		t.Errorf("Load() 得到 %q/%q，期望 alice/secret", cfg.DBUser, cfg.DBPass)
	}
	if !strings.Contains(cfg.DSNWithDB(), "alice:secret@tcp(") {
		t.Errorf("连接串未带上账号密码: %s", cfg.DSNWithDB())
	}
	if !strings.Contains(cfg.DSNWithDB(), "/probe_db?") {
		t.Errorf("连接串未带上库名: %s", cfg.DSNWithDB())
	}
}
