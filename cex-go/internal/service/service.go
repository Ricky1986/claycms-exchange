// Package service 包含交易对的目录、种子数据、行情与撮合引擎。
package service

import (
	"database/sql"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/shopspring/decimal"

	"cex-go/config"
	"cex-go/internal/models"
)

// Service 聚合业务能力：数据库句柄、交易对目录、撮合互斥锁与上游 HTTP 客户端。
type Service struct {
	db      *sql.DB
	symbols map[string]models.Symbol
	mu      sync.Mutex
	client  *http.Client
	// fxClient 汇率上游专用的短超时客户端：汇率失败要尽快退到本地快照，
	// 用共用的 10s 会让图表在上游黑洞时干等满 10 秒。
	fxClient *http.Client

	// okx 始终存在：演示模式也要用它的公开行情接口报价。
	okx *okxClient
	// okxEnabled 表示私有凭据齐全，闪兑走真实报价与成交。
	okxEnabled bool
	// sumsub 处理实名认证，凭据缺失时 Enabled 为 false，前端退回演示状态。
	sumsub        *sumsubClient
	sumsubEnabled bool
	// swapMu 保护 quote 内存表。报价只在单个进程内有效，重启后前端重新询价。
	swapMu     sync.Mutex
	swapQuotes map[string]*models.SwapQuote
	// tickerMu/tickers 缓存演示模式的 OKX 公开行情，避免连续输入时打爆上游。
	tickerMu sync.Mutex
	tickers  map[string]tickerEntry

	// usdCny 缓存一键买币报价用的 USD→CNY 汇率。上游不可达时回落到固定值，
	// 保证演示环境没有外网也能算出人民币价格。
	fxMu   sync.Mutex
	usdCny decimal.Decimal
	fxAt   time.Time
}

// New 构造 Service 并载入交易对目录。
func New(db *sql.DB, cfg *config.Config) (*Service, error) {
	s := &Service{
		db:         db,
		client:     &http.Client{Timeout: 10 * time.Second},
		fxClient:   &http.Client{Timeout: 3 * time.Second},
		swapQuotes: map[string]*models.SwapQuote{},
		tickers:    map[string]tickerEntry{},
	}
	if cfg == nil {
		cfg = &config.Config{OKXBaseURL: "https://www.okx.com", SumsubBaseURL: "https://api.sumsub.com", SumsubLevelName: "basic-kyc-level"}
	}
	s.okx = newOKXClient(cfg)
	s.okxEnabled = cfg.OKXEnabled()
	s.sumsub = newSumsubClient(cfg)
	s.sumsubEnabled = cfg.SumsubEnabled()
	if err := s.loadSymbols(); err != nil {
		return nil, err
	}
	return s, nil
}

// DB 暴露底层连接供只读查询使用。
func (s *Service) DB() *sql.DB { return s.db }

// Symbol 返回交易对目录项（规范化大写）。
func (s *Service) Symbol(sym string) (models.Symbol, bool) {
	v, ok := s.symbols[normalize(sym)]
	return v, ok
}

// 业务错误（handler 层据此映射 HTTP 状态码）。
var (
	ErrSymbolNotFound      = errors.New("交易对不存在")
	ErrAssetNotFound       = errors.New("币种不存在")
	ErrInsufficientBalance = errors.New("余额不足")
	ErrInvalidOrder        = errors.New("订单参数无效")
	ErrOrderNotFound       = errors.New("订单不存在")
	ErrOrderNotOpen        = errors.New("订单已不可撤单")

	ErrSwapAssetUnsupported = errors.New("该币种暂不支持闪兑")
	ErrSwapSameAsset        = errors.New("兑出与兑入币种不能相同")
	ErrSwapAmountInvalid    = errors.New("闪兑数量无效")
	ErrSwapQuoteNotFound    = errors.New("报价不存在或已失效，请重新询价")
	ErrSwapQuoteExpired     = errors.New("报价已过期，请重新询价")

	ErrP2PAdNotFound            = errors.New("广告不存在或已下架")
	ErrP2PSelfTrade             = errors.New("不能与自己发布的广告交易")
	ErrP2PAmountOutOfRange      = errors.New("金额超出广告限额")
	ErrP2PPayMethodUnsupported  = errors.New("广告不支持该支付方式")
	ErrP2PInsufficientLiquidity = errors.New("广告剩余额度不足")

	ErrFiatAmountInvalid        = errors.New("金额不在允许范围内")
	ErrFiatInsufficientBalance  = errors.New("可用余额不足")
	ErrFiatPayMethodUnsupported = errors.New("不支持的支付方式")
	ErrFiatAccountInvalid       = errors.New("收款账户信息不完整")

	ErrBuyQuantityInvalid    = errors.New("购买数量无效")
	ErrBuyChannelUnsupported = errors.New("不支持的支付渠道")
	ErrBuyChannelDisabled    = errors.New("该支付渠道当前不可用")
	ErrBuyAmountInvalid      = errors.New("购买金额无效")
)
