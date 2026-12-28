// 站点级共享数据：导航、页脚、币种元信息（图标字符 + 品牌色）。
// 所有页面复用同一份数据，避免 HTML 时代的复制粘贴。

// 顶部导航（首页 / 买币 / P2P / 交易 / 关于，订单单独靠右。闪兑、法币收入「更多功能」）
// authOnly: true —— 只在登录后显示（由 SiteNav 按 auth.user 过滤）。
// right: true —— 靠最右侧、紧挨登录/退出那一侧显示。必须显式标记，不能用 :last-child：
// 未登录时这一项被过滤掉，最后一个会变成「关于」，会被一起推到右边。
export const NAV_LINKS = [
  { to: '/', label: '首页' },
  { to: '/coins', label: '一键买币' },
  { to: '/p2p', label: 'P2P' },
  { to: '/trade', label: '交易' },
  { to: '/about', label: '关于' },
  { to: '/orders', label: '订单', authOnly: true, right: true }
]

// 页脚品牌
export const BRAND = {
  name: 'ClayCMS 交易所',
  tagline: '安全、高性能的数字资产交易平台。'
}

// 页脚四列
export const FOOTER_COLS = [
  { title: '产品', links: [
    { to: '/coins', label: '现货' },
    { to: '/fiat', label: '法币充提' },
    { to: '/p2p', label: 'P2P 交易' },
    { to: '/more', label: '更多功能' }
  ]},
  { title: '公司', links: [
    { to: '/about', label: '关于' },
    { to: '/careers', label: '招聘' },
    { to: '/blog', label: '博客' },
    { to: '/press', label: '新闻' }
  ]},
  { title: '支持', links: [
    { to: '/help', label: '帮助中心' },
    { to: '/api', label: 'API 文档' },
    { to: '/fees', label: '费率' },
    { to: '/status', label: '状态' }
  ]},
  { title: '法律', links: [
    { to: '/terms', label: '服务条款' },
    { to: '/privacy', label: '隐私政策' },
    { to: '/risk', label: '风险提示' },
    { to: '/licenses', label: '牌照' }
  ]}
]

// 页脚版权区
export const FOOT_BOTTOM = {
  copyright: '© 2026 ClayCMS Limited. 保留所有权利。',
  links: [
    { to: '/terms', label: '服务条款' },
    { to: '/privacy', label: '隐私政策' },
    { to: '/privacy', label: 'Cookie' }
  ]
}

// 社交图标（path 为 SVG <path> 的 d 属性）
export const SOCIALS = [
  { label: 'X', d: 'M18.9 2H22l-7.1 8.1L23 22h-6.3l-4.9-6.4L6.2 22H3l7.6-8.7L1.5 2H8l4.4 5.9L18.9 2zm-1.1 18h1.8L7.1 3.9H5.2L17.8 20z' },
  { label: 'Telegram', d: 'M21.9 4.6 18.9 19c-.2 1-.8 1.2-1.6.8l-4.5-3.3-2.2 2.1c-.2.2-.4.4-.9.4l.3-4.6L18.6 7c.4-.3-.1-.5-.6-.2L7.3 13.3l-4.4-1.4c-1-.3-1-1 .2-1.4l17.1-6.6c.8-.3 1.5.2 1.2 1.4z' },
  { label: 'Discord', d: 'M20.3 4.4A19.8 19.8 0 0 0 15.4 3l-.6 1.2a18.3 18.3 0 0 0-5.6 0L8.6 3a19.8 19.8 0 0 0-4.9 1.4C.6 9 .2 13.5.6 17.9A20 20 0 0 0 6.7 21l1.3-2.2a12.9 12.9 0 0 1-2-1l.5-.4a14.1 14.1 0 0 0 12 0l.5.4a12.9 12.9 0 0 1-2 1L18.3 21a20 20 0 0 0 6.1-3.1c.5-5.1-.8-9.6-4.1-13.5zM8.7 15.3c-1.2 0-2.2-1.1-2.2-2.4s1-2.4 2.2-2.4 2.2 1.1 2.2 2.4-1 2.4-2.2 2.4zm6.6 0c-1.2 0-2.2-1.1-2.2-2.4s1-2.4 2.2-2.4 2.2 1.1 2.2 2.4-1 2.4-2.2 2.4z' }
]

// 默认风险提示文案（首页 / 交易页）
export const DEFAULT_RISK = '风险提示：数字资产价格可能剧烈波动，可能导致本金损失。您需对自己的投资决策负责。'

// ---------- 行情页币种（现货交易对） ----------
export const MARKET_SYMBOLS = [
  'BTCUSDT', 'ETHUSDT', 'SOLUSDT', 'BNBUSDT', 'XRPUSDT', 'ADAUSDT',
  'DOGEUSDT', 'AVAXUSDT', 'DOTUSDT', 'LINKUSDT', 'TONUSDT', 'MATICUSDT',
  'LTCUSDT', 'UNIUSDT', 'ATOMUSDT'
]

// symbol -> { c: 图标字符, bg: 品牌色 }
export const MARKET_META = {
  BTCUSDT:   { c: '₿', bg: '#f7931a' },
  ETHUSDT:   { c: 'Ξ', bg: '#627eea' },
  SOLUSDT:   { c: 'S',  bg: '#14f195' },
  BNBUSDT:   { c: '◈', bg: '#f0b90b' },
  XRPUSDT:   { c: '✕', bg: '#00aae4' },
  ADAUSDT:   { c: 'A',  bg: '#0033ad' },
  DOGEUSDT:  { c: 'Ð', bg: '#c2a633' },
  AVAXUSDT:  { c: '△', bg: '#e84142' },
  DOTUSDT:   { c: '●', bg: '#e6007a' },
  LINKUSDT:  { c: '⬡', bg: '#2a5ada' },
  TONUSDT:   { c: '◇', bg: '#0088cc' },
  MATICUSDT: { c: '⬢', bg: '#8247e5' },
  LTCUSDT:   { c: 'Ł', bg: '#345d9d' },
  UNIUSDT:   { c: '◎', bg: '#ff007a' },
  ATOMUSDT:  { c: '⌀', bg: '#2e3148' }
}

