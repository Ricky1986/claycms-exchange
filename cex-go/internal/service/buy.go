package service

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"cex-go/internal/models"
)

// ---------- 一键买币（Buy） ----------
//
// 买币页把「支付渠道」抽象成 BuyAdapter：
//   - 每个渠道自己算报价（价格、手续费、限额、到账方式）并完成下单
//   - 渠道不可用只影响自己，不会让整个报价接口失败
//
// 当前接入四个渠道：
//   fiat_balance  CNY 余额（站内账本即时扣款 + 放币）
//   bank_card     银行卡（演示环境即时放币）
//   third_party   第三方支付（演示环境即时放币）
//   p2p           自动选广告并创建 C2C 订单，返回订单页跳转地址
//
// SEPA / UPI 等新渠道只要实现同一接口并加进 buyAdapters 即可，
// 前端从 /v1/buy/options 读渠道列表，不需要为每个渠道写分支。

const (
	buyRateTTL        = 10 * time.Minute
	buyFallbackUSDCNY = "7.2"
	buyMaxQuantity    = "1000000000000"
	buyEtaP2PMinutes  = 15
)

var (
	buyFeeCard       = decimal.RequireFromString("0.015") // 银行卡 1.5%
	buyFeeThirdParty = decimal.RequireFromString("0.025") // 第三方支付 2.5%

	buyLimitFiat = [2]string{"10", "50000"}
	buyLimitCard = [2]string{"100", "50000"}
	buyLimitTP   = [2]string{"50", "20000"}
)

// BuyRequest 是一次买币下单的入参。Amount 只在 P2P 渠道使用：
// P2P 订单以法币金额为准，币数量由后端按广告价格计算。
type BuyRequest struct {
	Channel   string
	Asset     string
	Quantity  decimal.Decimal
	Amount    decimal.Decimal
	AdID      int64
	PayMethod string
}

// BuyResult 是统一的下单结果。Redirect 非空时前端跳转（P2P 订单页），
// 否则展示成功弹窗。Account 是扣款后的 CNY 余额，仅法币余额渠道返回。
type BuyResult struct {
	Order    *models.BuyOrder `json:"order"`
	Redirect string           `json:"redirect,omitempty"`
	Account  *models.Balance  `json:"account,omitempty"`
}

// BuyOptionsResult 是买币页一次询价的完整结果。
type BuyOptionsResult struct {
	Asset    string              `json:"asset"`
	Fiat     string              `json:"fiat"`
	Quantity models.Decimal      `json:"quantity"`
	Price    models.Decimal      `json:"price"` // 非 P2P 渠道使用的参考价（CNY / 币）
	FxRate   models.Decimal      `json:"fx_rate"`
	Channels []models.BuyChannel `json:"channels"`
	Mode     string              `json:"mode"`
}

// BuyAdapter 是支付渠道的统一接口。新增渠道只需要实现这两个方法。
type BuyAdapter interface {
	Key() string
	Quote(userID int64, asset string, quantity decimal.Decimal) (models.BuyChannel, error)
	Create(userID int64, req BuyRequest) (*BuyResult, error)
}

// buyAdapters 返回渠道列表。顺序就是前端的默认展示顺序。
func (s *Service) buyAdapters() []BuyAdapter {
	return []BuyAdapter{
		&fiatBalanceAdapter{s: s},
		&bankCardAdapter{s: s},
		&thirdPartyAdapter{s: s},
		&p2pAdapter{s: s},
	}
}

// BuyOptions 汇总各渠道报价。单个渠道的业务失败会降级为 enabled=false，
// 只有币种不存在这类全局错误才整体失败。
func (s *Service) BuyOptions(userID int64, asset string, quantity decimal.Decimal) (*BuyOptionsResult, error) {
	asset, quantity, err := s.checkBuyInput(asset, quantity)
	if err != nil {
		return nil, err
	}

	res := &BuyOptionsResult{
		Asset:    asset,
		Fiat:     models.FiatAsset,
		Quantity: models.Dec(quantity),
		FxRate:   models.Dec(s.usdCnyRate()),
		Channels: []models.BuyChannel{},
		Mode:     "demo",
	}
	if px, err := s.buyPrice(asset); err == nil {
		res.Price = models.Dec(px)
	}

	for _, a := range s.buyAdapters() {
		ch, err := a.Quote(userID, asset, quantity)
		switch {
		case err == nil:
			if ch.Key == "" {
				ch.Key = a.Key()
			}
			res.Channels = append(res.Channels, ch)
		case errors.Is(err, ErrAssetNotFound):
			return nil, err
		default:
			res.Channels = append(res.Channels, models.BuyChannel{
				Key: a.Key(), Enabled: false, Reason: models.BuyReasonUnavailable,
			})
		}
	}
	return res, nil
}

