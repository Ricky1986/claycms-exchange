// 买币支付渠道注册表（前端侧 adapter）。
//
// 后端用 BuyAdapter 接口决定「报价与下单怎么做」，前端 adapter 只负责
// 「这个渠道在界面上叫什么、下单请求要带哪些字段」。两边用同一个 key 对齐。
//
// 新增 SEPA / UPI：
//   1. 后端实现 BuyAdapter 并加进 service.buyAdapters
//   2. 这里补一个同 key 的 adapter（label/icon/createPayload）
// 卡片、确认弹窗、错误提示都不用改。
import fiatBalance from './fiatBalance.js'
import bankCard from './bankCard.js'
import thirdParty from './thirdParty.js'
import p2p from './p2p.js'

export const BUY_ADAPTERS = [fiatBalance, bankCard, thirdParty, p2p]

const BY_KEY = Object.fromEntries(BUY_ADAPTERS.map(a => [a.key, a]))

// 未知渠道也要能渲染：后端加了新渠道但前端还没发版时，至少显示 key。
const FALLBACK = {
  key: '',
  labelKey: '',
  descKey: '',
  ic: '?',
  icEn: '?',
  cls: 'unknown',
  createPayload({ asset, quantity, quote }) {
    return { channel: quote?.key || '', asset, quantity: String(quantity) }
  }
}

export function adapterOf(key) {
  return BY_KEY[key] || { ...FALLBACK, key }
}
