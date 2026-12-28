package service

import (
	"strings"

	"github.com/shopspring/decimal"

	"cex-go/internal/models"
)

// seedSymbols 写入交易对目录（参考价与前端离线参考价一致）。
var seedSymbols = []models.Symbol{
	{Symbol: "BTCUSDT", Base: "BTC", Quote: "USDT", ReferencePrice: models.Dec(decimal.RequireFromString("79828.01")), PricePrecision: 2, QuantityPrecision: 8},
	{Symbol: "ETHUSDT", Base: "ETH", Quote: "USDT", ReferencePrice: models.Dec(decimal.RequireFromString("2507.81")), PricePrecision: 2, QuantityPrecision: 8},
	{Symbol: "SOLUSDT", Base: "SOL", Quote: "USDT", ReferencePrice: models.Dec(decimal.RequireFromString("105.55")), PricePrecision: 2, QuantityPrecision: 8},
	{Symbol: "BNBUSDT", Base: "BNB", Quote: "USDT", ReferencePrice: models.Dec(decimal.RequireFromString("748.34")), PricePrecision: 2, QuantityPrecision: 8},
	{Symbol: "XRPUSDT", Base: "XRP", Quote: "USDT", ReferencePrice: models.Dec(decimal.RequireFromString("1.4126")), PricePrecision: 4, QuantityPrecision: 8},
	{Symbol: "ADAUSDT", Base: "ADA", Quote: "USDT", ReferencePrice: models.Dec(decimal.RequireFromString("0.34")), PricePrecision: 4, QuantityPrecision: 8},
	{Symbol: "DOGEUSDT", Base: "DOGE", Quote: "USDT", ReferencePrice: models.Dec(decimal.RequireFromString("0.10")), PricePrecision: 5, QuantityPrecision: 8},
	{Symbol: "AVAXUSDT", Base: "AVAX", Quote: "USDT", ReferencePrice: models.Dec(decimal.RequireFromString("21.00")), PricePrecision: 2, QuantityPrecision: 8},
	{Symbol: "DOTUSDT", Base: "DOT", Quote: "USDT", ReferencePrice: models.Dec(decimal.RequireFromString("4.20")), PricePrecision: 3, QuantityPrecision: 8},
	{Symbol: "LINKUSDT", Base: "LINK", Quote: "USDT", ReferencePrice: models.Dec(decimal.RequireFromString("11.00")), PricePrecision: 3, QuantityPrecision: 8},
	{Symbol: "TONUSDT", Base: "TON", Quote: "USDT", ReferencePrice: models.Dec(decimal.RequireFromString("5.50")), PricePrecision: 3, QuantityPrecision: 8},
	{Symbol: "MATICUSDT", Base: "MATIC", Quote: "USDT", ReferencePrice: models.Dec(decimal.RequireFromString("0.42")), PricePrecision: 4, QuantityPrecision: 8},
	{Symbol: "LTCUSDT", Base: "LTC", Quote: "USDT", ReferencePrice: models.Dec(decimal.RequireFromString("65.00")), PricePrecision: 2, QuantityPrecision: 8},
	{Symbol: "UNIUSDT", Base: "UNI", Quote: "USDT", ReferencePrice: models.Dec(decimal.RequireFromString("7.50")), PricePrecision: 3, QuantityPrecision: 8},
	{Symbol: "ATOMUSDT", Base: "ATOM", Quote: "USDT", ReferencePrice: models.Dec(decimal.RequireFromString("4.50")), PricePrecision: 3, QuantityPrecision: 8},
	{Symbol: "SHIBUSDT", Base: "SHIB", Quote: "USDT", ReferencePrice: models.Dec(decimal.RequireFromString("0.000014")), PricePrecision: 9, QuantityPrecision: 2},
	{Symbol: "NEARUSDT", Base: "NEAR", Quote: "USDT", ReferencePrice: models.Dec(decimal.RequireFromString("3.20")), PricePrecision: 3, QuantityPrecision: 8},
}

func normalize(sym string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(sym), "/", ""))
}

// loadSymbols 从数据库读入交易对目录；空表则用内置种子填充。
func (s *Service) loadSymbols() error {
	s.symbols = make(map[string]models.Symbol)

	rows, err := s.db.Query(`SELECT symbol, base, quote, reference_price, price_precision, quantity_precision FROM symbols`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var v models.Symbol
		if err := rows.Scan(&v.Symbol, &v.Base, &v.Quote, &v.ReferencePrice, &v.PricePrecision, &v.QuantityPrecision); err != nil {
			return err
		}
		s.symbols[v.Symbol] = v
	}
	if err := rows.Err(); err != nil {
		return err
	}

	// 空表则写入内置种子。
	if len(s.symbols) == 0 {
		if err := s.insertSymbols(seedSymbols); err != nil {
			return err
		}
		for _, v := range seedSymbols {
			s.symbols[v.Symbol] = v
		}
	}
	return nil
}

