// P2P 渠道：后端自动挑最优广告并创建 C2C 订单，前端拿到 redirect 后跳订单页。
// ad_id、金额与商家收款方式都来自 /v1/buy/options 的报价，避免客户端改价。
export default {
  key: 'p2p',
  labelKey: 'buy.channel.p2p',
  descKey: 'buy.channelDesc.p2p',
  ic: '商',
  icEn: 'M',
  cls: 'p2p',
  createPayload({ asset, quantity, quote }) {
    return {
      channel: 'p2p',
      asset,
      quantity: String(quantity),
      ad_id: quote?.ad_id || 0,
      amount: String(quote?.pay_total ?? ''),
      pay_method: quote?.pay_method || ''
    }
  }
}
