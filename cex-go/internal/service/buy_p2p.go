package service

import (
	"database/sql"
	"errors"
	"strings"

	"github.com/shopspring/decimal"

	"cex-go/internal/models"
)

// p2pAdapter：从 P2P 市场自动挑一条最优广告并创建 C2C 订单。
//
// 与其他三个渠道不同，这里不发生平台放币：订单创建后状态是 pending，
// 用户需要按 C2C 流程付款，商家确认后放币。因此下单结果带 redirect，
// 前端直接跳到 /order/:orderNo 的订单详情页。
//
// 「最优」的口径与 P2P 市场一致：买入按商家卖价从低到高，
// 再叠加当前数量必须落在广告限额内、商家剩余额度足够、不是自己的广告。
type p2pAdapter struct{ s *Service }

func (a *p2pAdapter) Key() string { return models.BuyChannelP2P }

func (a *p2pAdapter) Quote(userID int64, asset string, quantity decimal.Decimal) (models.BuyChannel, error) {
	ch := models.BuyChannel{
		Key:        a.Key(),
		Asset:      asset,
		Quantity:   models.Dec(quantity),
		Enabled:    false,
		Mode:       models.BuyModeP2P,
		EtaMinutes: buyEtaP2PMinutes,
	}

	ads, _, err := a.s.ListP2PAds(P2PFilters{
		Asset: asset,
		Side:  models.SideBuy,
		Limit: p2pAdLimitMax,
	})
	if err != nil {
		return ch, err
	}

	var first *models.P2PAd
	for i := range ads {
		ad := &ads[i]
		if ad.Merchant.UserID == userID || len(ad.PayMethods) == 0 {
			continue // 不能吃自己的广告；没有可用收款方式的广告也无法下单
		}
		if first == nil {
			first = ad
		}
		if fitP2PQuantity(ad, quantity) {
			fillP2PChannel(&ch, ad, quantity)
			ch.Enabled = true
			return ch, nil
		}
	}

	if first == nil {
		ch.Reason = models.BuyReasonNoAd
		return ch, nil
	}

	// 有广告但都不满足当前数量：用最优的一条给出价格与限额，
	// 并告诉前端具体是哪一项不满足。
	fillP2PChannel(&ch, first, quantity)
	switch {
	case ch.Amount.D().LessThan(first.MinAmount.D()):
		ch.Reason = models.BuyReasonBelowMin
	case ch.Amount.D().GreaterThan(first.MaxAmount.D()):
		ch.Reason = models.BuyReasonAboveMax
	case quantity.GreaterThan(first.Available.D()):
		ch.Reason = models.BuyReasonInsufficientLiquidity
	default:
		ch.Reason = models.BuyReasonNoAd
	}
	return ch, nil
}

func (a *p2pAdapter) Create(userID int64, req BuyRequest) (*BuyResult, error) {
	if req.AdID <= 0 {
		return nil, ErrBuyChannelDisabled
	}

	// 先读广告拿到价格与可用收款方式。真正的额度与状态校验在
	// CreateP2POrder 里加锁重做，这里只负责把客户端请求收敛成规范参数。
	var (
		price   models.Decimal
		pays    string
		status  string
		adAsset string
		side    string
	)
	err := a.s.db.QueryRow(
		`SELECT price, pay_methods, status, asset, side FROM p2p_ads WHERE id=?`,
		req.AdID,
	).Scan(&price, &pays, &status, &adAsset, &side)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrP2PAdNotFound
	}
	if err != nil {
		return nil, err
	}
	if status != models.P2PAdStatusActive || adAsset != req.Asset || side != models.SideBuy {
		return nil, ErrP2PAdNotFound
	}

	methods := splitPayMethods(pays)
	payMethod := strings.ToLower(strings.TrimSpace(req.PayMethod))
	if payMethod == "" && len(methods) > 0 {
		payMethod = methods[0]
	}

	// 金额按广告价 × 数量重算，不直接相信客户端传来的 amount。
	amount := price.D().Mul(req.Quantity).Round(2)
	order, err := a.s.CreateP2POrder(userID, req.AdID, amount, payMethod)
	if err != nil {
		return nil, err
	}

	bo := &models.BuyOrder{
		OrderNo:   order.OrderNo,
		UserID:    userID,
		Channel:   a.Key(),
		Asset:     order.Asset,
		Fiat:      order.Fiat,
		Price:     order.Price,
		Quantity:  order.Quantity,
		Amount:    order.Amount,
		Fee:       models.Dec(decimal.Zero),
		PayTotal:  order.Amount,
		PayMethod: order.PayMethod,
		Status:    order.Status,
		CreatedAt: order.CreatedAt,
	}
	return &BuyResult{
		Order:    bo,
		Redirect: "/order/" + order.OrderNo,
	}, nil
}

// fitP2PQuantity 判断当前数量能否落在广告的限额与剩余额度内。
func fitP2PQuantity(ad *models.P2PAd, quantity decimal.Decimal) bool {
	amount := ad.Price.D().Mul(quantity).Round(2)
	return !amount.LessThan(ad.MinAmount.D()) &&
		!amount.GreaterThan(ad.MaxAmount.D()) &&
		!quantity.GreaterThan(ad.Available.D())
}

// fillP2PChannel 把广告的价格、限额、商家信息写入渠道报价。
func fillP2PChannel(ch *models.BuyChannel, ad *models.P2PAd, quantity decimal.Decimal) {
	amount := ad.Price.D().Mul(quantity).Round(2)
	// C2C 订单的币数量由 amount / price 算出，这里跟着换算，
	// 保证弹窗展示的数量与实际订单一致（法币金额只保留到分）。
	qty := amount.DivRound(ad.Price.D(), 8)

	ch.Price = ad.Price
	ch.Quantity = models.Dec(qty)
	ch.Amount = models.Dec(amount)
	ch.Fee = models.Dec(decimal.Zero)
	ch.FeeRate = models.Dec(decimal.Zero)
	ch.PayTotal = models.Dec(amount)
	ch.MinAmount = ad.MinAmount
	ch.MaxAmount = ad.MaxAmount
	ch.AdID = ad.ID
	ch.Merchant = ad.Merchant.DisplayName
	if len(ad.PayMethods) > 0 {
		ch.PayMethod = ad.PayMethods[0]
	}
}
