package service

import (
	"database/sql"

	"github.com/shopspring/decimal"

	"cex-go/internal/models"
)

// TickerData 24 小时行情。
type TickerData struct {
	Symbol      string         `json:"symbol"`
	Last        models.Decimal `json:"last"`
	High        models.Decimal `json:"high"`
	Low         models.Decimal `json:"low"`
	Volume      models.Decimal `json:"volume"`
	QuoteVolume models.Decimal `json:"quote_volume"`
	ChangePct   models.Decimal `json:"change_pct"`
}

// DepthLevel 订单簿一个价格档。
type DepthLevel struct {
	Price    models.Decimal `json:"price"`
	Quantity models.Decimal `json:"quantity"`
}

// DepthData 订单簿快照。
type DepthData struct {
	Symbol string       `json:"symbol"`
	Bids   []DepthLevel `json:"bids"`
	Asks   []DepthLevel `json:"asks"`
}

// Ticker 返回最新价与近 24h 统计；无成交时回落到参考价。
func (s *Service) Ticker(symbol string) (*TickerData, error) {
	sym, ok := s.Symbol(symbol)
	if !ok {
		return nil, ErrSymbolNotFound
	}
	ref := sym.ReferencePrice.Decimal
	last := ref

	var lastP decimal.Decimal
	err := s.db.QueryRow(`SELECT price FROM trades WHERE symbol=? ORDER BY id DESC LIMIT 1`, sym.Symbol).Scan(&lastP)
	if err == nil {
		last = lastP
	} else if err != sql.ErrNoRows {
		return nil, err
	}

	var cnt int64
	var minP, maxP, sumQ, sumPQ decimal.Decimal
	err = s.db.QueryRow(
		`SELECT COUNT(*), COALESCE(MIN(price),0), COALESCE(MAX(price),0), COALESCE(SUM(quantity),0), COALESCE(SUM(price*quantity),0)
		 FROM trades WHERE symbol=? AND created_at >= DATE_SUB(NOW(), INTERVAL 24 HOUR)`,
		sym.Symbol,
	).Scan(&cnt, &minP, &maxP, &sumQ, &sumPQ)
	if err != nil {
		return nil, err
	}

	high, low := last, last
	volume, quoteVolume := decimal.Zero, decimal.Zero
	if cnt > 0 {
		high, low = maxP, minP
		volume, quoteVolume = sumQ, sumPQ
	}

	change := decimal.Zero
	if ref.GreaterThan(decimal.Zero) {
		change = last.Sub(ref).Div(ref).Mul(decimal.NewFromInt(100))
	}

	return &TickerData{
		Symbol:      sym.Symbol,
		Last:        models.Dec(last),
		High:        models.Dec(high),
		Low:         models.Dec(low),
		Volume:      models.Dec(volume),
		QuoteVolume: models.Dec(quoteVolume),
		ChangePct:   models.Dec(change),
	}, nil
}

// Depth 返回按价格档聚合的真实订单簿（买价降序 / 卖价升序）。
func (s *Service) Depth(symbol string, limit int) (*DepthData, error) {
	sym, ok := s.Symbol(symbol)
	if !ok {
		return nil, ErrSymbolNotFound
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	bids, err := s.depthSide(sym.Symbol, models.SideBuy, limit)
	if err != nil {
		return nil, err
	}
	asks, err := s.depthSide(sym.Symbol, models.SideSell, limit)
	if err != nil {
		return nil, err
	}
	return &DepthData{Symbol: sym.Symbol, Bids: bids, Asks: asks}, nil
}

func (s *Service) depthSide(symbol, side string, limit int) ([]DepthLevel, error) {
	order := "DESC"
	if side == models.SideSell {
		order = "ASC"
	}
	rows, err := s.db.Query(
		`SELECT price, SUM(quantity - filled_quantity)
		 FROM orders
		 WHERE symbol=? AND side=? AND status IN ('open','partial')
		 GROUP BY price ORDER BY price `+order+` LIMIT ?`,
		symbol, side, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []DepthLevel{}
	for rows.Next() {
		var lv DepthLevel
		if err := rows.Scan(&lv.Price, &lv.Quantity); err != nil {
			return nil, err
		}
		out = append(out, lv)
	}
	return out, rows.Err()
}