// CreateBuyOrder 按渠道分发下单。渠道名未知直接报错，渠道自己的业务校验
// 由 adapter 完成（例如法币余额不足、P2P 广告失效）。
func (s *Service) CreateBuyOrder(userID int64, req BuyRequest) (*BuyResult, error) {
	channel := strings.ToLower(strings.TrimSpace(req.Channel))
	var adapter BuyAdapter
	for _, a := range s.buyAdapters() {
		if a.Key() == channel {
			adapter = a
			break
		}
	}
	if adapter == nil {
		return nil, ErrBuyChannelUnsupported
	}

	asset, quantity, err := s.checkBuyInput(req.Asset, req.Quantity)
	if err != nil {
		return nil, err
	}
	req.Asset = asset
	req.Quantity = quantity

	result, err := adapter.Create(userID, req)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// checkBuyInput 规范化并校验买币入参。数量按币种最小精度 8 位对齐。
func (s *Service) checkBuyInput(asset string, quantity decimal.Decimal) (string, decimal.Decimal, error) {
	asset = normalize(asset)
	if !s.knownAsset(asset) {
		return asset, quantity, ErrAssetNotFound
	}
	if quantity.LessThanOrEqual(decimal.Zero) || quantity.GreaterThan(decimal.RequireFromString(buyMaxQuantity)) {
		return asset, quantity, ErrBuyQuantityInvalid
	}
	quantity = quantity.Round(8)
	if quantity.LessThanOrEqual(decimal.Zero) {
		return asset, quantity, ErrBuyQuantityInvalid
	}
	return asset, quantity, nil
}

// buyPrice 返回币种的 CNY 参考价（USDT 价 × USD/CNY）。
func (s *Service) buyPrice(asset string) (decimal.Decimal, error) {
	px, err := s.usdtPrice(asset)
	if err != nil || px.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, ErrAssetNotFound
	}
	return px.Mul(s.usdCnyRate()).Round(8), nil
}

// usdCnyRate 返回 USD→CNY。缓存 10 分钟，上游失败时回落到固定值，
// 保证离线演示也能给出稳定报价。
func (s *Service) usdCnyRate() decimal.Decimal {
	s.fxMu.Lock()
	if s.usdCny.GreaterThan(decimal.Zero) && time.Since(s.fxAt) < buyRateTTL {
		r := s.usdCny
		s.fxMu.Unlock()
		return r
	}
	s.fxMu.Unlock()

	rate := s.fetchUSDCNY()
	s.fxMu.Lock()
	s.usdCny = rate
	s.fxAt = time.Now()
	s.fxMu.Unlock()
	return rate
}

