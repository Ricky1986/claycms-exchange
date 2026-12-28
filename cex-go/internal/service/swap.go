package service

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log"
	mathrand "math/rand/v2"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"cex-go/internal/models"
)

// ---------- 闪兑（Convert） ----------
//
// 双模式：
//   实盘  配置了 CEX_OKX_API_KEY / SECRET / PASSPHRASE 时，报价与成交都走 OKX
//         /api/v5/asset/convert/*，站内余额同步记账。
//   演示  缺任意一项凭据时，用 OKX 公开行情接口算价，只动站内账本，不产生真实资金变动。
//
// 报价保存在进程内存里（带 TTL 与 user_id），前端拿 quote_id 成交。这样：
//   1. 不把 OKX 的 quoteId 暴露给浏览器；
//   2. 成交时能复核「谁、按什么价、兑多少」，不受客户端传参影响；
//   3. 同一份报价只能成交一次。

const (
	demoQuoteTTL = 30 * time.Second
	tickerTTL    = 10 * time.Second
)

var (
	ccyRe = regexp.MustCompile(`^[A-Z0-9]{2,16}$`)

	// 演示模式下这些稳定币直接按 1 USDT 计价，省一次上游请求。
	usdtPegged = map[string]bool{
		"USDT": true, "USDC": true, "DAI": true, "TUSD": true,
		"FDUSD": true, "PYUSD": true, "USDK": true,
	}

	maxSwapAmount = decimal.RequireFromString("1000000000000") // 1e12，防止明显异常的输入
)

type tickerEntry struct {
	price decimal.Decimal
	at    time.Time
}

// SwapMode 返回当前闪兑模式，供接口响应与页面提示使用。
func (s *Service) SwapMode() string {
	if s.okxEnabled {
		return models.SwapSourceOKX
	}
	return models.SwapSourceDemo
}

// SwapCurrencies 返回可选币种。实盘直接透传 OKX 列表；演示模式用站内交易对
// 推导出的集合（这些币都有 USDT 行情，能算出报价）。
func (s *Service) SwapCurrencies() ([]models.SwapCurrency, error) {
	if s.okxEnabled {
		return s.okx.currencies()
	}

	set := map[string]bool{"USDT": true, "USDC": true}
	for _, sym := range s.symbols {
		set[sym.Base] = true
		set[sym.Quote] = true
	}
	list := make([]string, 0, len(set))
	for ccy := range set {
		list = append(list, ccy)
	}
	sort.Strings(list)

	out := make([]models.SwapCurrency, 0, len(list))
	for _, ccy := range list {
		out = append(out, models.SwapCurrency{Ccy: ccy})
	}
	return out, nil
}

