// Package models 定义与数据库表对应的结构体及精确十进制类型。
package models

import (
	"database/sql/driver"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// Decimal 包装 decimal.Decimal：从 MySQL DECIMAL 列扫描、序列化为无尾零的 JSON 数字。
type Decimal struct {
	decimal.Decimal
}

// Scan 实现 sql.Scanner，支持 []byte / string / int64 / float64 来源。
func (d *Decimal) Scan(value interface{}) error {
	return d.Decimal.Scan(value)
}

// Value 实现 driver.Valuer。
func (d Decimal) Value() (driver.Value, error) {
	return d.Decimal.Value()
}

// MarshalJSON 输出为不带引号、去掉尾零的 JSON 数字（如 100000.00000000 -> 100000）。
func (d Decimal) MarshalJSON() ([]byte, error) {
	s := d.Decimal.String()
	if strings.Contains(s, ".") {
		s = strings.TrimRight(s, "0")
		s = strings.TrimRight(s, ".")
	}
	return []byte(s), nil
}

// UnmarshalJSON 解析 JSON 数字或字符串。
func (d *Decimal) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), "\"")
	dec, err := decimal.NewFromString(s)
	if err != nil {
		return err
	}
	d.Decimal = dec
	return nil
}

// D 返回底层 decimal.Decimal。
func (d Decimal) D() decimal.Decimal { return d.Decimal }

// Dec 把 decimal.Decimal 包装为 Decimal。
func Dec(d decimal.Decimal) Decimal { return Decimal{Decimal: d} }

// User 用户。
type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Balance 单币种余额。
type Balance struct {
	Asset     string  `json:"asset"`
	Available Decimal `json:"available"`
	Frozen    Decimal `json:"frozen"`
}

// Symbol 交易对目录。
type Symbol struct {
	Symbol            string  `json:"symbol"`
	Base              string  `json:"base"`
	Quote             string  `json:"quote"`
	ReferencePrice    Decimal `json:"reference_price"`
	PricePrecision    int     `json:"price_precision"`
	QuantityPrecision int     `json:"quantity_precision"`
}

// Order 订单。
type Order struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"user_id"`
	Symbol         string    `json:"symbol"`
	Side           string    `json:"side"`
	Type           string    `json:"type"`
	Price          Decimal   `json:"price"`
	Quantity       Decimal   `json:"quantity"`
	FilledQuantity Decimal   `json:"filled_quantity"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Trade 成交记录。
type Trade struct {
	ID          int64     `json:"id"`
	Symbol      string    `json:"symbol"`
	Price       Decimal   `json:"price"`
	Quantity    Decimal   `json:"quantity"`
	BuyOrderID  int64     `json:"buy_order_id"`
	SellOrderID int64     `json:"sell_order_id"`
	BuyerID     int64     `json:"buyer_id"`
	SellerID    int64     `json:"seller_id"`
	CreatedAt   time.Time `json:"created_at"`
}

// C2COrder C2C 法币订单：用户以法币（CNY）买入/卖出某个币种，线下转账后放币。
// 与现货 Order 完全隔离——不撮合、不占用余额。
type C2COrder struct {
	ID        int64     `json:"id"`
	OrderNo   string    `json:"order_no"`
	UserID    int64     `json:"user_id"`
	Asset     string    `json:"asset"`
	Fiat      string    `json:"fiat"`
	Side      string    `json:"side"`
	Price     Decimal   `json:"price"`
	Quantity  Decimal   `json:"quantity"`
	Amount    Decimal   `json:"amount"`
	PayMethod string    `json:"pay_method"`
	Status    string    `json:"status"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// MySide 是「当前查看者」的买卖方向，不落库。
	// order.side 永远属于下单人：对手方（卖家/买家）看到的 side 要反过来，
	// 否则付款步骤、金额标签会全部站错立场。列表与详情接口都会填这个字段。
	MySide string `json:"my_side,omitempty"`
}

// C2CMember 是 C2C 订单的一个参与方（买家或卖家）。
type C2CMember struct {
	UserID      int64  `json:"user_id"`
	Role        string `json:"role"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
}

