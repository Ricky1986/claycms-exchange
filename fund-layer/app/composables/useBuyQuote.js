import { ref, computed, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { BUY_COINS, BUY_META } from '../utils/fund.js'
import { fmtCNY, fmtPerUnit, p2 } from '../lib/format.js'
import { getJSON } from '../lib/http.js'
import { createC2COrder } from '../lib/c2c.js'
import { Decimal, money, round2 } from '../lib/money.js'
import { currentSymbol, usdCny, rateLive, FALLBACK_USDCNY } from './useTradeState.js'

const USDCNY_API = 'https://open.er-api.com/v6/latest/USD'
const PRICE_API = 'https://data-api.binance.vision/api/v3/ticker/price'
const PAIRS = ['BTCUSDT', 'ETHUSDT', 'SOLUSDT', 'BNBUSDT', 'XRPUSDT']
const FALLBACK_PRICE = {              // 现价不可用时的离线参考值（币安快照）
  BTCUSDT: 79828.01, ETHUSDT: 2507.81, SOLUSDT: 105.55, BNBUSDT: 748.34, XRPUSDT: 1.4126
}
const RETRY_MS = 30000
const FETCH_MS = 12000

export function useBuyQuote() {
  const { t, te } = useI18n()
  const current = currentSymbol
  // 默认 100 USDT：一键买币各渠道的最小限额分别是 10 / 50 / 100 CNY，
  // 数量为 1 时除法币余额外都会被判为低于限额，首次打开看不到可用渠道。
  const amt = ref('100')
  const prices = ref({})
  const priceLive = ref(false)
  const ddOpen = ref(false)
  const lastUpdate = ref('')          // HH:MM:SS，每次成功刷新后更新

  // 下单状态机：idle -> submitting -> success | error
  const orderState = ref('idle')
  const placedOrder = ref(null)       // 后端返回的订单对象
  const orderError = ref('')

  // 在 setup 阶段取一次：placeOrder 是异步函数，里面再调 useRuntimeConfig 会脱离 Nuxt 上下文
  const apiBase = useRuntimeConfig().public.apiBase

  let refreshTimer = null

  const isLive = computed(() => rateLive.value && (current.value === 'USDT' || priceLive.value))
  const meta = computed(() => BUY_META[current.value] || { c: current.value.charAt(0), bg: '#023543' })

  // 单币种 CNY 现价：优先币安实时（× 汇率），缺位时用离线参考值
  function cnyOf(sym) {
    if (sym === 'USDT') return usdCny.value
    let p = prices.value[sym + 'USDT']
    if (!isFinite(p)) p = FALLBACK_PRICE[sym + 'USDT']
    return isFinite(p) ? p * usdCny.value : NaN
  }
  function coinUSDT() {
    return current.value === 'USDT' ? 1 : prices.value[current.value + 'USDT']
  }

  const perUnitCny = computed(() => {
    const u = coinUSDT()
    return isFinite(u) ? u * usdCny.value : NaN
  })
  // 应付金额：数量 ×（USD 单价 × 汇率）。整条链路用 Decimal，
  // 单价先按 8 位对齐后端 buyPrice 的 Round(8)，最后提交前再按分舍入。
  const totalDec = computed(() => {
    const raw = String(amt.value || '').trim()
    const u = coinUSDT()
    if (!/^\d*\.?\d+$/.test(raw) || !isFinite(u) || !isFinite(usdCny.value)) return null
    const cnyPerUnit = money(u).times(usdCny.value).toDecimalPlaces(8, Decimal.ROUND_HALF_UP)
    return money(raw).times(cnyPerUnit)
  })
  const total = computed(() => {
    const d = totalDec.value
    return d ? round2(d).toNumber() : NaN
  })

  const totalText = computed(() => (isFinite(total.value) ? fmtCNY(total.value) : '—'))
  const perUnitText = computed(() => '1 ' + current.value + ' ≈ ¥ ' + (isFinite(perUnitCny.value) ? fmtPerUnit(perUnitCny.value) : '—'))
  const statusText = computed(() => {
    if (isLive.value) {
      const source = t(current.value === 'USDT' ? 'buy.statusLiveRate' : 'buy.statusLivePrice')
      return t('buy.statusUpdated', { source, time: lastUpdate.value })
    }
    return t('buy.statusOffline')
  })

  const list = computed(() => BUY_COINS.map((sym) => {
    const r = cnyOf(sym)
    return { sym, meta: BUY_META[sym], rate: '1 ' + sym + ' ≈ ¥' + (isFinite(r) ? fmtPerUnit(r) : '—') }
  }))

  // 只允许数字与一个小数点
  function sanitize(v) { return v.replace(/[^\d.]/g, '').replace(/(\..*)\./g, '$1') }
  function onAmtInput(e) { amt.value = sanitize(e.target.value) }
  function select(sym) { current.value = sym; ddOpen.value = false }
  function toggleDD() { ddOpen.value = !ddOpen.value }
  function closeDD() { ddOpen.value = false }

  function tick() {
    const rateP = getJSON(USDCNY_API, FETCH_MS).then((j) => {
      const c = Number(j && j.rates && j.rates.CNY)
      if (!isFinite(c) || c <= 0) throw new Error('无 CNY 汇率')
      usdCny.value = c; rateLive.value = true
    }).catch(() => { rateLive.value = false; usdCny.value = FALLBACK_USDCNY })

    const priceP = getJSON(PRICE_API + '?symbols=' + encodeURIComponent(JSON.stringify(PAIRS)), FETCH_MS)
      .then((list) => {
        const m = {}
        ;(Array.isArray(list) ? list : []).forEach((t) => { if (t && t.symbol) m[t.symbol] = Number(t.price) })
        if (Object.keys(m).length < PAIRS.length) throw new Error('部分币种缺价')
        prices.value = m; priceLive.value = true
      }).catch(() => { priceLive.value = false; prices.value = {} })

    Promise.all([rateP, priceP]).then(() => {
      const d = new Date()
      lastUpdate.value = p2(d.getHours()) + ':' + p2(d.getMinutes()) + ':' + p2(d.getSeconds())
      clearTimeout(refreshTimer)
      refreshTimer = setTimeout(tick, RETRY_MS)
    })
  }

  // 下单：POST /v1/c2c/order。数量/金额非法或行情未就绪时返回 false 且不改状态
  // （调用方据此把用户退回表单）。请求失败时写入 orderError，弹窗内可重试。
  async function placeOrder({ token, side, payMethod }) {
    const qty = parseFloat(amt.value)
    if (!isFinite(qty) || qty <= 0) return false
    if (!totalDec.value || totalDec.value.lte(0)) return false

    orderState.value = 'submitting'
    orderError.value = ''
    try {
      const data = await createC2COrder(apiBase, token, {
        asset: current.value,             // 裸币种：BTC / USDT
        side,                             // buy | sell
        quantity: String(qty),
        amount: round2(totalDec.value).toFixed(2),   // 传字符串；Decimal 按分舍入后再序列化
        pay_method: payMethod             // alipay | wechat
      })
      placedOrder.value = data.order
      orderState.value = 'success'
      return true
    } catch (e) {
      // 本层错误是 i18n 键，在这里翻成当前语言；后端原文（非键）原样展示。
      const msg = (e && e.message) || ''
      orderError.value = te(msg) ? t(msg, { status: e && e.status }) : (msg || t('buy.orderFailed'))
      orderState.value = 'error'
      return false
    }
  }

  function resetOrder() {
    orderState.value = 'idle'
    placedOrder.value = null
    orderError.value = ''
  }

  function start() {
    if (typeof fetch === 'undefined') return
    tick()
  }

  function stop() {
    clearTimeout(refreshTimer)
    refreshTimer = null
  }

  onUnmounted(stop)

  return {
    current, amt, ddOpen, isLive, meta,
    total, perUnitCny, totalText, perUnitText, statusText, list,
    orderState, placedOrder, orderError, placeOrder, resetOrder,
    onAmtInput, select, toggleDD, closeDD, start, stop
  }
}