// CreateSwapQuote 生成一份闪兑报价。
// amount 用字符串传入，避免客户端浮点在 JSON 往返中丢精度。
func (s *Service) CreateSwapQuote(userID int64, from, to, amount string) (*models.SwapQuote, error) {
	from = strings.ToUpper(strings.TrimSpace(from))
	to = strings.ToUpper(strings.TrimSpace(to))

	if !ccyRe.MatchString(from) || !ccyRe.MatchString(to) {
		return nil, ErrSwapAssetUnsupported
	}
	if from == to {
		return nil, ErrSwapSameAsset
	}

	amt, err := decimal.NewFromString(strings.TrimSpace(amount))
	if err != nil || amt.LessThanOrEqual(decimal.Zero) || amt.GreaterThan(maxSwapAmount) {
		return nil, ErrSwapAmountInvalid
	}
	amt = amt.Round(8)
	if amt.IsZero() {
		return nil, ErrSwapAmountInvalid
	}

	q := &models.SwapQuote{
		ID:        newSwapQuoteID(),
		UserID:    userID,
		FromCcy:   from,
		ToCcy:     to,
		Source:    models.SwapSourceDemo,
		CreatedAt: time.Now(),
	}

	if s.okxEnabled {
		r, err := s.okx.estimate(from, to, amt)
		if err != nil {
			return nil, err
		}
		// 上游返回的币种顺序应与请求一致；不一致说明报价对不上，宁可报错。
		if !strings.EqualFold(r.BaseCcy, from) || !strings.EqualFold(r.QuoteCcy, to) {
			return nil, fmt.Errorf("OKX 报价币种不匹配：%s/%s", r.BaseCcy, r.QuoteCcy)
		}
		q.FromAmount = models.Dec(r.BaseSz)
		q.ToAmount = models.Dec(r.QuoteSz)
		q.Rate = models.Dec(r.CnvtPx)
		q.OKXQuoteID = r.QuoteID
		q.Source = models.SwapSourceOKX
		q.ExpiresAt = time.Now().Add(r.TTL)
	} else {
		rate, err := s.demoSwapRate(from, to)
		if err != nil {
			return nil, err
		}
		toAmt := amt.Mul(rate).Round(8)
		if toAmt.LessThanOrEqual(decimal.Zero) {
			return nil, ErrInvalidOrder
		}
		q.FromAmount = models.Dec(amt)
		q.ToAmount = models.Dec(toAmt)
		q.Rate = models.Dec(rate)
		q.ExpiresAt = time.Now().Add(demoQuoteTTL)
	}

	s.swapMu.Lock()
	s.pruneSwapQuotesLocked()
	s.swapQuotes[q.ID] = q
	s.swapMu.Unlock()

	return q, nil
}

// ExecuteSwap 按报价成交。实盘先冻结（扣减）卖出币，调用 OKX 成功后再入账买入币；
// OKX 失败则原路退回。演示模式在一个事务里完成扣减、入账与落库。
func (s *Service) ExecuteSwap(userID int64, quoteID string) (*models.SwapOrder, error) {
	quoteID = strings.TrimSpace(quoteID)
	if quoteID == "" {
		return nil, ErrSwapQuoteNotFound
	}

	s.swapMu.Lock()
	q := s.swapQuotes[quoteID]
	if q == nil || q.UserID != userID {
		s.swapMu.Unlock()
		return nil, ErrSwapQuoteNotFound
	}
	if q.Used {
		s.swapMu.Unlock()
		return nil, ErrSwapQuoteExpired
	}
	if time.Now().After(q.ExpiresAt) {
		delete(s.swapQuotes, quoteID)
		s.swapMu.Unlock()
		return nil, ErrSwapQuoteExpired
	}
	q.Used = true
	s.swapMu.Unlock()

	from := q.FromAmount.Decimal
	to := q.ToAmount.Decimal

	if !s.okxEnabled {
		order, err := s.executeDemoSwap(userID, q)
		if err != nil {
			return nil, err
		}
		return order, nil
	}

	// 1. 先扣站内余额（同一事务内加锁校验），避免「OKX 已成交、站内却扣不动」。
	if err := s.mutateSwapBalance(userID, func(tx *sql.Tx, l *ledger) error {
		b, err := l.load(userID, q.FromCcy)
		if err != nil {
			return err
		}
		if b.available.LessThan(from) {
			return ErrInsufficientBalance
		}
		b.available = b.available.Sub(from)
		l.set(userID, q.FromCcy, b)
		return nil
	}); err != nil {
		return nil, err
	}

	// 2. 调 OKX 成交。
	tr, err := s.okx.trade(q.OKXQuoteID, q.FromCcy, q.ToCcy, from)
	if err != nil {
		// 补偿：把刚才扣掉的卖出币退回。退回失败只能记日志，人工对账。
		if rerr := s.mutateSwapBalance(userID, func(tx *sql.Tx, l *ledger) error {
			b, err := l.load(userID, q.FromCcy)
			if err != nil {
				return err
			}
			b.available = b.available.Add(from)
			l.set(userID, q.FromCcy, b)
			return nil
		}); rerr != nil {
			log.Printf("闪兑补偿失败 user=%d quote=%s from=%s amount=%s: %v", userID, q.ID, q.FromCcy, from, rerr)
		}
		return nil, err
	}

	tradeID := tr.TradeID
	order := &models.SwapOrder{
		SwapNo:     newSwapOrderNo(),
		UserID:     userID,
		FromCcy:    q.FromCcy,
		ToCcy:      q.ToCcy,
		FromAmount: models.Dec(from),
		ToAmount:   models.Dec(to),
		Rate:       q.Rate,
		Source:     models.SwapSourceOKX,
		OKXTradeID: tradeID,
		Status:     models.SwapStatusFilled,
		CreatedAt:  time.Now(),
	}

	// 3. 入账买入币并记录成交。OKX 已经成交，这里失败也要尽量把到账落下去。
	if err := s.creditAndRecord(order); err != nil {
		log.Printf("闪兑入账失败（OKX 已成交，需人工核对）user=%d swap=%s trade=%s: %v", userID, order.SwapNo, tradeID, err)
		return nil, err
	}
	return order, nil
}