func (s *Service) insertSymbols(list []models.Symbol) error {
	for _, v := range list {
		if _, err := s.db.Exec(
			`INSERT IGNORE INTO symbols (symbol, base, quote, reference_price, price_precision, quantity_precision) VALUES (?,?,?,?,?,?)`,
			v.Symbol, v.Base, v.Quote, v.ReferencePrice, v.PricePrecision, v.QuantityPrecision,
		); err != nil {
			return err
		}
	}
	return nil
}

// SeedDemoUser 创建演示用户并预置余额（幂等）。
func (s *Service) SeedDemoUser(email, password string) error {
	// 密码哈希由调用方（auth.Manager）生成后传入，此处仅负责落库。
	if _, err := s.db.Exec(
		`INSERT IGNORE INTO users (email, password_hash) VALUES (?, ?)`, email, password,
	); err != nil {
		return err
	}

	var userID int64
	if err := s.db.QueryRow(`SELECT id FROM users WHERE email = ?`, email).Scan(&userID); err != nil {
		return err
	}

	// 聊天窗与订单页要显示昵称；users 表没有这一列，写进 user_profiles。
	// INSERT IGNORE：已有昵称时不要被每次启动的种子数据覆盖。
	if _, err := s.db.Exec(
		`INSERT IGNORE INTO user_profiles (user_id, display_name) VALUES (?, ?)`, userID, "演示用户",
	); err != nil {
		return err
	}

	demoBalances := map[string]string{
		"USDT": "100000",
		"BTC":  "2",
		"ETH":  "50",
		"SOL":  "100",
		"BNB":  "100",
	}
	return s.setBalances(userID, demoBalances)
}

// SeedDemoCounterparty 创建演示对手方账号（幂等）。
// 它是 C2C 聊天里「对面那个人」：订单创建时自动把对手方角色挂到它上面。
// 展示名沿用买币页过去那份演示收款人档案，界面上不会突然换人。
func (s *Service) SeedDemoCounterparty(email, passwordHash, displayName string) error {
	if _, err := s.db.Exec(
		`INSERT IGNORE INTO users (email, password_hash) VALUES (?, ?)`, email, passwordHash,
	); err != nil {
		return err
	}

	var userID int64
	if err := s.db.QueryRow(`SELECT id FROM users WHERE email = ?`, email).Scan(&userID); err != nil {
		return err
	}

	if _, err := s.db.Exec(
		`INSERT IGNORE INTO user_profiles (user_id, display_name) VALUES (?, ?)`, userID, displayName,
	); err != nil {
		return err
	}

	return s.GrantStarterBalances(userID)
}

// GrantStarterBalances 为新注册用户发放演示起始余额（便于立即联调）。
func (s *Service) GrantStarterBalances(userID int64) error {
	return s.setBalances(userID, map[string]string{
		"USDT": "10000",
		"BTC":  "1",
		"ETH":  "10",
	})
}

func (s *Service) setBalances(userID int64, balances map[string]string) error {
	for asset, amount := range balances {
		if _, err := s.db.Exec(
			`INSERT IGNORE INTO balances (user_id, asset, available, frozen) VALUES (?, ?, ?, 0)`,
			userID, asset, amount,
		); err != nil {
			return err
		}
	}
	return nil
}

// ---------- P2P 演示市场 ----------

type seedP2PMerchant struct {
	Email             string
	Name              string
	CompletedOrders   int
	CompletionRate    string
	AvgReleaseMinutes int
}

type seedP2PAd struct {
	Merchant   int // seedP2PMerchants 下标
	Asset      string
	Side       string // 吃单方方向：buy 表示用户买入
	Price      string // CNY / 币
	Quantity   string // 广告总量（币）
	MinAmount  string // CNY
	MaxAmount  string // CNY
	PayMethods string
}

var seedP2PMerchants = []seedP2PMerchant{
	{Email: "p2p-haitun@example.com", Name: "海豚数科", CompletedOrders: 2381, CompletionRate: "99.6", AvgReleaseMinutes: 8},
	{Email: "p2p-xinghe@example.com", Name: "星河兑换", CompletedOrders: 1152, CompletionRate: "99.2", AvgReleaseMinutes: 12},
	{Email: "p2p-jinsha@example.com", Name: "金沙商行", CompletedOrders: 486, CompletionRate: "98.7", AvgReleaseMinutes: 20},
}

