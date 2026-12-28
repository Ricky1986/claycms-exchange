package service

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"

	"cex-go/config"
	"cex-go/internal/models"
)

// OKX v5 私有接口客户端。闪兑（Convert）只涉及三个调用：
// 币种列表、询价、成交。签名规则见
// https://www.okx.com/docs-v5/en/#overview-rest-authentication。
//
// 注意：请求体必须与签名时使用的字符串完全一致，所以先 Marshal 成 []byte，
// 签名和发送复用同一份字节，避免二次序列化顺序变化。

const (
	okxTimeLayout = "2006-01-02T15:04:05.000Z"
	okxMaxBody    = 1 << 20 // 1MB，上游响应正常远小于此
)

type okxClient struct {
	baseURL    string
	apiKey     string
	secretKey  string
	passphrase string
	simulated  bool
	http       *http.Client

	curMu    sync.Mutex
	curCache []models.SwapCurrency
	curAt    time.Time
}

func newOKXClient(cfg *config.Config) *okxClient {
	return &okxClient{
		baseURL:    strings.TrimRight(cfg.OKXBaseURL, "/"),
		apiKey:     cfg.OKXAPIKey,
		secretKey:  cfg.OKXSecretKey,
		passphrase: cfg.OKXPassphrase,
		simulated:  cfg.OKXSimulated,
		http:       &http.Client{Timeout: 10 * time.Second},
	}
}

// okxAPIError 表示 OKX 返回了非 0 的业务码（如 52911 RFQ 服务不可用）。
type okxAPIError struct {
	Code string
	Msg  string
}

func (e *okxAPIError) Error() string {
	return fmt.Sprintf("OKX 返回 %s：%s", e.Code, e.Msg)
}

type okxEnvelope struct {
	Code string          `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

// sign 计算 OK-ACCESS-SIGN：Base64(HMAC-SHA256(timestamp + METHOD + requestPath + body))。
func (c *okxClient) sign(timestamp, method, requestPath, body string) string {
	prehash := timestamp + strings.ToUpper(method) + requestPath + body
	mac := hmac.New(sha256.New, []byte(c.secretKey))
	mac.Write([]byte(prehash))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func (c *okxClient) do(method, path string, query url.Values, body any) (json.RawMessage, error) {
	requestPath := path
	if len(query) > 0 {
		requestPath += "?" + query.Encode()
	}

	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("编码 OKX 请求失败: %w", err)
		}
	}

	req, err := http.NewRequest(method, c.baseURL+requestPath, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("构造 OKX 请求失败: %w", err)
	}

	ts := time.Now().UTC().Format(okxTimeLayout)
	req.Header.Set("OK-ACCESS-KEY", c.apiKey)
	req.Header.Set("OK-ACCESS-SIGN", c.sign(ts, method, requestPath, string(payload)))
	req.Header.Set("OK-ACCESS-TIMESTAMP", ts)
	req.Header.Set("OK-ACCESS-PASSPHRASE", c.passphrase)
	req.Header.Set("Content-Type", "application/json")
	if c.simulated {
		req.Header.Set("x-simulated-trading", "1")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求 OKX 失败: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, okxMaxBody))
	if err != nil {
		return nil, fmt.Errorf("读取 OKX 响应失败: %w", err)
	}

	var env okxEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("解析 OKX 响应失败（HTTP %d）: %w", resp.StatusCode, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("OKX HTTP %d：%s", resp.StatusCode, strings.TrimSpace(env.Msg))
	}
	if env.Code != "0" {
		return nil, &okxAPIError{Code: env.Code, Msg: env.Msg}
	}
	return env.Data, nil
}

// ---------- 币种 ----------

// currencies 拉取 OKX 支持闪兑的币种，缓存 5 分钟（前端每次进页面都会问一次）。
func (c *okxClient) currencies() ([]models.SwapCurrency, error) {
	c.curMu.Lock()
	if len(c.curCache) > 0 && time.Since(c.curAt) < 5*time.Minute {
		out := append([]models.SwapCurrency(nil), c.curCache...)
		c.curMu.Unlock()
		return out, nil
	}
	c.curMu.Unlock()

	data, err := c.do(http.MethodGet, "/api/v5/asset/convert/currencies", nil, nil)
	if err != nil {
		return nil, err
	}
	var raw []struct {
		Ccy string `json:"ccy"`
		Min string `json:"min"`
		Max string `json:"max"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("解析 OKX 币种列表失败: %w", err)
	}

	out := make([]models.SwapCurrency, 0, len(raw))
	for _, v := range raw {
		ccy := strings.ToUpper(strings.TrimSpace(v.Ccy))
		if ccy == "" {
			continue
		}
		out = append(out, models.SwapCurrency{Ccy: ccy, Min: v.Min, Max: v.Max})
	}

	c.curMu.Lock()
	c.curCache = append([]models.SwapCurrency(nil), out...)
	c.curAt = time.Now()
	c.curMu.Unlock()
	return out, nil
}

// ---------- 询价 ----------

type okxQuoteResult struct {
	QuoteID  string
	BaseCcy  string
	QuoteCcy string
	BaseSz   decimal.Decimal
	QuoteSz  decimal.Decimal
	CnvtPx   decimal.Decimal
	TTL      time.Duration
}

