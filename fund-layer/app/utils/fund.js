// 买币 / C2C 订单共用数据：可买币种、图标元信息、支付方式。
// 宿主可直接 `import { PAY_METHODS } from '#fund/utils/fund.js'`。

// ---------- 购买页币种 ----------
export const BUY_COINS = ['USDT', 'BTC', 'ETH', 'SOL', 'BNB', 'XRP']

// symbol -> { c: 图标字符, bg: 品牌色 }
export const BUY_META = {
  USDT: { c: '₮', bg: '#26a17b' },
  BTC:  { c: '₿', bg: '#f7931a' },
  ETH:  { c: 'Ξ', bg: '#627eea' },
  SOL:  { c: 'S', bg: '#14f195' },
  BNB:  { c: '◈', bg: '#f0b90b' },
  XRP:  { c: '✕', bg: '#00aae4' }
}

// ---------- C2C 支付方式 ----------
// key 与后端 c2c_orders.pay_method 的 ENUM 取值一一对应（alipay | wechat）。
// nameKey 是 i18n 键（买币卡片按当前语言显示）；name 保留中文，
// 供订单页等尚未接入 i18n 的宿主代码直接展示。
export const PAY_METHODS = [
  { key: 'alipay', name: '支付宝', nameKey: 'buy.pay.alipay', ic: '支', icEn: 'A', cls: 'alipay' },
  { key: 'wechat', name: '微信', nameKey: 'buy.pay.wechat', ic: '微', icEn: 'W', cls: 'wechat' }
]

// 支付方式 key -> 展示名，未知 key 原样返回（后端将来新增渠道时不至于显示空白）
export function payName(key) {
  const m = PAY_METHODS.find(x => x.key === key)
  return m ? m.name : key
}