// 行情页跑马灯每段展示的交易对数量（与静态版一致）
export const TAPE_LIMIT = 15

// ---------- 闪兑用币种图标 ----------
// 闪兑的币种来自 OKX（数量不定），这里只给常见币种配图标；
// 其余由 assetMeta() 生成首字母 + 稳定色，保证任意币种都有可辨识的圆标。
export const ASSET_META = {
  USDT: { c: '₮', bg: '#26a17b' },
  USDC: { c: '$', bg: '#2775ca' },
  BTC:  { c: '₿', bg: '#f7931a' },
  ETH:  { c: 'Ξ', bg: '#627eea' },
  SOL:  { c: 'S', bg: '#14f195' },
  BNB:  { c: '◈', bg: '#f0b90b' },
  XRP:  { c: '✕', bg: '#00aae4' },
  ADA:  { c: 'A', bg: '#0033ad' },
  DOGE: { c: 'Ð', bg: '#c2a633' },
  AVAX: { c: '△', bg: '#e84142' },
  DOT:  { c: '●', bg: '#e6007a' },
  LINK: { c: '⬡', bg: '#2a5ada' },
  TON:  { c: '◇', bg: '#0088cc' },
  MATIC: { c: '⬢', bg: '#8247e5' },
  LTC:  { c: 'Ł', bg: '#345d9d' },
  UNI:  { c: '◎', bg: '#ff007a' },
  ATOM: { c: '⌀', bg: '#2e3148' },
  TRX:  { c: 'T', bg: '#eb0029' },
  OKB:  { c: 'O', bg: '#0b1a2a' },
  SHIB: { c: 'S', bg: '#f00500' },
  NEAR: { c: 'N', bg: '#111618' },
  APT:  { c: 'A', bg: '#0a9b8e' },
  ARB:  { c: 'A', bg: '#12aaff' },
  OP:   { c: 'O', bg: '#ff0420' }
}

const ASSET_FALLBACK_BG = [
  '#2a5ada', '#8247e5', '#345d9d', '#e6007a', '#0088cc',
  '#ff007a', '#2e3148', '#14a07a', '#c2a633', '#5a6577'
]

export function assetMeta(ccy) {
  const key = String(ccy || '').toUpperCase()
  if (ASSET_META[key]) return ASSET_META[key]
  let h = 0
  for (let i = 0; i < key.length; i++) h = (h * 31 + key.charCodeAt(i)) >>> 0
  return { c: key.slice(0, 1) || '?', bg: ASSET_FALLBACK_BG[h % ASSET_FALLBACK_BG.length] }
}

// ---------- 购买页 / C2C 相关数据 ----------
// BUY_COINS、BUY_META、PAY_METHODS、payName 已随买币模块移到 fund-layer：
//   import { PAY_METHODS, payName } from '#fund/utils/fund.js'

// 把一个 ...USDT 交易对拆成 base（如 BTCUSDT -> BTC）
export function baseOf(symbol) {
  return symbol.endsWith('USDT') ? symbol.slice(0, -4) : symbol
}

// C2C 收款人演示信息：姓名现在取自订单对手方的 user_profiles（聊天窗里同一个人），
// 但收款账号还没有表可存，付款信息块仍用这份固定假数据占位。
// name 保留给未接入聊天数据时的兜底展示。不是真实账户。
export const C2C_DEMO_PAYEE = { name: '心如止水', account: 'XXXXXXXXXX' }

// ---------- 订单状态徽标 ----------
// 详情页与列表页共用同一份，避免两处各写一份慢慢走偏。
// C2C：本期后端只会写入 pending，其余是数据库 ENUM 的预留值，先备好文案免得显示原始英文。
export const C2C_STATUS_META = {
  pending:   { label: '待付款', cls: 'warn' },
  paid:      { label: '已付款', cls: 'accent' },
  completed: { label: '已完成', cls: 'up' },
  canceled:  { label: '已取消', cls: 'neutral' },
  expired:   { label: '已超时', cls: 'neutral' }
}

// C2C 状态文案（买卖双方说法不同的那种）。
// 待付款是站在买家角度的说法：只有买家要往外转钱，卖家在 pending 时其实是在等对方付款，
// 徽标上写「待付款」会让卖家以为该自己转账。side 是当前用户视角，'buy' | 'sell'。
// 已超时的单子调用方已把 status 折算成 'expired'，不会走到这里。
export function c2cStatusMeta(status, side) {
  const m = C2C_STATUS_META[status] || { label: status, cls: 'neutral' }
  return status === 'pending' && side === 'sell' ? { ...m, label: '等待买家付款' } : m
}

// 现货委托：与后端 models.StatusOpen/Partial/Filled/Canceled 一一对应
export const SPOT_STATUS_META = {
  open:     { label: '待成交',   cls: 'warn' },
  partial:  { label: '部分成交', cls: 'accent' },
  filled:   { label: '已成交',   cls: 'up' },
  canceled: { label: '已撤销',   cls: 'neutral' }
}
