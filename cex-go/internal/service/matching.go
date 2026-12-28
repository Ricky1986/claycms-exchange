package service

import (
	"database/sql"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"cex-go/internal/models"
)

// ---------- 撮合引擎 ----------
// 余额结算采用「事务 + SELECT ... FOR UPDATE」保证原子性；包级 mutex 串行化撮合入口，
// 避免并发死锁与双重占用。成交价取 maker 价（对侧挂单价），FIFO 优先。

type balKey struct {
	userID int64
	asset  string
}

type balance struct {
	available decimal.Decimal
	frozen    decimal.Decimal
}

// ledger 在事务内缓存并合并余额变更，最后一次性落库。
type ledger struct {
	tx    *sql.Tx
	rows  map[balKey]balance
	dirty map[balKey]bool
}

func newLedger(tx *sql.Tx) *ledger {
	return &ledger{tx: tx, rows: map[balKey]balance{}, dirty: map[balKey]bool{}}
}

func (l *ledger) load(userID int64, asset string) (balance, error) {
	k := balKey{userID, asset}
	if b, ok := l.rows[k]; ok {
		return b, nil
	}
	var b balance
	err := l.tx.QueryRow(
		`SELECT available, frozen FROM balances WHERE user_id=? AND asset=? FOR UPDATE`,
		userID, asset,
	).Scan(&b.available, &b.frozen)
	if err == sql.ErrNoRows {
		if _, err := l.tx.Exec(`INSERT INTO balances (user_id, asset, available, frozen) VALUES (?,?,0,0)`, userID, asset); err != nil {
			return balance{}, err
		}
		b = balance{}
		l.rows[k] = b
		return b, nil
	}
	if err != nil {
		return balance{}, err
	}
	l.rows[k] = b
	return b, nil
}

func (l *ledger) set(userID int64, asset string, b balance) {
	k := balKey{userID, asset}
	l.rows[k] = b
	l.dirty[k] = true
}

func (l *ledger) flush() error {
	for k := range l.dirty {
		b := l.rows[k]
		if _, err := l.tx.Exec(
			`UPDATE balances SET available=?, frozen=? WHERE user_id=? AND asset=?`,
			b.available, b.frozen, k.userID, k.asset,
		); err != nil {
			return err
		}
	}
	return nil
}

