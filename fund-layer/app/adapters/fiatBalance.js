// 法币余额渠道：用站内 CNY 余额即时买币。
// createPayload 只传渠道、币种与数量，价格与手续费由后端重新计算。
export default {
  key: 'fiat_balance',
  labelKey: 'buy.channel.fiatBalance',
  descKey: 'buy.channelDesc.fiatBalance',
  ic: '¥',
  icEn: '¥',
  cls: 'fiat',
  createPayload({ asset, quantity }) {
    return { channel: 'fiat_balance', asset, quantity: String(quantity) }
  }
}
