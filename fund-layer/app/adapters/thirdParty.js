// 第三方支付渠道：支付宝 / 微信等聚合支付，演示环境即时放币。
export default {
  key: 'third_party',
  labelKey: 'buy.channel.thirdParty',
  descKey: 'buy.channelDesc.thirdParty',
  ic: '付',
  icEn: 'P',
  cls: 'third',
  createPayload({ asset, quantity }) {
    return { channel: 'third_party', asset, quantity: String(quantity) }
  }
}