// PlaceOrder 下单并撮合，返回最终订单与本次产生的成交。
func (s *Service) PlaceOrder(userID int64, symbol, side, typ string, price, quantity decimal.Decimal) (*models.Order, []models.Trade, error) {
	sym, ok := s.Symbol(symbol)
	if !ok {
		return nil, nil, ErrSymbolNotFound
	}
	side = strings.ToLower(side)
	typ = strings.ToLower(typ)
	if side != models.SideBuy && side != models.SideSell {
		return nil, nil, ErrInvalidOrder
	}
	if typ != models.TypeLimit && typ != models.TypeMarket {
		return nil, nil, ErrInvalidOrder
	}
	if quantity.LessThanOrEqual(decimal.Zero) {
		return nil, nil, ErrInvalidOrder
	}
	if typ == models.TypeLimit && price.LessThanOrEqual(decimal.Zero) {
		return nil, nil, ErrInvalidOrder
	}
	if typ == models.TypeMarket {
		price = decimal.Zero
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()

	order := &models.Order{
		UserID:   userID,
		Symbol:   sym.Symbol,
		Side:     side,
		Type:     typ,
		Price:    models.Dec(price),
		Quantity: models.Dec(quantity),
	}
	res, err := tx.Exec(
		`INSERT INTO orders (user_id, symbol, side, type, price, quantity) VALUES (?,?,?,?,?,?)`,
		order.UserID, order.Symbol, order.Side, order.Type, order.Price, order.Quantity,
	)
	if err != nil {
		return nil, nil, err
	}
	if order.ID, err = res.LastInsertId(); err != nil {
		return nil, nil, err
	}
	order.CreatedAt = time.Now()
	order.UpdatedAt = order.CreatedAt

	trades, err := s.match(tx, order, sym.Base, sym.Quote)
	if err != nil {
		return nil, nil, err
	}

	if err := s.finalizeOrder(tx, order); err != nil {
		return nil, nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	return order, trades, nil
}

func (s *Service) match(tx *sql.Tx, order *models.Order, base, quote string) ([]models.Trade, error) {
	l := newLedger(tx)
	if err := s.reserve(l, order, base, quote); err != nil {
		return nil, err
	}

	var trades []models.Trade
	remaining := order.Quantity.Decimal

	for remaining.GreaterThan(decimal.Zero) {
		maker, err := s.bestOpenOrder(tx, order)
		if err != nil {
			return nil, err
		}
		if maker == nil {
			break
		}
		makerRem := maker.Quantity.Decimal.Sub(maker.FilledQuantity.Decimal)
		if makerRem.LessThanOrEqual(decimal.Zero) {
			break
		}

		tradePrice := maker.Price.Decimal
		tradeQty := decimal.Min(remaining, makerRem)

		// 市价买单按可用报价资金收窄数量。
		if order.Side == models.SideBuy && order.Type == models.TypeMarket {
			tb, err := l.load(order.UserID, quote)
			if err != nil {
				return nil, err
			}
			if affordable := tb.available.Div(tradePrice); affordable.LessThan(tradeQty) {
				tradeQty = affordable
			}
		}
		if tradeQty.LessThanOrEqual(decimal.Zero) {
			break
		}

		cost := tradePrice.Mul(tradeQty)

		// 结算 maker。
		if maker.Side == models.SideSell {
			mb, _ := l.load(maker.UserID, base)
			mb.frozen = mb.frozen.Sub(tradeQty)
			qb, _ := l.load(maker.UserID, quote)
			qb.available = qb.available.Add(cost)
			l.set(maker.UserID, base, mb)
			l.set(maker.UserID, quote, qb)
		} else {
			mb, _ := l.load(maker.UserID, quote)
			mb.frozen = mb.frozen.Sub(cost)
			bb, _ := l.load(maker.UserID, base)
			bb.available = bb.available.Add(tradeQty)
			l.set(maker.UserID, quote, mb)
			l.set(maker.UserID, base, bb)
		}

		// 结算 taker。
		if order.Side == models.SideBuy {
			if order.Type == models.TypeMarket {
				qb, _ := l.load(order.UserID, quote)
				qb.available = qb.available.Sub(cost)
				bb, _ := l.load(order.UserID, base)
				bb.available = bb.available.Add(tradeQty)
				l.set(order.UserID, quote, qb)
				l.set(order.UserID, base, bb)
			} else {
				// 限价买：冻结报价按挂单价释放，成交价与挂单价之差返还 available。
				reserved := order.Price.Decimal.Mul(tradeQty)
				qb, _ := l.load(order.UserID, quote)
				qb.frozen = qb.frozen.Sub(reserved)
				qb.available = qb.available.Add(reserved.Sub(cost))
				bb, _ := l.load(order.UserID, base)
				bb.available = bb.available.Add(tradeQty)
				l.set(order.UserID, quote, qb)
				l.set(order.UserID, base, bb)
			}
		} else {
			bb, _ := l.load(order.UserID, base)
			bb.frozen = bb.frozen.Sub(tradeQty)
			qb, _ := l.load(order.UserID, quote)
			qb.available = qb.available.Add(cost)
			l.set(order.UserID, base, bb)
			l.set(order.UserID, quote, qb)
		}

		// 更新 maker 订单。
		maker.FilledQuantity.Decimal = maker.FilledQuantity.Decimal.Add(tradeQty)
		if err := s.updateMakerOrder(tx, maker); err != nil {
			return nil, err
		}

		// 记录成交。
		trade := models.Trade{
			Symbol:   order.Symbol,
			Price:    models.Dec(tradePrice),
			Quantity: models.Dec(tradeQty),
		}
		if order.Side == models.SideBuy {
			trade.BuyOrderID, trade.SellOrderID = order.ID, maker.ID
			trade.BuyerID, trade.SellerID = order.UserID, maker.UserID
		} else {
			trade.BuyOrderID, trade.SellOrderID = maker.ID, order.ID
			trade.BuyerID, trade.SellerID = maker.UserID, order.UserID
		}
		res, err := tx.Exec(
			`INSERT INTO trades (symbol, price, quantity, buy_order_id, sell_order_id, buyer_id, seller_id) VALUES (?,?,?,?,?,?,?)`,
			trade.Symbol, trade.Price, trade.Quantity, trade.BuyOrderID, trade.SellOrderID, trade.BuyerID, trade.SellerID,
		)
		if err != nil {
			return nil, err
		}
		trade.ID, _ = res.LastInsertId()
		trade.CreatedAt = time.Now()
		trades = append(trades, trade)

		remaining = remaining.Sub(tradeQty)
		order.FilledQuantity.Decimal = order.FilledQuantity.Decimal.Add(tradeQty)
	}

	if err := l.flush(); err != nil {
		return nil, err
	}
	return trades, nil
}

// reserve 冻结 taker 资金：卖单冻结 base；限价买单冻结 quote；市价买单不预冻结。
func (s *Service) reserve(l *ledger, order *models.Order, base, quote string) error {
	if order.Side == models.SideSell {
		b, err := l.load(order.UserID, base)
		if err != nil {
			return err
		}
		if b.available.LessThan(order.Quantity.Decimal) {
			return ErrInsufficientBalance
		}
		b.available = b.available.Sub(order.Quantity.Decimal)
		b.frozen = b.frozen.Add(order.Quantity.Decimal)
		l.set(order.UserID, base, b)
		return nil
	}
	if order.Type == models.TypeMarket {
		return nil
	}
	required := order.Price.Decimal.Mul(order.Quantity.Decimal)
	b, err := l.load(order.UserID, quote)
	if err != nil {
		return err
	}
	if b.available.LessThan(required) {
		return ErrInsufficientBalance
	}
	b.available = b.available.Sub(required)
	b.frozen = b.frozen.Add(required)
	l.set(order.UserID, quote, b)
	return nil
}

// bestOpenOrder 返回可撮合的最优对侧挂单（锁定该行，排除自成交）。
func (s *Service) bestOpenOrder(tx *sql.Tx, order *models.Order) (*models.Order, error) {
	opposite := models.SideBuy
	if order.Side == models.SideBuy {
		opposite = models.SideSell
	}
	q := `SELECT id, user_id, symbol, side, type, price, quantity, filled_quantity, status, created_at, updated_at
	      FROM orders WHERE symbol=? AND side=? AND status IN ('open','partial')`
	args := []interface{}{order.Symbol, opposite}
	if order.Type == models.TypeLimit {
		if order.Side == models.SideBuy {
			q += ` AND price <= ?`
		} else {
			q += ` AND price >= ?`
		}
		args = append(args, order.Price)
	}
	if order.Side == models.SideBuy {
		q += ` ORDER BY price ASC, id ASC`
	} else {
		q += ` ORDER BY price DESC, id ASC`
	}
	q += ` LIMIT 1 FOR UPDATE`

	var m models.Order
	err := tx.QueryRow(q, args...).Scan(
		&m.ID, &m.UserID, &m.Symbol, &m.Side, &m.Type, &m.Price, &m.Quantity, &m.FilledQuantity, &m.Status, &m.CreatedAt, &m.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (s *Service) updateMakerOrder(tx *sql.Tx, m *models.Order) error {
	status := m.Status
	rem := m.Quantity.Decimal.Sub(m.FilledQuantity.Decimal)
	switch {
	case rem.LessThanOrEqual(decimal.Zero):
		status = models.StatusFilled
	case m.FilledQuantity.Decimal.GreaterThan(decimal.Zero):
		status = models.StatusPartial
	}
	_, err := tx.Exec(`UPDATE orders SET filled_quantity=?, status=? WHERE id=?`, m.FilledQuantity, status, m.ID)
	return err
}

// finalizeOrder 依据成交情况确定 taker 订单最终状态并落库。
func (s *Service) finalizeOrder(tx *sql.Tx, order *models.Order) error {
	filled := order.FilledQuantity.Decimal
	qty := order.Quantity.Decimal
	if order.Type == models.TypeMarket {
		// 市价单：未成交部分不挂单，整体成交则 filled，否则 canceled。
		if filled.GreaterThanOrEqual(qty) {
			order.Status = models.StatusFilled
		} else {
			order.Status = models.StatusCanceled
		}
	} else {
		switch {
		case filled.GreaterThanOrEqual(qty):
			order.Status = models.StatusFilled
		case filled.GreaterThan(decimal.Zero):
			order.Status = models.StatusPartial
		default:
			order.Status = models.StatusOpen
		}
	}
	_, err := tx.Exec(`UPDATE orders SET filled_quantity=?, status=? WHERE id=?`, order.FilledQuantity, order.Status, order.ID)
	return err
}

// CancelOrder 撤销本人未完成订单并解冻剩余资金。
func (s *Service) CancelOrder(userID, orderID int64) (*models.Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var o models.Order
	err = tx.QueryRow(
		`SELECT id, user_id, symbol, side, type, price, quantity, filled_quantity, status, created_at, updated_at
		 FROM orders WHERE id=? AND user_id=? FOR UPDATE`, orderID, userID,
	).Scan(&o.ID, &o.UserID, &o.Symbol, &o.Side, &o.Type, &o.Price, &o.Quantity, &o.FilledQuantity, &o.Status, &o.CreatedAt, &o.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrOrderNotFound
	}
	if err != nil {
		return nil, err
	}
	if o.Status != models.StatusOpen && o.Status != models.StatusPartial {
		return nil, ErrOrderNotOpen
	}

	sym, ok := s.Symbol(o.Symbol)
	if !ok {
		return nil, ErrSymbolNotFound
	}
	l := newLedger(tx)
	rem := o.Quantity.Decimal.Sub(o.FilledQuantity.Decimal)
	if o.Side == models.SideBuy {
		release := o.Price.Decimal.Mul(rem)
		b, err := l.load(o.UserID, sym.Quote)
		if err != nil {
			return nil, err
		}
		b.frozen = b.frozen.Sub(release)
		b.available = b.available.Add(release)
		l.set(o.UserID, sym.Quote, b)
	} else {
		b, err := l.load(o.UserID, sym.Base)
		if err != nil {
			return nil, err
		}
		b.frozen = b.frozen.Sub(rem)
		b.available = b.available.Add(rem)
		l.set(o.UserID, sym.Base, b)
	}
	if err := l.flush(); err != nil {
		return nil, err
	}

	o.Status = models.StatusCanceled
	if _, err := tx.Exec(`UPDATE orders SET status=? WHERE id=?`, o.Status, o.ID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &o, nil
}

// ---------- 查询 ----------

const orderCols = `id, user_id, symbol, side, type, price, quantity, filled_quantity, status, created_at, updated_at`

func (s *Service) scanOrder(row *sql.Row) (*models.Order, error) {
	var o models.Order
	err := row.Scan(&o.ID, &o.UserID, &o.Symbol, &o.Side, &o.Type, &o.Price, &o.Quantity, &o.FilledQuantity, &o.Status, &o.CreatedAt, &o.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// ListOpenOrders 返回用户未完成订单。
func (s *Service) ListOpenOrders(userID int64) ([]models.Order, error) {
	rows, err := s.db.Query(`SELECT `+orderCols+` FROM orders WHERE user_id=? AND status IN ('open','partial') ORDER BY id DESC LIMIT 200`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanOrders(rows)
}

// ListOrderHistory 返回用户历史订单（已成交/已撤单）。
func (s *Service) ListOrderHistory(userID int64) ([]models.Order, error) {
	rows, err := s.db.Query(`SELECT `+orderCols+` FROM orders WHERE user_id=? AND status IN ('filled','canceled') ORDER BY id DESC LIMIT 200`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanOrders(rows)
}

func scanOrders(rows *sql.Rows) ([]models.Order, error) {
	out := []models.Order{}
	for rows.Next() {
		var o models.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Symbol, &o.Side, &o.Type, &o.Price, &o.Quantity, &o.FilledQuantity, &o.Status, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// ListTrades 返回用户成交记录。
func (s *Service) ListTrades(userID int64) ([]models.Trade, error) {
	rows, err := s.db.Query(
		`SELECT id, symbol, price, quantity, buy_order_id, sell_order_id, buyer_id, seller_id, created_at
		 FROM trades WHERE buyer_id=? OR seller_id=? ORDER BY id DESC LIMIT 200`,
		userID, userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.Trade{}
	for rows.Next() {
		var t models.Trade
		if err := rows.Scan(&t.ID, &t.Symbol, &t.Price, &t.Quantity, &t.BuyOrderID, &t.SellOrderID, &t.BuyerID, &t.SellerID, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