// estimate 请求闪兑报价。side 固定 sell：baseCcy 是卖出的币，quoteCcy 是买入的币。
// from 与 to 的语义和我们前端的「从 A 兑到 B」一致。
func (c *okxClient) estimate(from, to string, amount decimal.Decimal) (*okxQuoteResult, error) {
	body := map[string]string{
		"baseCcy":  from,
		"quoteCcy": to,
		"side":     "sell",
		"rfqSz":    amount.String(),
		"rfqSzCcy": from,
	}
	data, err := c.do(http.MethodPost, "/api/v5/asset/convert/estimate-quote", nil, body)
	if err != nil {
		return nil, err
	}

	var rows []struct {
		QuoteID  string `json:"quoteId"`
		BaseCcy  string `json:"baseCcy"`
		QuoteCcy string `json:"quoteCcy"`
		BaseSz   string `json:"baseSz"`
		QuoteSz  string `json:"quoteSz"`
		CnvtPx   string `json:"cnvtPx"`
		TTLMs    string `json:"ttlMs"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, fmt.Errorf("解析 OKX 报价失败: %w", err)
	}
	if len(rows) == 0 || rows[0].QuoteID == "" {
		return nil, fmt.Errorf("OKX 未返回有效报价")
	}
	r := rows[0]

	baseSz, err := decimal.NewFromString(r.BaseSz)
	if err != nil || baseSz.LessThanOrEqual(decimal.Zero) {
		return nil, fmt.Errorf("OKX 报价的卖出数量无效: %q", r.BaseSz)
	}
	quoteSz, err := decimal.NewFromString(r.QuoteSz)
	if err != nil || quoteSz.LessThanOrEqual(decimal.Zero) {
		return nil, fmt.Errorf("OKX 报价的买入数量无效: %q", r.QuoteSz)
	}
	px, err := decimal.NewFromString(r.CnvtPx)
	if err != nil || px.LessThanOrEqual(decimal.Zero) {
		px = quoteSz.Div(baseSz)
	}

	ttl := 10 * time.Second
	if ms, err := decimal.NewFromString(r.TTLMs); err == nil && ms.GreaterThan(decimal.Zero) {
		ttl = time.Duration(ms.IntPart()) * time.Millisecond
	}
	// 给网络往返留一点余量，但不把过期时间拉得太长。
	if ttl < 3*time.Second {
		ttl = 3 * time.Second
	}

	return &okxQuoteResult{
		QuoteID:  r.QuoteID,
		BaseCcy:  strings.ToUpper(r.BaseCcy),
		QuoteCcy: strings.ToUpper(r.QuoteCcy),
		BaseSz:   baseSz,
		QuoteSz:  quoteSz,
		CnvtPx:   px,
		TTL:      ttl,
	}, nil
}

// ---------- 成交 ----------

type okxTradeResult struct {
	TradeID     string
	FillBaseSz  decimal.Decimal
	FillQuoteSz decimal.Decimal
	FillPx      decimal.Decimal
	State       string
}

func (c *okxClient) trade(quoteID, from, to string, amount decimal.Decimal) (*okxTradeResult, error) {
	body := map[string]string{
		"quoteId":  quoteID,
		"baseCcy":  from,
		"quoteCcy": to,
		"side":     "sell",
		"sz":       amount.String(),
		"szCcy":    from,
	}
	data, err := c.do(http.MethodPost, "/api/v5/asset/convert/trade", nil, body)
	if err != nil {
		return nil, err
	}

	var rows []struct {
		TradeID     string `json:"tradeId"`
		FillBaseSz  string `json:"fillBaseSz"`
		FillQuoteSz string `json:"fillQuoteSz"`
		FillPx      string `json:"fillPx"`
		State       string `json:"state"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, fmt.Errorf("解析 OKX 成交结果失败: %w", err)
	}
	if len(rows) == 0 || rows[0].TradeID == "" {
		return nil, fmt.Errorf("OKX 未返回成交结果")
	}
	r := rows[0]

	baseSz, _ := decimal.NewFromString(r.FillBaseSz)
	quoteSz, _ := decimal.NewFromString(r.FillQuoteSz)
	px, _ := decimal.NewFromString(r.FillPx)
	if baseSz.IsZero() {
		baseSz = amount
	}
	if px.IsZero() && !quoteSz.IsZero() {
		px = quoteSz.Div(baseSz)
	}

	return &okxTradeResult{
		TradeID:     r.TradeID,
		FillBaseSz:  baseSz,
		FillQuoteSz: quoteSz,
		FillPx:      px,
		State:       r.State,
	}, nil
}

// ---------- 公开行情（演示模式报价） ----------

// publicTicker 读取 OKX 现货最新成交价（无需鉴权）。
func (c *okxClient) publicTicker(ccy string) (decimal.Decimal, error) {
	q := url.Values{}
	q.Set("instId", ccy+"-USDT")

	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/v5/market/ticker?"+q.Encode(), nil)
	if err != nil {
		return decimal.Zero, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return decimal.Zero, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, okxMaxBody))
	if err != nil {
		return decimal.Zero, err
	}
	var env okxEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return decimal.Zero, err
	}
	if env.Code != "0" {
		return decimal.Zero, &okxAPIError{Code: env.Code, Msg: env.Msg}
	}
	var rows []struct {
		Last string `json:"last"`
	}
	if err := json.Unmarshal(env.Data, &rows); err != nil || len(rows) == 0 {
		return decimal.Zero, fmt.Errorf("OKX 行情无数据: %s-USDT", ccy)
	}
	px, err := decimal.NewFromString(rows[0].Last)
	if err != nil || px.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, fmt.Errorf("OKX 行情价格无效: %s-USDT", ccy)
	}
	return px, nil
}
