package service

import (
	"github.com/shopspring/decimal"

	"cex-go/internal/models"
)

// bankCardAdapter：银行卡支付。
//
// 演示口径：确认后视为银行已扣款成功，平台立即放币。手续费 1.5%，
// 计入用户实付金额但不影响到账币数。生产环境这里应改成创建支付单，
// 由支付回调驱动放币，接口形状保持不变。
type bankCardAdapter struct{ s *Service }

func (a *bankCardAdapter) Key() string { return models.BuyChannelBankCard }

func (a *bankCardAdapter) Quote(_ int64, asset string, quantity decimal.Decimal) (models.BuyChannel, error) {
	price, err := a.s.buyPrice(asset)
	if err != nil {
		return models.BuyChannel{}, err
	}
	amount, fee, payTotal := quoteAmounts(price, quantity, buyFeeCard)
	ch := models.BuyChannel{
		Key:        a.Key(),
		Asset:      asset,
		Enabled:    true,
		Price:      models.Dec(price),
		Quantity:   models.Dec(quantity),
		Amount:     models.Dec(amount),
		Fee:        models.Dec(fee),
		FeeRate:    models.Dec(buyFeeCard),
		PayTotal:   models.Dec(payTotal),
		PayMethod:  "bank_card",
		Mode:       models.BuyModeInstant,
		EtaMinutes: 0,
	}
	applyBuyLimits(&ch,
		decimal.RequireFromString(buyLimitCard[0]),
		decimal.RequireFromString(buyLimitCard[1]))
	return ch, nil
}

func (a *bankCardAdapter) Create(userID int64, req BuyRequest) (*BuyResult, error) {
	ch, err := a.Quote(userID, req.Asset, req.Quantity)
	if err != nil {
		return nil, err
	}
	if !ch.Enabled {
		return nil, buyReasonError(ch.Reason)
	}
	return a.s.createInstantBuy(userID, ch, "bank_card", newBuyRefNo(a.Key()))
}
