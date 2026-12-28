package service

import (
	"github.com/shopspring/decimal"

	"cex-go/internal/models"
)

// thirdPartyAdapter：第三方支付（支付宝 / 微信等聚合渠道）。
//
// 演示口径：确认后立即放币，手续费 2.5%。与银行卡渠道的区别只有费率、
// 限额和展示文案；两者共用即时放币流程，后续接真实网关时各自实现回调即可。
type thirdPartyAdapter struct{ s *Service }

func (a *thirdPartyAdapter) Key() string { return models.BuyChannelThirdParty }

func (a *thirdPartyAdapter) Quote(_ int64, asset string, quantity decimal.Decimal) (models.BuyChannel, error) {
	price, err := a.s.buyPrice(asset)
	if err != nil {
		return models.BuyChannel{}, err
	}
	amount, fee, payTotal := quoteAmounts(price, quantity, buyFeeThirdParty)
	ch := models.BuyChannel{
		Key:        a.Key(),
		Asset:      asset,
		Enabled:    true,
		Price:      models.Dec(price),
		Quantity:   models.Dec(quantity),
		Amount:     models.Dec(amount),
		Fee:        models.Dec(fee),
		FeeRate:    models.Dec(buyFeeThirdParty),
		PayTotal:   models.Dec(payTotal),
		PayMethod:  "third_party",
		Mode:       models.BuyModeInstant,
		EtaMinutes: 0,
	}
	applyBuyLimits(&ch,
		decimal.RequireFromString(buyLimitTP[0]),
		decimal.RequireFromString(buyLimitTP[1]))
	return ch, nil
}

func (a *thirdPartyAdapter) Create(userID int64, req BuyRequest) (*BuyResult, error) {
	ch, err := a.Quote(userID, req.Asset, req.Quantity)
	if err != nil {
		return nil, err
	}
	if !ch.Enabled {
		return nil, buyReasonError(ch.Reason)
	}
	return a.s.createInstantBuy(userID, ch, "third_party", newBuyRefNo(a.Key()))
}