// seedP2PAds 是首次启动写入的演示广告。价格与买币页的 CNY 参考价同一量级。
// 只用于演示，不承诺可成交额度，也不会产生真实资金流动。
var seedP2PAds = []seedP2PAd{
	{Merchant: 0, Asset: "BTC", Side: "buy", Price: "568000", Quantity: "1.5", MinAmount: "500", MaxAmount: "100000", PayMethods: "alipay,wechat"},
	{Merchant: 1, Asset: "BTC", Side: "buy", Price: "566500", Quantity: "0.8", MinAmount: "1000", MaxAmount: "50000", PayMethods: "wechat"},
	{Merchant: 2, Asset: "BTC", Side: "buy", Price: "565800", Quantity: "0.35", MinAmount: "200", MaxAmount: "20000", PayMethods: "alipay"},
	{Merchant: 0, Asset: "ETH", Side: "buy", Price: "17800", Quantity: "20", MinAmount: "300", MaxAmount: "80000", PayMethods: "alipay,wechat"},
	{Merchant: 1, Asset: "ETH", Side: "buy", Price: "17750", Quantity: "12", MinAmount: "500", MaxAmount: "30000", PayMethods: "wechat"},
	{Merchant: 0, Asset: "USDT", Side: "buy", Price: "7.25", Quantity: "50000", MinAmount: "100", MaxAmount: "50000", PayMethods: "alipay,wechat"},
	{Merchant: 2, Asset: "USDT", Side: "buy", Price: "7.23", Quantity: "20000", MinAmount: "200", MaxAmount: "20000", PayMethods: "alipay"},
	{Merchant: 1, Asset: "SOL", Side: "buy", Price: "750", Quantity: "300", MinAmount: "300", MaxAmount: "60000", PayMethods: "wechat"},
	{Merchant: 0, Asset: "BTC", Side: "sell", Price: "563000", Quantity: "0.6", MinAmount: "500", MaxAmount: "40000", PayMethods: "alipay"},
	{Merchant: 2, Asset: "ETH", Side: "sell", Price: "17600", Quantity: "10", MinAmount: "300", MaxAmount: "30000", PayMethods: "wechat"},
	{Merchant: 1, Asset: "USDT", Side: "sell", Price: "7.20", Quantity: "30000", MinAmount: "100", MaxAmount: "30000", PayMethods: "alipay,wechat"},
	{Merchant: 0, Asset: "SOL", Side: "sell", Price: "740", Quantity: "200", MinAmount: "200", MaxAmount: "50000", PayMethods: "alipay"},
}

// SeedP2PMarket 创建演示商家并写入首批广告（幂等）。
// 广告只在表为空时写入：已有广告就不再补，避免每次启动把演示数据重复插一遍。
func (s *Service) SeedP2PMarket(passwordHash string) error {
	ids := make([]int64, len(seedP2PMerchants))
	for i, m := range seedP2PMerchants {
		if _, err := s.db.Exec(
			`INSERT IGNORE INTO users (email, password_hash) VALUES (?, ?)`, m.Email, passwordHash,
		); err != nil {
			return err
		}
		if err := s.db.QueryRow(`SELECT id FROM users WHERE email = ?`, m.Email).Scan(&ids[i]); err != nil {
			return err
		}
		if _, err := s.db.Exec(
			`INSERT IGNORE INTO user_profiles (user_id, display_name) VALUES (?, ?)`, ids[i], m.Name,
		); err != nil {
			return err
		}
		if _, err := s.db.Exec(
			`INSERT IGNORE INTO p2p_merchant_stats (user_id, completed_orders, completion_rate, avg_release_minutes)
			 VALUES (?, ?, ?, ?)`,
			ids[i], m.CompletedOrders, m.CompletionRate, m.AvgReleaseMinutes,
		); err != nil {
			return err
		}
	}

	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM p2p_ads`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}

	for _, a := range seedP2PAds {
		if _, err := s.db.Exec(
			`INSERT INTO p2p_ads (user_id, asset, side, price, quantity, min_amount, max_amount, pay_methods)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			ids[a.Merchant], a.Asset, a.Side, a.Price, a.Quantity, a.MinAmount, a.MaxAmount, a.PayMethods,
		); err != nil {
			return err
		}
	}
	return nil
}