// C2CMessage 是订单聊天窗里的一条消息。
// SenderID 为 0 表示系统提示（数据库里是 NULL）。
type C2CMessage struct {
	ID        int64     `json:"id"`
	OrderNo   string    `json:"order_no"`
	SenderID  int64     `json:"sender_id"`
	Kind      string    `json:"kind"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// P2PAd 是 P2P 市场上的一条广告。
// Side 是「吃单方」的方向：buy 表示用户买入（商家卖出），sell 表示用户卖出（商家买入）。
// Available 不落库，由广告总量减去未结束订单的占用量实时算出。
type P2PAd struct {
	ID         int64       `json:"id"`
	Side       string      `json:"side"`
	Asset      string      `json:"asset"`
	Fiat       string      `json:"fiat"`
	Price      Decimal     `json:"price"`
	Quantity   Decimal     `json:"quantity"`
	Available  Decimal     `json:"available"`
	MinAmount  Decimal     `json:"min_amount"`
	MaxAmount  Decimal     `json:"max_amount"`
	PayMethods []string    `json:"pay_methods"`
	Merchant   P2PMerchant `json:"merchant"`
}

// P2PMerchant 是广告背后的商家展示信息。
type P2PMerchant struct {
	UserID            int64   `json:"user_id"`
	DisplayName       string  `json:"display_name"`
	CompletedOrders   int     `json:"completed_orders"`
	CompletionRate    Decimal `json:"completion_rate"`
	AvgReleaseMinutes int     `json:"avg_release_minutes"`
}

// 订单/成交方向与状态常量。
const (
	SideBuy  = "buy"
	SideSell = "sell"

	TypeLimit  = "limit"
	TypeMarket = "market"

	StatusOpen     = "open"
	StatusPartial  = "partial"
	StatusFilled   = "filled"
	StatusCanceled = "canceled"
)

// C2C 订单状态。本期会被写入的只有 pending（下单）、canceled（撤单）、
// expired（读接口上顺带结算的超时单）；paid / completed 仍是数据库 ENUM 预留值
// （ENUM 扩值需要 ALTER TABLE，而 schema.sql 每次启动重跑，改不了已建的表）。
const (
	C2CStatusPending   = "pending"
	C2CStatusPaid      = "paid"
	C2CStatusCompleted = "completed"
	C2CStatusCanceled  = "canceled"
	C2CStatusExpired   = "expired"
)

// C2C 支付方式。法币充提额外支持银行卡。
const (
	PayAlipay = "alipay"
	PayWechat = "wechat"
	PayBank   = "bank"
)

// 法币充提方向与状态。本演示口径下提交即完成，pending 等值留给后续工单流转。
const (
	FiatKindDeposit  = "deposit"
	FiatKindWithdraw = "withdraw"

	FiatStatusCompleted = "completed"
	FiatStatusPending   = "pending"
	FiatStatusFailed    = "failed"
	FiatStatusCanceled  = "canceled"
)

// FiatAsset 是法币账户使用的币种，落在 balances.asset 上。
const FiatAsset = "CNY"

// P2P 广告状态。本期只写入 active，paused 为后续商家自助管理预留。
const (
	P2PAdStatusActive = "active"
	P2PAdStatusPaused = "paused"
)

// C2C 订单参与角色。
const (
	RoleBuyer  = "buyer"
	RoleSeller = "seller"
)

// C2C 聊天消息类型。
const (
	ChatText   = "text"
	ChatImage  = "image"
	ChatSystem = "system"
)

// RoleOfSide 把订单的买卖方向换算成下单人的角色。
func RoleOfSide(side string) string {
	if side == SideSell {
		return RoleSeller
	}
	return RoleBuyer
}

// OppositeRole 返回对手方角色。
func OppositeRole(role string) string {
	if role == RoleSeller {
		return RoleBuyer
	}
	return RoleSeller
}

// SideOfRole 把角色换算回「该角色视角」的买卖方向。
func SideOfRole(role string) string {
	if role == RoleSeller {
		return SideSell
	}
	return SideBuy
}

// ---------- 闪兑（Convert） ----------

// SwapCurrency 是闪兑可选币种。Min/Max 来自 OKX，演示模式下多为空串。
type SwapCurrency struct {
	Ccy string `json:"ccy"`
	Min string `json:"min,omitempty"`
	Max string `json:"max,omitempty"`
}

// SwapQuote 是一次闪兑报价。只存在于服务端内存，前端用 ID 在有效期内成交。
// OKXQuoteID 是上游报价 ID，不返回给前端。
type SwapQuote struct {
	ID         string    `json:"id"`
	UserID     int64     `json:"-"`
	FromCcy    string    `json:"from_ccy"`
	ToCcy      string    `json:"to_ccy"`
	FromAmount Decimal   `json:"from_amount"`
	ToAmount   Decimal   `json:"to_amount"`
	Rate       Decimal   `json:"rate"`
	Source     string    `json:"source"` // okx（实盘报价）| demo（公开行情报价）
	OKXQuoteID string    `json:"-"`
	ExpiresAt  time.Time `json:"expires_at"`
	CreatedAt  time.Time `json:"created_at"`

	// Used 防止同一份报价被重复成交；不落库也不返回给前端。
	Used bool `json:"-"`
}

// SwapOrder 是一笔已成交的闪兑。
type SwapOrder struct {
	ID         int64     `json:"id"`
	SwapNo     string    `json:"swap_no"`
	UserID     int64     `json:"user_id"`
	FromCcy    string    `json:"from_ccy"`
	ToCcy      string    `json:"to_ccy"`
	FromAmount Decimal   `json:"from_amount"`
	ToAmount   Decimal   `json:"to_amount"`
	Rate       Decimal   `json:"rate"`
	Source     string    `json:"source"`
	OKXTradeID string    `json:"okx_trade_id,omitempty"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

// 闪兑来源与状态。SourceOKX 表示报价与成交都来自真实 OKX 私有接口；
// SourceDemo 只落站内账本，不产生真实资金变动。
const (
	SwapSourceOKX  = "okx"
	SwapSourceDemo = "demo"

	SwapStatusFilled = "filled"
)

// ---------- 一键买币（Buy） ----------

// BuyChannel 是一个支付渠道对当前币种/数量的报价。
// 渠道不可用时 Enabled=false，Reason 是给前端翻译的错误码（如 insufficient_balance）。
// Price/Amount/PayTotal 仍然返回，方便前端在禁用状态下也展示参考价与限额。
type BuyChannel struct {
	Key       string  `json:"key"`
	Asset     string  `json:"asset,omitempty"`
	Enabled   bool    `json:"enabled"`
	Reason    string  `json:"reason,omitempty"`
	Price     Decimal `json:"price"`
	Quantity  Decimal `json:"quantity"`
	Amount    Decimal `json:"amount"`    // 币价金额，不含手续费
	Fee       Decimal `json:"fee"`       // 渠道手续费
	FeeRate   Decimal `json:"fee_rate"`  // 费率，0.015 表示 1.5%
	PayTotal  Decimal `json:"pay_total"` // 用户实际支付的法币总额
	MinAmount Decimal `json:"min_amount"`
	MaxAmount Decimal `json:"max_amount"`

	PayMethod  string `json:"pay_method"`
	Mode       string `json:"mode"`        // instant | p2p
	EtaMinutes int    `json:"eta_minutes"` // 预计到账分钟数，0 表示即时
	AdID       int64  `json:"ad_id,omitempty"`
	Merchant   string `json:"merchant,omitempty"`
}

// BuyOrder 是一笔一键买币订单。P2P 渠道不写 buy_orders，
// 它的 OrderNo 是 C2C 单号，Status 为 pending，前端据此跳转订单页。
type BuyOrder struct {
	ID        int64     `json:"id,omitempty"`
	OrderNo   string    `json:"order_no"`
	UserID    int64     `json:"user_id,omitempty"`
	Channel   string    `json:"channel"`
	Asset     string    `json:"asset"`
	Fiat      string    `json:"fiat"`
	Price     Decimal   `json:"price"`
	Quantity  Decimal   `json:"quantity"`
	Amount    Decimal   `json:"amount"`
	Fee       Decimal   `json:"fee"`
	PayTotal  Decimal   `json:"pay_total"`
	PayMethod string    `json:"pay_method"`
	Status    string    `json:"status"`
	RefNo     string    `json:"ref_no,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// 一键买币渠道与状态常量。
const (
	BuyChannelFiatBalance = "fiat_balance"
	BuyChannelBankCard    = "bank_card"
	BuyChannelThirdParty  = "third_party"
	BuyChannelP2P         = "p2p"

	BuyModeInstant = "instant"
	BuyModeP2P     = "p2p"

	BuyStatusCompleted = "completed"
	BuyStatusPending   = "pending"
)

// 渠道不可用原因码，由前端翻译成当前语言。
const (
	BuyReasonInsufficientBalance   = "insufficient_balance"
	BuyReasonBelowMin              = "below_min"
	BuyReasonAboveMax              = "above_max"
	BuyReasonNoAd                  = "no_ad"
	BuyReasonInsufficientLiquidity = "insufficient_liquidity"
	BuyReasonAmountInvalid         = "amount_invalid"
	BuyReasonUnavailable           = "unavailable"
)

// FiatOrder 是一笔法币充值或提现。amount 是用户提交的金额，
// net_amount 是实际入账/到账金额（提现时扣除 fee），当前 fee 恒为 0。
// 充值时 account_name / account_no / bank_name 为空，提现时记录收款账户。
type FiatOrder struct {
	ID          int64     `json:"id"`
	OrderNo     string    `json:"order_no"`
	UserID      int64     `json:"user_id"`
	Kind        string    `json:"kind"`
	Fiat        string    `json:"fiat"`
	Amount      Decimal   `json:"amount"`
	Fee         Decimal   `json:"fee"`
	NetAmount   Decimal   `json:"net_amount"`
	PayMethod   string    `json:"pay_method"`
	AccountName string    `json:"account_name"`
	AccountNo   string    `json:"account_no"`
	BankName    string    `json:"bank_name"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}