// executeDemoSwap 在一个事务里扣卖出币、加买入币、写成交记录。
func (s *Service) executeDemoSwap(userID int64, q *models.SwapQuote) (*models.SwapOrder, error) {
	order := &models.SwapOrder{
		SwapNo:     newSwapOrderNo(),
		UserID:     userID,
		FromCcy:    q.FromCcy,
		ToCcy:      q.ToCcy,
		FromAmount: q.FromAmount,
		ToAmount:   q.ToAmount,
		Rate:       q.Rate,
		Source:     models.SwapSourceDemo,
		Status:     models.SwapStatusFilled,
		CreatedAt:  time.Now(),
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	l := newLedger(tx)
	fb, err := l.load(userID, q.FromCcy)
	if err != nil {
		return nil, err
	}
	if fb.available.LessThan(q.FromAmount.Decimal) {
		return nil, ErrInsufficientBalance
	}
	fb.available = fb.available.Sub(q.FromAmount.Decimal)
	l.set(userID, q.FromCcy, fb)

	tb, err := l.load(userID, q.ToCcy)
	if err != nil {
		return nil, err
	}
	tb.available = tb.available.Add(q.ToAmount.Decimal)
	l.set(userID, q.ToCcy, tb)

	if err := l.flush(); err != nil {
		return nil, err
	}
	if err := insertSwapOrder(tx, order); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return order, nil
}

// creditAndRecord 给实盘成交入账：加买入币 + 写记录。
func (s *Service) creditAndRecord(order *models.SwapOrder) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	l := newLedger(tx)
	tb, err := l.load(order.UserID, order.ToCcy)
	if err != nil {
		return err
	}
	tb.available = tb.available.Add(order.ToAmount.Decimal)
	l.set(order.UserID, order.ToCcy, tb)
	if err := l.flush(); err != nil {
		return err
	}
	if err := insertSwapOrder(tx, order); err != nil {
		return err
	}
	return tx.Commit()
}

// mutateSwapBalance 在一个事务里改余额并提交。
func (s *Service) mutateSwapBalance(userID int64, fn func(*sql.Tx, *ledger) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	l := newLedger(tx)
	if err := fn(tx, l); err != nil {
		return err
	}
	if err := l.flush(); err != nil {
		return err
	}
	return tx.Commit()
}

func insertSwapOrder(tx *sql.Tx, o *models.SwapOrder) error {
	var tradeID any
	if o.OKXTradeID != "" {
		tradeID = o.OKXTradeID
	}
	res, err := tx.Exec(
		`INSERT INTO swap_orders (swap_no, user_id, from_ccy, to_ccy, from_amount, to_amount, rate, source, okx_trade_id, status)
		 VALUES (?,?,?,?,?,?,?,?,?,?)`,
		o.SwapNo, o.UserID, o.FromCcy, o.ToCcy, o.FromAmount, o.ToAmount,
		o.Rate, o.Source, tradeID, o.Status,
	)
	if err != nil {
		return err
	}
	o.ID, err = res.LastInsertId()
	return err
}