func (s *Service) fetchUSDCNY() decimal.Decimal {
	q := url.Values{}
	q.Set("from", "USD")
	q.Set("to", "CNY")

	req, err := http.NewRequest(http.MethodGet, fxBaseURL+"/latest?"+q.Encode(), nil)
	if err != nil {
		return decimal.RequireFromString(buyFallbackUSDCNY)
	}
	resp, err := s.fxClient.Do(req)
	if err != nil {
		return decimal.RequireFromString(buyFallbackUSDCNY)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return decimal.RequireFromString(buyFallbackUSDCNY)
	}

	var body struct {
		Rates map[string]decimal.Decimal `json:"rates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return decimal.RequireFromString(buyFallbackUSDCNY)
	}
	if r := body.Rates["CNY"]; r.GreaterThan(decimal.Zero) {
		return r
	}
	return decimal.RequireFromString(buyFallbackUSDCNY)
}

// quoteAmounts 计算「币价金额 / 手续费 / 实付」并把金额对齐到分。
func quoteAmounts(price, quantity, feeRate decimal.Decimal) (amount, fee, payTotal decimal.Decimal) {
	amount = price.Mul(quantity).Round(2)
	fee = amount.Mul(feeRate).Round(2)
	return amount, fee, amount.Add(fee)
}

// applyBuyLimits 根据金额区间给报价填限额与禁用原因。
func applyBuyLimits(ch *models.BuyChannel, min, max decimal.Decimal) {
	ch.MinAmount = models.Dec(min)
	ch.MaxAmount = models.Dec(max)
	switch {
	case ch.Amount.D().LessThan(min):
		ch.Enabled = false
		ch.Reason = models.BuyReasonBelowMin
	case ch.Amount.D().GreaterThan(max):
		ch.Enabled = false
		ch.Reason = models.BuyReasonAboveMax
	}
}

// fiatBalanceTx 读取事务内的 CNY 余额，供法币余额渠道返回扣款后余额。
func buyAccountTx(tx *sql.Tx, userID int64) (models.Balance, error) {
	b := models.Balance{Asset: models.FiatAsset}
	err := tx.QueryRow(
		`SELECT available, frozen FROM balances WHERE user_id=? AND asset=?`,
		userID, models.FiatAsset,
	).Scan(&b.Available, &b.Frozen)
	return b, err
}

// newBuyOrderNo 生成买币单号：BUY + 时间戳 + 4 位随机数。
func newBuyOrderNo() string {
	return fmt.Sprintf("BUY%s%04d", time.Now().Format("20060102150405"), rand.IntN(10000))
}

func newBuyRefNo(channel string) string {
	return fmt.Sprintf("%s-%s%04d", strings.ToUpper(channel), time.Now().Format("20060102150405"), rand.IntN(10000))
}

// buyOrderFromChannel 用渠道报价组装待落库订单。
func buyOrderFromChannel(ch models.BuyChannel, userID int64, payMethod, refNo string) *models.BuyOrder {
	return &models.BuyOrder{
		OrderNo:   newBuyOrderNo(),
		UserID:    userID,
		Channel:   ch.Key,
		Asset:     ch.Asset,
		Fiat:      models.FiatAsset,
		Price:     ch.Price,
		Quantity:  ch.Quantity,
		Amount:    ch.Amount,
		Fee:       ch.Fee,
		PayTotal:  ch.PayTotal,
		PayMethod: payMethod,
		Status:    models.BuyStatusCompleted,
		RefNo:     refNo,
	}
}

// creditAssetTx 在事务里给用户加币。余额行不存在时先开户。
func creditAssetTx(l *ledger, userID int64, asset string, quantity decimal.Decimal) error {
	b, err := l.load(userID, asset)
	if err != nil {
		return err
	}
	b.available = b.available.Add(quantity)
	l.set(userID, asset, b)
	return nil
}

// createInstantBuy 是「站外支付、即时放币」渠道的公共落单流程。
// 演示环境不接真实支付网关：渠道确认后直接给现货账户加币，
// 订单记录里保留一个演示流水号（ref_no），方便前端展示与对账。
func (s *Service) createInstantBuy(userID int64, ch models.BuyChannel, payMethod, refNo string) (*BuyResult, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	l := newLedger(tx)
	if err := creditAssetTx(l, userID, ch.Asset, ch.Quantity.D()); err != nil {
		return nil, err
	}
	if err := l.flush(); err != nil {
		return nil, err
	}

	order := buyOrderFromChannel(ch, userID, payMethod, refNo)
	if err := insertBuyOrderTx(tx, order); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	order.CreatedAt = time.Now()
	return &BuyResult{Order: order}, nil
}

// buyReasonError 把渠道禁用原因转成接口错误。
func buyReasonError(reason string) error {
	switch reason {
	case models.BuyReasonInsufficientBalance:
		return ErrFiatInsufficientBalance
	case models.BuyReasonBelowMin, models.BuyReasonAboveMax, models.BuyReasonAmountInvalid:
		return ErrBuyAmountInvalid
	case models.BuyReasonNoAd, models.BuyReasonInsufficientLiquidity:
		return ErrBuyChannelDisabled
	default:
		return ErrBuyChannelDisabled
	}
}

// insertBuyOrderTx 写入一键买币订单并回填自增 ID。
func insertBuyOrderTx(tx *sql.Tx, o *models.BuyOrder) error {
	res, err := tx.Exec(
		`INSERT INTO buy_orders
		 (order_no, user_id, channel, asset, fiat, price, quantity, amount, fee, pay_total, pay_method, status, ref_no)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		o.OrderNo, o.UserID, o.Channel, o.Asset, o.Fiat, o.Price, o.Quantity,
		o.Amount, o.Fee, o.PayTotal, o.PayMethod, o.Status, o.RefNo,
	)
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		o.ID = id
	}
	return nil
}
