// Package config 从 .env 与环境变量读取后端配置，所有项均有默认值，便于本地直接启动。
package config

import (
	"os"
	"strconv"
)

// Config 汇总运行所需的全部配置。
type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPass     string
	DBName     string
	Port       string
	JWTSecret  string
	JWTTTLHour int
	SeedDemo   bool
	CORSOrigin string
	// UploadDir 是聊天图片的落盘目录，通过 /v1/c2c/uploads 静态暴露。
	UploadDir string
	// MaxUploadMB 是单张聊天图片的大小上限。
	MaxUploadMB int64
	// StaticDir 是前端构建产物目录（index.html 所在）。
	// 非空时由本进程同时托管前端，单镜像部署只需要这一个容器；为空则只提供 API。
	StaticDir string

	// OKX 闪兑（Convert）私有接口凭据。三项齐全时走真实 OKX 报价与成交，
	// 缺任意一项则自动降级为演示模式（公开行情报价 + 站内记账）。
	OKXAPIKey     string
	OKXSecretKey  string
	OKXPassphrase string
	// OKXBaseURL 允许指向本地 mock，便于联调与测试。
	OKXBaseURL string
	// OKXSimulated 为 true 时请求带 x-simulated-trading: 1（OKX 模拟盘）。
	OKXSimulated bool

	// Sumsub 实名认证。App token 与 Secret key 齐全时启用真实 WebSDK，
	// 缺任意一项则接口返回未配置，前端退回本机演示状态。
	SumsubAppToken  string
	SumsubSecretKey string
	// SumsubWebhookSecret 是 Dashboard 里创建 webhook 时设置的签名密钥。
	// 留空时回落到 Secret key（若 Dashboard 里填的是同一个值，就能直接验签）。
	SumsubWebhookSecret string
	// SumsubBaseURL 允许指向本地 mock，便于联调与测试。
	SumsubBaseURL string
	// SumsubLevelName 是 Verification level 名称，区分大小写。
	SumsubLevelName string
}

// SumsubEnabled 判断是否配置了完整的 Sumsub 凭据。
func (c *Config) SumsubEnabled() bool {
	return c.SumsubAppToken != "" && c.SumsubSecretKey != ""
}

// OKXEnabled 判断是否配置了完整的 OKX 私有接口凭据。
func (c *Config) OKXEnabled() bool {
	return c.OKXAPIKey != "" && c.OKXSecretKey != "" && c.OKXPassphrase != ""
}

// Load 读取配置并返回。取值顺序：先加载当前目录的 .env（不覆盖已存在的环境变量），
// 再逐项读环境变量，最后回落到下面写死的默认值。
func Load() *Config {
	// CEX_ENV_FILE 让配置目录和程序目录分开：Docker 里配置挂载在 /app/data。
	loadDotEnv(getenv("CEX_ENV_FILE", envFile))

	return &Config{
		DBHost:      getenv("CEX_DB_HOST", "localhost"),
		DBPort:      getenv("CEX_DB_PORT", "3306"),
		DBUser:      getenv("CEX_DB_USER", "root"),
		DBPass:      getenv("CEX_DB_PASS", ""),
		DBName:      getenv("CEX_DB_NAME", "cex"),
		Port:        getenv("CEX_PORT", "8080"),
		JWTSecret:   getenv("CEX_JWT_SECRET", "dev-secret-change-me-in-production"),
		JWTTTLHour:  getenvInt("CEX_JWT_TTL_HOURS", 24),
		SeedDemo:    getenvBool("CEX_SEED_DEMO", true),
		CORSOrigin:  getenv("CEX_CORS_ORIGIN", "*"),
		UploadDir:   getenv("CEX_UPLOAD_DIR", "./uploads"),
		MaxUploadMB: int64(getenvInt("CEX_MAX_UPLOAD_MB", 5)),
		StaticDir:   getenv("CEX_STATIC_DIR", ""),

		OKXAPIKey:     getenv("CEX_OKX_API_KEY", ""),
		OKXSecretKey:  getenv("CEX_OKX_SECRET_KEY", ""),
		OKXPassphrase: getenv("CEX_OKX_PASSPHRASE", ""),
		OKXBaseURL:    getenv("CEX_OKX_BASE_URL", "https://www.okx.com"),
		OKXSimulated:  getenvBool("CEX_OKX_SIMULATED", false),

		SumsubAppToken:      getenv("CEX_SUMSUB_APP_TOKEN", ""),
		SumsubSecretKey:     getenv("CEX_SUMSUB_SECRET_KEY", ""),
		SumsubWebhookSecret: getenv("CEX_SUMSUB_WEBHOOK_SECRET", ""),
		SumsubBaseURL:       getenv("CEX_SUMSUB_BASE_URL", "https://api.sumsub.com"),
		SumsubLevelName:     getenv("CEX_SUMSUB_LEVEL_NAME", "basic-kyc-level"),
	}
}

// DSN 返回 MySQL 连接串（不含数据库名）。
func (c *Config) DSN() string {
	return c.DBUser + ":" + c.DBPass + "@tcp(" + c.DBHost + ":" + c.DBPort + ")/?charset=utf8mb4&parseTime=True&loc=Local"
}

// DSNWithDB 返回带数据库名的连接串。
func (c *Config) DSNWithDB() string {
	return c.DBUser + ":" + c.DBPass + "@tcp(" + c.DBHost + ":" + c.DBPort + ")/" + c.DBName + "?charset=utf8mb4&parseTime=True&loc=Local"
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func getenvBool(key string, def bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return def
}
