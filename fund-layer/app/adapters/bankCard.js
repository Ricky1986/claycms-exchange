// 银行卡渠道：演示环境确认后即时放币，手续费由后端报价给出。
export default {
  key: 'bank_card',
  labelKey: 'buy.channel.bankCard',
  descKey: 'buy.channelDesc.bankCard',
  ic: '卡',
  icEn: 'C',
  cls: 'card',
  createPayload({ asset, quantity }) {
    return { channel: 'bank_card', asset, quantity: String(quantity) }
  }
}
