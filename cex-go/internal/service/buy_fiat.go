package service

import (
	"time"

	"github.com/shopspring/decimal"

	"cex-go/internal/models"
)

// fiatBalanceAdapter：用站内 CNY 余额买币。
//
// 这是四个渠道里唯一真正动站内法币账本的：下单时从 balances(asset='CNY')
// 扣掉实付金额，同时给现货账户加上币。两个动作在同一个事务里完成，
// 中途失败不会出现「扣了钱没给币」或「给了币没扣钱」。
type fiatBalanceAdapter struct{ s *Service }

func (a *fiatBalanceAdapter) Key() string { return models.BuyChannelFiatBalance }

func (a *fiatBalanceAdapter) Quote(userID int64, asset string, quantity decimal.Decimal) (models.BuyChannel, error) {
	price, err := a.s.buyPrice(asset)
	if err != nil {
		return models.BuyChannel{}, err
	}
	amount, fee, payTotal := quoteAmounts(price, quantity, decimal.Zero)
	ch := models.BuyChannel{
		Key:        a.Key(),
		Asset:      asset,
		Enabled:    true,
		Price:      models.Dec(price),
		Quantity:   models.Dec(quantity),
		Amount:     models.Dec(amount),
		Fee:        models.Dec(fee),
		FeeRate:    models.Dec(decimal.Zero),
		PayTotal:   models.Dec(payTotal),
		PayMethod:  "balance",
		Mode:       models.BuyModeInstant,
		EtaMinutes: 0,
	}
	applyBuyLimits(&ch,
		decimal.RequireFromString(buyLimitFiat[0]),
		decimal.RequireFromString(buyLimitFiat[1]))

	if ch.Enabled {
		account, err := a.s.FiatAccount(userID)
		if err != nil {
			return ch, err
		}
		if account.Available.D().LessThan(payTotal) {
			ch.Enabled = false
			ch.Reason = models.BuyReasonInsufficientBalance
		}
	}
	return ch, nil
}

func (a *fiatBalanceAdapter) Create(userID int64, req BuyRequest) (*BuyResult, error) {
	ch, err := a.Quote(userID, req.Asset, req.Quantity)
	if err != nil {
		return nil, err
	}
	if !ch.Enabled {
		return nil, buyReasonError(ch.Reason)
	}

	tx, err := a.s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	l := newLedger(tx)
	// 先锁 CNY 余额再校验：两个并发买币请求不会把同一笔余额花两次。
	b, err := l.load(userID, models.FiatAsset)
	if err != nil {
		return nil, err
	}
	if b.available.LessThan(ch.PayTotal.D()) {
		return nil, ErrFiatInsufficientBalance
	}
	b.available = b.available.Sub(ch.PayTotal.D())
	l.set(userID, models.FiatAsset, b)
	if err := creditAssetTx(l, userID, ch.Asset, ch.Quantity.D()); err != nil {
		return nil, err
	}
	if err := l.flush(); err != nil {
		return nil, err
	}

	order := buyOrderFromChannel(ch, userID, "balance", "")
	if err := insertBuyOrderTx(tx, order); err != nil {
		return nil, err
	}
	account, err := buyAccountTx(tx, userID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	order.CreatedAt = time.Now()
	return &BuyResult{Order: order, Account: &account}, nil
}