// ListSwapOrders 返回当前用户最近的闪兑记录。
func (s *Service) ListSwapOrders(userID int64) ([]models.SwapOrder, error) {
	rows, err := s.db.Query(
		`SELECT id, swap_no, user_id, from_ccy, to_ccy, from_amount, to_amount, rate, source, okx_trade_id, status, created_at
		 FROM swap_orders WHERE user_id = ? ORDER BY id DESC LIMIT 50`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.SwapOrder{}
	for rows.Next() {
		var o models.SwapOrder
		var tradeID sql.NullString
		if err := rows.Scan(&o.ID, &o.SwapNo, &o.UserID, &o.FromCcy, &o.ToCcy,
			&o.FromAmount, &o.ToAmount, &o.Rate, &o.Source, &tradeID, &o.Status, &o.CreatedAt); err != nil {
			return nil, err
		}
		if tradeID.Valid {
			o.OKXTradeID = tradeID.String
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// demoSwapRate 用 OKX 公开行情算「1 个 from 能换多少 to」。
func (s *Service) demoSwapRate(from, to string) (decimal.Decimal, error) {
	fp, err := s.usdtPrice(from)
	if err != nil {
		return decimal.Zero, ErrSwapAssetUnsupported
	}
	tp, err := s.usdtPrice(to)
	if err != nil {
		return decimal.Zero, ErrSwapAssetUnsupported
	}
	if tp.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, ErrSwapAssetUnsupported
	}
	return fp.Div(tp), nil
}

// usdtPrice 返回某币种的 USDT 价格：稳定币按 1，其他查 OKX 公开行情，
// 上游失败时回落到交易对目录里的参考价（与行情页的离线兜底一致）。
func (s *Service) usdtPrice(ccy string) (decimal.Decimal, error) {
	ccy = strings.ToUpper(ccy)
	if ccy == "USDT" {
		return decimal.NewFromInt(1), nil
	}
	if usdtPegged[ccy] {
		return decimal.NewFromInt(1), nil
	}

	s.tickerMu.Lock()
	if e, ok := s.tickers[ccy]; ok && time.Since(e.at) < tickerTTL {
		s.tickerMu.Unlock()
		return e.price, nil
	}
	s.tickerMu.Unlock()

	if s.okx != nil {
		if px, err := s.okx.publicTicker(ccy); err == nil && px.GreaterThan(decimal.Zero) {
			s.tickerMu.Lock()
			s.tickers[ccy] = tickerEntry{price: px, at: time.Now()}
			s.tickerMu.Unlock()
			return px, nil
		}
	}

	// 离线兜底：symbols 表里 <ccy>USDT 的参考价。
	if sym, ok := s.symbols[ccy+"USDT"]; ok && sym.ReferencePrice.Decimal.GreaterThan(decimal.Zero) {
		return sym.ReferencePrice.Decimal, nil
	}
	return decimal.Zero, ErrSwapAssetUnsupported
}

// pruneSwapQuotesLocked 清掉过期报价。调用方必须持有 swapMu。
func (s *Service) pruneSwapQuotesLocked() {
	now := time.Now()
	for id, q := range s.swapQuotes {
		if now.After(q.ExpiresAt) {
			delete(s.swapQuotes, id)
		}
	}
}

// newSwapQuoteID 生成不可猜测的报价 ID（16 字节随机数）。
func newSwapQuoteID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("q%d%d", time.Now().UnixNano(), time.Now().UnixMicro())
	}
	return "q" + hex.EncodeToString(b[:])
}

// newSwapOrderNo 生成闪兑单号：SW + 时间戳 + 4 位随机数。
func newSwapOrderNo() string {
	return fmt.Sprintf("SW%s%04d", time.Now().Format("20060102150405"), mathrand.IntN(10000))
}
