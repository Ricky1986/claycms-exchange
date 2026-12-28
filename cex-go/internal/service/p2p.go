package service

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"cex-go/internal/models"
)

// P2P 广告列表默认与上限条数。
const (
	p2pAdLimitDefault = 20
	p2pAdLimitMax     = 50
)

// P2PFilters 是 P2P 广告列表的查询条件。
// Side 是「吃单方」的方向：buy 表示用户买入（广告由商家卖出），sell 反之。
type P2PFilters struct {
	Asset     string
	Side      string
	PayMethod string
	Amount    decimal.Decimal // 为零时不按金额筛选
	Limit     int
}

// ListP2PAds 返回可交易广告与当前在售币种。
//
// 可用量不落库：用广告总量减去尚未结束（pending/paid）的 P2P 订单占用量。
// 这样订单取消或超时后可用量自动恢复，不需要在多个入口回写广告表。
func (s *Service) ListP2PAds(f P2PFilters) ([]models.P2PAd, []string, error) {
	side := strings.ToLower(strings.TrimSpace(f.Side))
	if side == "" {
		side = models.SideBuy
	}
	if side != models.SideBuy && side != models.SideSell {
		return nil, nil, ErrInvalidOrder
	}
	asset := normalize(f.Asset)
	payMethod := strings.ToLower(strings.TrimSpace(f.PayMethod))
	if payMethod != "" && payMethod != models.PayAlipay && payMethod != models.PayWechat {
		return nil, nil, ErrInvalidOrder
	}
	limit := f.Limit
	if limit <= 0 {
		limit = p2pAdLimitDefault
	}
	if limit > p2pAdLimitMax {
		limit = p2pAdLimitMax
	}

	where := []string{"a.status=?", "a.fiat='CNY'"}
	args := []any{models.P2PAdStatusActive}
	if asset != "" {
		where = append(where, "a.asset=?")
		args = append(args, asset)
	}
	where = append(where, "a.side=?")
	args = append(args, side)
	if payMethod != "" {
		where = append(where, "FIND_IN_SET(?, a.pay_methods) > 0")
		args = append(args, payMethod)
	}
	if f.Amount.GreaterThan(decimal.Zero) {
		where = append(where, "a.min_amount <= ? AND a.max_amount >= ?")
		args = append(args, f.Amount, f.Amount)
	}

	// 买入看低价、卖出看高价：价格排序方向跟着吃单方向走。
	order := "ASC"
	if side == models.SideSell {
		order = "DESC"
	}

	query := `
SELECT a.id, a.user_id, a.asset, a.fiat, a.side, a.price, a.quantity,
       a.min_amount, a.max_amount, a.pay_methods,
       COALESCE(st.completed_orders, 0), COALESCE(st.completion_rate, 100), COALESCE(st.avg_release_minutes, 0),
       u.email, COALESCE(p.display_name, ''),
       a.quantity - COALESCE((
           SELECT SUM(o.quantity) FROM c2c_order_ads m
           JOIN c2c_orders o ON o.order_no = m.order_no
           WHERE m.ad_id = a.id AND o.status IN (?, ?)
       ), 0) AS available
FROM p2p_ads a
JOIN users u ON u.id = a.user_id
LEFT JOIN user_profiles p ON p.user_id = a.user_id
LEFT JOIN p2p_merchant_stats st ON st.user_id = a.user_id
WHERE ` + strings.Join(where, " AND ") + `
HAVING available > 0
ORDER BY a.price ` + order + `, a.id ASC
LIMIT ?`

	// 子查询占位符出现在 SELECT 里，参数顺序要先于 WHERE。
	args = append([]any{models.C2CStatusPending, models.C2CStatusPaid}, args...)
	args = append(args, limit)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	out := []models.P2PAd{}
	for rows.Next() {
		var (
			a           models.P2PAd
			userID      int64
			pays        string
			email       string
			displayName string
		)
		if err := rows.Scan(
			&a.ID, &userID, &a.Asset, &a.Fiat, &a.Side, &a.Price, &a.Quantity,
			&a.MinAmount, &a.MaxAmount, &pays,
			&a.Merchant.CompletedOrders, &a.Merchant.CompletionRate, &a.Merchant.AvgReleaseMinutes,
			&email, &displayName, &a.Available,
		); err != nil {
			return nil, nil, err
		}
		a.PayMethods = splitPayMethods(pays)
		a.Merchant.UserID = userID
		a.Merchant.DisplayName = p2pDisplayName(displayName, email)
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	assets, err := s.p2pAssets()
	if err != nil {
		return nil, nil, err
	}
	return out, assets, nil
}

// p2pAssets 返回当前有在售广告的币种，供前端渲染币种切换。
func (s *Service) p2pAssets() ([]string, error) {
	rows, err := s.db.Query(
		`SELECT DISTINCT asset FROM p2p_ads WHERE status=? ORDER BY asset`,
		models.P2PAdStatusActive)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []string{}
	for rows.Next() {
		var asset string
		if err := rows.Scan(&asset); err != nil {
			return nil, err
		}
		out = append(out, asset)
	}
	return out, rows.Err()
}

// CreateP2POrder 按广告价格创建一笔 C2C 订单。
//
// 广告提供价格与限额，客户端只传法币金额，币数量由服务端计算，
// 避免客户端改价。下单和额度校验在同一事务里，并对广告行加锁，
// 两个用户同时下单时不会把同一份额度卖两次。
func (s *Service) CreateP2POrder(userID, adID int64, amount decimal.Decimal, payMethod string) (*models.C2COrder, error) {
	if userID <= 0 || adID <= 0 {
		return nil, ErrP2PAdNotFound
	}
	payMethod = strings.ToLower(strings.TrimSpace(payMethod))
	if payMethod != models.PayAlipay && payMethod != models.PayWechat {
		return nil, ErrInvalidOrder
	}
	if amount.LessThanOrEqual(decimal.Zero) {
		return nil, ErrP2PAmountOutOfRange
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var (
		ad     models.P2PAd
		pays   string
		status string
	)
	err = tx.QueryRow(
		`SELECT id, user_id, asset, fiat, side, price, quantity, min_amount, max_amount, pay_methods, status
		 FROM p2p_ads WHERE id=? FOR UPDATE`, adID,
	).Scan(&ad.ID, &ad.Merchant.UserID, &ad.Asset, &ad.Fiat, &ad.Side, &ad.Price, &ad.Quantity,
		&ad.MinAmount, &ad.MaxAmount, &pays, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrP2PAdNotFound
	}
	if err != nil {
		return nil, err
	}
	if status != models.P2PAdStatusActive {
		return nil, ErrP2PAdNotFound
	}
	ad.PayMethods = splitPayMethods(pays)
	if ad.Merchant.UserID == userID {
		return nil, ErrP2PSelfTrade
	}
	if ad.Price.D().LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidOrder
	}

	amount = amount.Round(2) // 人民币最小单位是分
	if amount.LessThan(ad.MinAmount.D()) || amount.GreaterThan(ad.MaxAmount.D()) {
		return nil, ErrP2PAmountOutOfRange
	}
	if !hasPayMethod(ad.PayMethods, payMethod) {
		return nil, ErrP2PPayMethodUnsupported
	}

	// 已占用额度只算还没结束的订单，取消/超时后状态变化会自动释放。
	var reserved models.Decimal
	if err := tx.QueryRow(
		`SELECT COALESCE(SUM(o.quantity), 0)
		 FROM c2c_order_ads m JOIN c2c_orders o ON o.order_no = m.order_no
		 WHERE m.ad_id=? AND o.status IN (?, ?)`,
		adID, models.C2CStatusPending, models.C2CStatusPaid,
	).Scan(&reserved); err != nil {
		return nil, err
	}
	available := ad.Quantity.D().Sub(reserved.D())
	quantity := amount.DivRound(ad.Price.D(), 8)
	if quantity.LessThanOrEqual(decimal.Zero) {
		return nil, ErrP2PAmountOutOfRange
	}
	if quantity.GreaterThan(available) {
		return nil, ErrP2PInsufficientLiquidity
	}

	order := newC2COrder(userID, ad.Asset, ad.Side, ad.Price.D(), quantity, amount, payMethod)
	if err := insertC2COrderTx(tx, order, ad.Merchant.UserID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(
		`INSERT INTO c2c_order_ads (order_no, ad_id) VALUES (?, ?)`,
		order.OrderNo, ad.ID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	order.CreatedAt = time.Now()
	order.UpdatedAt = order.CreatedAt
	return order, nil
}

// splitPayMethods 把库里逗号分隔的支付方式拆成切片，空串返回空切片。
func splitPayMethods(s string) []string {
	out := []string{}
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func hasPayMethod(methods []string, want string) bool {
	for _, m := range methods {
		if m == want {
			return true
		}
	}
	return false
}

// p2pDisplayName 优先昵称，其次邮箱前缀。
func p2pDisplayName(name, email string) string {
	if name = strings.TrimSpace(name); name != "" {
		return name
	}
	if i := strings.IndexByte(email, '@'); i > 0 {
		return email[:i]
	}
	return email
}
