// 交易终端（Exchange2）—— 币安公共行情驱动的 K 线 / 深度 / 盘口 / 成交 + 只读下单面板。
// 图表用 npm 包 lightweight-charts@^4.2.0（API 与内联 v4.2.0 一致）；深度图用原生 canvas。
// 行情流（ticker / depth20 / aggTrade 合并流）与 K 线流各占一条 WebSocket；断线自动重连，
// 并用 REST 兜底刷新（watchdog）+ 20s 深度全量刷新（depthRefreshLoop）。下单仅本地演算 + 演示提示弹窗。
import { ref, reactive, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { createChart, ColorType, CrosshairMode, LineStyle } from 'lightweight-charts'
import { getJSON } from '../lib/http.js'

const REST = 'https://data-api.binance.vision/api/v3'
const WS = 'wss://data-stream.binance.vision:9443'

const SYMBOLS = [
  'BTC/USDT', 'ETH/USDT', 'SOL/USDT', 'BNB/USDT', 'XRP/USDT',
  'ADA/USDT', 'DOGE/USDT', 'AVAX/USDT', 'LINK/USDT', 'LTC/USDT',
  'MATIC/USDT', 'DOT/USDT', 'SHIB/USDT', 'NEAR/USDT', 'ATOM/USDT'
]
const INTERVALS = ['1m', '5m', '15m', '1h', '4h', '1d', '1w']
const IV_LABEL = { '1m': '1分', '5m': '5分', '15m': '15分', '1h': '1小时', '4h': '4小时', '1d': '1天', '1w': '1周' }
const ROWS_PER_SIDE = 10
const TRADE_MAX = 22
const K_LIMIT = 300

function toN(v) { const n = parseFloat(v); return isFinite(n) ? n : 0 }
function decimalsOf(v) { const s = String(v); const i = s.indexOf('.'); if (i < 0) return 0; return Math.min(8, s.length - i - 1) }
function fmt(v, p) { const n = toN(v); if (p == null) p = decimalsOf(v); return n.toFixed(p) }
function fmtPrice(v) { return fmt(v, decimalsOf(v)) }
function fmtTime(ms) {
  const d = new Date(toN(ms))
  const p = (x) => (x < 10 ? '0' + x : x)
  return p(d.getHours()) + ':' + p(d.getMinutes()) + ':' + p(d.getSeconds())
}
const WEEK_CN = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']
function fmtDateTime(ms) {
  const d = new Date(toN(ms))
  const p = (x) => (x < 10 ? '0' + x : x)
  return WEEK_CN[d.getDay()] + ' ' + d.getFullYear() + '-' + p(d.getMonth() + 1) + '-' + p(d.getDate()) + ' ' + p(d.getHours()) + ':' + p(d.getMinutes())
}
function parseSym(display) {
  const [coin, base] = display.split('/')
  return { display, coin, base, bc: (coin + base).toUpperCase() }
}
function resolveInitial(str) {
  const v = String(str || '').trim().toUpperCase()
  if (!v) return 'BTC/USDT'
  const display = v.indexOf('/') !== -1 ? v : v + '/USDT'
  return SYMBOLS.indexOf(display) !== -1 ? display : 'BTC/USDT'
}
function apiUrl(path, params) {
  const url = new URL(REST + path)
  if (params) Object.keys(params).forEach((k) => { if (params[k] != null) url.searchParams.set(k, params[k]) })
  return url.toString()
}

export function useTerminal({ chartEl, depthAskEl, depthBidEl, initialSymbol } = {}) {
  const state = reactive({
    symbol: parseSym(resolveInitial(initialSymbol)),
    interval: '5m',
    mode: 'k',                       // 'k' | 'depth'
    bookView: 'all',                 // 'all' | 'buy' | 'sell'
    orderView: 'cur',                // 'cur' | 'his'
    orderType: 'limit',              // 'limit' | 'market'
    ticker: null,
    topBids: [],
    topAsks: [],
    fullBids: [],
    fullAsks: [],
    trades: [],
    candles: []
  })

  const form = reactive({
    simBase: '10000',
    simCoin: '2',
    buyPrice: '',
    buyQty: '',
    buyVal: '',
    sellPrice: '',
    sellQty: '',
    sellVal: '',
    buySlider: 0,
    sellSlider: 0,
    buyHint: '',
    sellHint: ''
  })
  const priceDirty = reactive({ buy: false, sell: false })

  const conn = reactive({ dot: '', text: '连接中…' })
  const kLegendHtml = ref('')
  const chartLoading = ref(false)
  const symMenuOpen = ref(false)

  // ---------- 图表 / 深度画布句柄（挂载后由 initTvChart 填充） ----------
  let tvChart = null
  let tvCandle = null
  let tvVol = null

  // ---------- WebSocket / 看门狗句柄 ----------
  let wsM = null
  let wsK = null
  let mTok = 0
  let kTok = 0
  let seq = 0    // 行情快照令牌（loadSnapshot）
  let kSeq = 0   // K 线令牌（loadCandles），与快照分开发号，避免互相作废
  let lastM = 0
  let watchdogTimer = null
  let depthTimer = null

  function setConn(dot, text) { conn.dot = dot; conn.text = text }
  function setChartLoading(v) { chartLoading.value = v }

  // ---------- 派生数据 ----------
  const tickerView = computed(() => {
    const t = state.ticker
    if (!t) return { last: '--', chg: '--', high: '--', low: '--', vol: '--', cls: 'muted', bookChg: '' }
    const last = toN(t.c != null ? t.c : t.lastPrice)
    const chg = toN(t.P != null ? t.P : t.priceChangePercent)
    const high = toN(t.h != null ? t.h : t.highPrice)
    const low = toN(t.l != null ? t.l : t.lowPrice)
    const vol = toN(t.v != null ? t.v : t.volume)
    const cls = chg > 0 ? 'up' : chg < 0 ? 'down' : 'muted'
    const sign = chg > 0 ? '+' : ''
    return {
      last: fmt(last),
      chg: sign + fmt(chg, 2) + '%',
      high: fmt(high),
      low: fmt(low),
      vol: fmt(vol, 2),
      cls,
      bookChg: (chg > 0 ? '↗ ' : '↘ ') + sign + fmt(chg, 2) + '%'
    }
  })

  function buildRows(side, arr) {
    const rows = arr.slice(0, ROWS_PER_SIDE)
    let cum = 0
    const built = rows.map((r) => { cum += r[1]; return { p: r[0], q: r[1], cum } })
    const total = cum || 1
    const cls = side === 'ask' ? 'sell' : 'buy'
    const made = built.map((x) => ({
      empty: false,
      cls,
      price: fmtPrice(x.p),
      amount: fmt(x.q, 5),
      cum: fmt(x.cum, 5),
      width: Math.max(2, (x.cum / total) * 100),
      title: '价 ' + fmtPrice(x.p) + '  量 ' + fmt(x.q, 5)
    }))
    const out = []
    const empty = ROWS_PER_SIDE - made.length
    if (side === 'ask') {
      made.reverse()
      for (let i = 0; i < empty; i++) out.push({ empty: true })
      out.push.apply(out, made)
    } else {
      out.push.apply(out, made)
      for (let i = 0; i < empty; i++) out.push({ empty: true })
    }
    return out
  }
  const askRows = computed(() => buildRows('ask', state.topAsks))
  const bidRows = computed(() => buildRows('bid', state.topBids))

  const tradeRows = computed(() => {
    const first = state.trades[0]
    const coinDec = Math.max(4, decimalsOf(String(first && first.price)))
    return state.trades.map((t) => ({
      cls: t.direction === 'BUY' ? 'buy' : 'sell',
      price: fmtPrice(t.price),
      amount: fmt(t.amount, coinDec),
      time: fmtTime(t.time)
    }))
  })

  // ---------- 价格来源 ----------
  function bestAsk() {
    return state.topAsks.length
      ? state.topAsks[0][0]
      : state.ticker ? toN(state.ticker.c != null ? state.ticker.c : state.ticker.lastPrice) : 0
  }
  function bestBid() {
    return state.topBids.length
      ? state.topBids[0][0]
      : state.ticker ? toN(state.ticker.c != null ? state.ticker.c : state.ticker.lastPrice) : 0
  }

  // ---------- 下单表单（本地演算） ----------
  function syncFormPrice() {
    const ask = bestAsk()
    const bid = bestBid()
    if (ask && !priceDirty.buy) form.buyPrice = fmtPrice(ask)
    if (bid && !priceDirty.sell) form.sellPrice = fmtPrice(bid)
  }
  function recalc(side) {
    const limit = state.orderType === 'limit'
    const price = toN(form[side + 'Price'])
    if (side === 'buy') {
      const simBase = toN(form.simBase)
      if (limit) {
        const qty = toN(form.buyQty)
        if (price > 0) {
          const spend = qty * price
          form.buyHint = '预计花费 ' + fmt(spend, 4) + ' USDT'
          form.buySlider = Math.round(Math.min(100, simBase > 0 ? spend / simBase * 100 : 0) / 25) * 25
        } else form.buyHint = ''
      } else {
        const spend = toN(form.buyVal)
        const qty = price > 0 ? spend / price : 0
        form.buyHint = '预计买入 ' + fmt(qty, 6) + ' ' + state.symbol.coin + ' @' + fmtPrice(price)
        form.buySlider = Math.round(Math.min(100, simBase > 0 ? spend / simBase * 100 : 0) / 25) * 25
      }
    } else {
      const simCoin = toN(form.simCoin)
      if (limit) {
        const qty = toN(form.sellQty)
        const proceed = qty * price
        form.sellHint = '预计收到 ' + fmt(proceed, 4) + ' USDT'
        form.sellSlider = Math.round(Math.min(100, simCoin > 0 ? qty / simCoin * 100 : 0) / 25) * 25
      } else {
        const qty = toN(form.sellVal)
        const proceed = qty * price
        form.sellHint = '预计收到 ' + fmt(proceed, 4) + ' USDT @' + fmtPrice(price)
        form.sellSlider = Math.round(Math.min(100, simCoin > 0 ? qty / simCoin * 100 : 0) / 25) * 25
      }
    }
  }
  function sliderPct(side, pct) {
    const limit = state.orderType === 'limit'
    const price = toN(form[side + 'Price'])
    if (side === 'buy') {
      const simBase = toN(form.simBase)
      if (limit) form.buyQty = String(price > 0 ? simBase * pct / 100 / price : 0)
      else form.buyVal = String(simBase * pct / 100)
    } else {
      const simCoin = toN(form.simCoin)
      if (limit) form.sellQty = String(simCoin * pct / 100)
      else form.sellVal = String(simCoin * pct / 100)
    }
    recalc(side)
  }
  function onInput(side, field, e) {
    form[field] = e.target.value
    if (field === (side + 'Price')) priceDirty[side] = true
    recalc(side)
  }
  function onSlider(side, e) {
    const key = side + 'Slider'
    form[key] = +e.target.value
    sliderPct(side, form[key])
  }
  function setOrderType(t) {
    state.orderType = t
    recalc('buy')
    recalc('sell')
  }

  // ---------- 图表（lightweight-charts） ----------
  function tvTime(ms) { return Math.floor(toN(ms) / 1000) }
  function tvCandleOf(c) { return { time: tvTime(c.t), open: c.o, high: c.h, low: c.l, close: c.c } }
  function tvVolOf(c) { return { time: tvTime(c.t), value: c.v, color: c.c >= c.o ? 'rgba(0,178,117,.42)' : 'rgba(241,80,87,.42)' } }
  function syncTimeScale() {
    if (!tvChart) return
    tvChart.timeScale().applyOptions({ timeVisible: true, secondsVisible: false })
  }
  function timeLabel(ms) {
    const d = new Date(toN(ms))
    const p = (x) => (x < 10 ? '0' + x : x)
    const mh = ['1m', '5m', '15m', '1h', '4h'].indexOf(state.interval) !== -1
    return mh
      ? p(d.getHours()) + ':' + p(d.getMinutes())
      : (d.getMonth() + 1) + '/' + p(d.getDate()) + ' ' + p(d.getHours()) + ':' + p(d.getMinutes())
  }
  function onCross(param) {
    const n = state.candles.length
    if (!n) { kLegendHtml.value = ''; return }
    const last = state.candles[n - 1]
    const pc = decimalsOf(String(last.c))
    const barOf = (b) => ' <b class="muted">' + timeLabel(toN(b.time) * 1000) + '</b>'
      + ' 开 <b class="' + (b.open >= b.close ? 'sell' : 'buy') + '">' + fmt(b.open, pc) + '</b>'
      + ' 高 <b class="' + (b.high >= b.close ? 'sell' : 'buy') + '">' + fmt(b.high, pc) + '</b>'
      + ' 低 <b class="' + (b.low <= b.close ? 'buy' : 'sell') + '">' + fmt(b.low, pc) + '</b>'
      + ' 收 <b class="' + (b.close >= b.open ? 'buy' : 'sell') + '">' + fmt(b.close, pc) + '</b>'
      + ' 量 <b>' + fmt(b.volume, 4) + '</b>'
    if (param && param.time !== undefined) {
      const sd = param.seriesData
      if (sd && sd.has(tvCandle)) {
        const b = sd.get(tvCandle)
        if (b) { kLegendHtml.value = barOf(b); return }
      }
    }
    const up = last.c >= last.o
    kLegendHtml.value = ' 现价 <b class="' + (up ? 'buy' : 'sell') + '">' + fmt(last.c, pc) + '</b> · 收盘即最后根K线价'
  }
  function applyKData() {
    if (!tvCandle || !tvVol) return
    tvCandle.setData(state.candles.map(tvCandleOf))
    tvVol.setData(state.candles.map(tvVolOf))
    syncTimeScale()
    if (state.candles.length) tvChart.timeScale().fitContent()
    onCross(null)
  }
  function updateLiveK() {
    if (!tvCandle || !tvVol || state.mode !== 'k' || !state.candles.length) return
    const c = state.candles[state.candles.length - 1]
    tvCandle.update(tvCandleOf(c))
    tvVol.update(tvVolOf(c))
  }
  function initTvChart() {
    if (tvChart || !chartEl || !chartEl.value) return
    tvChart = createChart(chartEl.value, {
      autoSize: true,
      layout: { background: { type: ColorType.Solid, color: '#000000' }, textColor: '#737b89', fontSize: 11 },
      localization: { timeFormatter: (time) => fmtDateTime(toN(time) * 1000) },
      grid: {
        vertLines: { color: 'rgba(255,255,255,.05)' },
        horzLines: { color: 'rgba(255,255,255,.05)' }
      },
      crosshair: {
        mode: CrosshairMode.Normal,
        vertLine: { color: 'rgba(255,255,255,.28)', width: 1, style: LineStyle.Dashed, labelBackgroundColor: '#3a4150' },
        horzLine: { color: 'rgba(255,255,255,.28)', width: 1, style: LineStyle.Dashed, labelBackgroundColor: '#3a4150' }
      },
      rightPriceScale: { borderColor: '#1f1f1f' },
      timeScale: { borderColor: '#1f1f1f', timeVisible: true, secondsVisible: false }
    })
    tvCandle = tvChart.addCandlestickSeries({
      upColor: '#00b275', downColor: '#f15057',
      wickUpColor: '#00b275', wickDownColor: '#f15057',
      borderVisible: false
    })
    tvVol = tvChart.addHistogramSeries({ priceScaleId: '', priceFormat: { type: 'volume' } })
    tvCandle.priceScale().applyOptions({ scaleMargins: { top: 0.08, bottom: 0.22 } })
    tvVol.priceScale().applyOptions({ scaleMargins: { top: 0.80, bottom: 0 } })
    tvChart.subscribeCrosshairMove(onCross)
  }

  // ---------- 深度图（原生 canvas） ----------
  function depthData(rows, side) {
    console.log('运行了depthData()')
    if (!rows.length) return []
    const lim = rows.slice(0, Math.min(rows.length, 90))
    const out = []
    let cum = 0
    if (side === 'ask') {
      for (let i = 0; i < lim.length; i++) { cum += lim[i][1]; out.push({ p: lim[i][0], cum }) }
    } else {
      for (let i = lim.length - 1; i >= 0; i--) { cum += lim[i][1]; out.push({ p: lim[i][0], cum }) }
    }
    console.log('当前数据是：', out)
    return out
  }
  function drawDepthCanvas(cv, side, rows) {
    console.log('运行了drawDepthCanvas()')
    console.log('用这些数据渲染深度图:', rows)
    const box = cv.getBoundingClientRect()
    // 容器 display:none 时量到 0×0，此时绝不能画：Math.max 会把尺寸兜成 40 并写进
    // inline style，之后即便展开也一直量到 40，永久卡成一条窄列。清掉旧尺寸，等下次重绘。
    if (!box.width || !box.height) { cv.style.width = ''; cv.style.height = ''; return }
    const W = Math.max(40, box.width)
    const H = Math.max(40, box.height)
    const dpr = window.devicePixelRatio || 1
    cv.width = W * dpr
    cv.height = H * dpr
    cv.style.width = W + 'px'
    cv.style.height = H + 'px'
    const ctx = cv.getContext('2d')
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
    ctx.clearRect(0, 0, W, H)
    const data = depthData(rows, side)
    console.log('data:',data)
    if (!data.length) {
      ctx.fillStyle = '#737b89'
      ctx.font = '12px sans-serif'
      ctx.fillText('无深度数据', 8, H / 2)
      return
    }
    const padL = 50, padR = 6, padT = 6, padB = 20
    const pw = W - padL - padR
    const ph = H - padT - padB
    const pMin = data[0].p
    const pMax = data[data.length - 1].p
    const cMax = Math.max(data[data.length - 1].cum, 1e-9)
    const X = (p) => padL + (p - pMin) / (pMax - pMin || 1) * pw
    const Y = (c) => padT + ph - (c / cMax) * ph
    ctx.strokeStyle = 'rgba(255,255,255,.05)'
    ctx.fillStyle = '#737b89'
    ctx.font = '10px sans-serif'
    for (let g = 0; g <= 4; g++) {
      const y = padT + ph * g / 4
      ctx.beginPath(); ctx.moveTo(padL, y); ctx.lineTo(padL + pw, y); ctx.stroke()
      ctx.textAlign = 'left'
      ctx.fillText(fmt(cMax * (1 - g / 4), 2), 2, y + 3)
    }
    ctx.textAlign = 'center'
    ctx.fillText(fmtPrice(pMin), padL, H - 6)
    ctx.fillText(fmtPrice(pMax), padL + pw, H - 6)
    // 面积
    ctx.beginPath()
    ctx.moveTo(padL, Y(0))
    for (let i = 0; i < data.length; i++) ctx.lineTo(X(data[i].p), Y(data[i].cum))
    ctx.lineTo(padL + pw, Y(data[data.length - 1].cum))
    ctx.lineTo(padL + pw, padT + ph)
    ctx.lineTo(padL, padT + ph)
    ctx.closePath()
    ctx.fillStyle = side === 'ask' ? 'rgba(241,80,87,.35)' : 'rgba(0,178,117,.35)'
    ctx.fill()
    // 边界线
    ctx.beginPath()
    for (let i = 0; i < data.length; i++) { i ? ctx.lineTo(X(data[i].p), Y(data[i].cum)) : ctx.moveTo(X(data[i].p), Y(data[i].cum)) }
    ctx.strokeStyle = side === 'ask' ? '#f15057' : '#00b275'
    ctx.lineWidth = 1.2
    ctx.stroke()
    cv._data = data
    cv._X = X
    cv._Y = Y
    cv.onmousemove = (e) => {
      const d = cv._data
      if (!d) return
      const r = cv.getBoundingClientRect()
      const idx = Math.round((e.clientX - r.left) / Math.max(1, r.width) * (d.length - 1))
      const it = d[Math.max(0, Math.min(d.length - 1, idx))]
      cv.title = '委托价 ' + fmtPrice(it.p) + '  累计 ' + fmt(it.cum, 4)
    }
    cv.onmouseleave = () => { cv.title = '' }
  }
  function renderDepth() {
    console.log('运行了renderDepth()')
    if (state.mode !== 'depth') return
    if (depthAskEl && depthAskEl.value) drawDepthCanvas(depthAskEl.value, 'ask', state.fullAsks)
    if (depthBidEl && depthBidEl.value) drawDepthCanvas(depthBidEl.value, 'bid', state.fullBids)
  }

  // ---------- 数据加载 / WebSocket ----------
  function applyTicker(d) { state.ticker = d }
  function pushTrade(t) {
    state.trades.unshift(t)
    if (state.trades.length > TRADE_MAX) state.trades.length = TRADE_MAX
  }

  async function loadSnapshot() {
    const my = ++seq
    console.log('[terminal] loadSnapshot', state.symbol.bc)
    const sym = state.symbol.bc
    try {
      const [ticker, depth, trades] = await Promise.all([
        getJSON(apiUrl('/ticker/24hr', { symbol: sym }), 12000),
        getJSON(apiUrl('/depth', { symbol: sym, limit: 500 }), 12000),
        getJSON(apiUrl('/trades', { symbol: sym, limit: TRADE_MAX }), 12000)
      ])
      console.log('访问了depth接口，得到数据：', depth)
      if (my !== seq) return
      state.ticker = ticker
      state.topBids = (depth.bids || []).slice(0, 20).map((x) => [toN(x[0]), toN(x[1])])
      state.topAsks = (depth.asks || []).slice(0, 20).map((x) => [toN(x[0]), toN(x[1])])
      state.fullBids = (depth.bids || []).map((x) => [toN(x[0]), toN(x[1])])
      state.fullAsks = (depth.asks || []).map((x) => [toN(x[0]), toN(x[1])])
      state.trades = (trades || []).map((t) => ({ price: toN(t.price), amount: toN(t.qty), time: toN(t.time), direction: t.isBuyerMaker ? 'SELL' : 'BUY' }))
      syncFormPrice()
    } catch (e) {
      if (my !== seq) return
      console.error('loadSnapshot fail', e)
      setConn('err', 'REST 请求失败，重试中…')
    }
  }

  async function loadCandles() {
    const my = ++kSeq
    console.log('[terminal] loadCandles 运行了', state.symbol.bc, state.interval)
    console.log('[terminal] loadCandles', state.symbol.bc, state.interval)
    setChartLoading(true)
    try {
      const rows = await getJSON(apiUrl('/klines', { symbol: state.symbol.bc, interval: state.interval, limit: K_LIMIT }), 12000)
      if (my !== kSeq) return
      state.candles = (rows || []).map((r) => ({ t: toN(r[0]), o: toN(r[1]), h: toN(r[2]), l: toN(r[3]), c: toN(r[4]), v: toN(r[5]) }))
      applyKData()
    } catch (e) {
      console.error('loadCandles fail', e)
    } finally {
      if (my === kSeq) setChartLoading(false)
    }
  }

  function connectMarket() {
    ++mTok
    const tok = mTok
    const sym = state.symbol.bc.toLowerCase()
    const url = WS + '/stream?streams=' + sym + '@ticker/' + sym + '@depth20@100ms/' + sym + '@aggTrade'
    console.log('[terminal] connectMarket', url)
    try { if (wsM) wsM.close() } catch (e) {}
    let ws
    try { ws = new WebSocket(url) }
    catch (e) { console.error('[terminal] connectMarket WebSocket 失败', e); return }
    wsM = ws
    lastM = Date.now()
    setConn('', '连接行情流…')
    ws.onopen = () => { if (tok === mTok) setConn('ok', '已连接 Binance WSS') }
    ws.onmessage = (ev) => {
      if (tok !== mTok) return
      lastM = Date.now()
      let m
      try { m = JSON.parse(ev.data) } catch (e) { return }
      const d = m && m.data ? m.data : m
      if (!d) return
      if (d.bids || d.asks) {
        if (d.bids) state.topBids = d.bids.map((x) => [toN(x[0]), toN(x[1])])
        if (d.asks) state.topAsks = d.asks.map((x) => [toN(x[0]), toN(x[1])])
        syncFormPrice()
        return
      }
      if (d.e === 'aggTrade' && d.p != null) {
        pushTrade({ price: toN(d.p), amount: toN(d.q), time: toN(d.T), direction: d.m ? 'SELL' : 'BUY' })
        return
      }
      if (d.e === '24hrTicker' || typeof d.P === 'string') applyTicker(d)
    }
    ws.onclose = () => {
      if (tok !== mTok) return
      setConn('err', '行情断开，2s 后重连…')
      setTimeout(() => { if (tok === mTok) connectMarket() }, 2000)
    }
    ws.onerror = () => { try { ws.close() } catch (e) {} }
  }

  function connectKline() {
    ++kTok
    const tok = kTok
    const url = WS + '/ws/' + state.symbol.bc.toLowerCase() + '@kline_' + state.interval
    console.log('[terminal] connectKline', url)
    try { if (wsK) wsK.close() } catch (e) {}
    let ws
    try { ws = new WebSocket(url) }
    catch (e) { console.error('[terminal] connectKline WebSocket 失败', e); return }
    wsK = ws
    ws.onmessage = (ev) => {
      if (tok !== kTok) return
      let m
      try { m = JSON.parse(ev.data) } catch (e) { return }
      const k = m && m.k
      if (!k) return
      const t = toN(k.t)
      const cand = { t, o: toN(k.o), h: toN(k.h), l: toN(k.l), c: toN(k.c), v: toN(k.v) }
      const last = state.candles[state.candles.length - 1]
      if (last && last.t === t) state.candles[state.candles.length - 1] = cand
      else if (!last || t > last.t) {
        state.candles.push(cand)
        if (state.candles.length > K_LIMIT + 40) state.candles.splice(0, state.candles.length - K_LIMIT)
      }
      updateLiveK()
    }
    ws.onclose = () => { if (tok === kTok) setTimeout(connectKline, 2000) }
    ws.onerror = () => { try { ws.close() } catch (e) {} }
  }

  function closeAllWs() {
    ++mTok
    ++kTok
    try { if (wsM) wsM.close() } catch (e) {}
    try { if (wsK) wsK.close() } catch (e) {}
    wsM = null
    wsK = null
  }

  async function watchdog() {
    watchdogTimer = setInterval(async () => {
      if (Date.now() - lastM > 8000) {
        setConn('err', 'WS 暂断，REST 兜底刷新中…')
        try {
          const sym = state.symbol.bc
          const [t, d, tr] = await Promise.all([
            getJSON(apiUrl('/ticker/24hr', { symbol: sym }), 12000),
            getJSON(apiUrl('/depth', { symbol: sym, limit: 500 }), 12000),
            getJSON(apiUrl('/trades', { symbol: sym, limit: TRADE_MAX }), 12000)
          ])
          console.log('访问了depth接口，得到数据：', d)
          state.ticker = t
          state.topBids = (d.bids || []).slice(0, 20).map((x) => [toN(x[0]), toN(x[1])])
          state.topAsks = (d.asks || []).slice(0, 20).map((x) => [toN(x[0]), toN(x[1])])
          state.fullBids = (d.bids || []).map((x) => [toN(x[0]), toN(x[1])])
          state.fullAsks = (d.asks || []).map((x) => [toN(x[0]), toN(x[1])])
          state.trades = (tr || []).map((t) => ({ price: toN(t.price), amount: toN(t.qty), time: toN(t.time), direction: t.isBuyerMaker ? 'SELL' : 'BUY' }))
          syncFormPrice()
        } catch (e) {}
      } else if (state.ticker) {
        setConn('ok', '已连接 Binance WSS')
      }
    }, 5000)
  }

  function depthRefreshLoop() {
    depthTimer = setInterval(async () => {
      if (document.hidden) return
      try {
        const d = await getJSON(apiUrl('/depth', { symbol: state.symbol.bc, limit: 500 }), 12000)
        console.log('访问了depth接口，得到数据：', d)
        state.fullBids = (d.bids || []).map((x) => [toN(x[0]), toN(x[1])])
        state.fullAsks = (d.asks || []).map((x) => [toN(x[0]), toN(x[1])])
        renderDepth()
      } catch (e) {}
    }, 20000)
  }

  // ---------- 交互 ----------
  function setSymbol(display) {
    if (display === state.symbol.display) return
    state.symbol = parseSym(display)
    state.topBids = []
    state.topAsks = []
    state.fullBids = []
    state.fullAsks = []
    state.candles = []
    state.ticker = null
    priceDirty.buy = false
    priceDirty.sell = false
    symMenuOpen.value = false
    closeAllWs()
    lastM = Date.now()
    connectMarket()
    loadSnapshot()
    loadCandles()
    connectKline()
  }
  function changeInterval(iv) {
    if (iv === state.interval) return
    console.log('[terminal] changeInterval', iv)
    state.interval = iv
    loadCandles()
    connectKline()
  }
  function setMode(m) {
    state.mode = m
    if (m === 'k') {
      if (state.candles.length) requestAnimationFrame(() => { if (tvChart) tvChart.timeScale().fitContent() })
      else loadCandles()
      connectKline()
      onCross(null)
    } else {
      setChartLoading(false)
      nextTick(() => renderDepth())   // 等 :class 摘掉 hidden、容器真正参与布局后再量尺寸
      try { if (wsK) wsK.close() } catch (e) {}
      ++kTok
    }
  }
  function setBookView(v) { state.bookView = v }
  function setOrderView(v) { state.orderView = v }
  function toggleSymMenu() { symMenuOpen.value = !symMenuOpen.value }
  function hideSymMenu() { symMenuOpen.value = false }
  function onDocClick(e) { if (!e.target.closest('#symBox')) hideSymMenu() }
  function onResize() { if (state.mode === 'depth') renderDepth() }

  // ---------- 生命周期 ----------
  onMounted(() => {
    document.body.classList.add('terminal-page')
    document.addEventListener('click', onDocClick)
    window.addEventListener('resize', onResize)
    initTvChart()
    connectMarket()
    loadSnapshot()
    loadCandles()
    connectKline()
    watchdog()
    depthRefreshLoop()
  })

  onUnmounted(() => {
    document.body.classList.remove('terminal-page')
    document.removeEventListener('click', onDocClick)
    window.removeEventListener('resize', onResize)
    closeAllWs()
    clearInterval(watchdogTimer)
    clearInterval(depthTimer)
    if (tvChart) { try { tvChart.remove() } catch (e) {} }
    tvChart = null
    tvCandle = null
    tvVol = null
  })

  return {
    state, form, conn, kLegendHtml, chartLoading, symMenuOpen,
    tickerView, askRows, bidRows, tradeRows,
    SYMBOLS, INTERVALS, IV_LABEL,
    setSymbol, changeInterval, setMode, setBookView, setOrderView, setOrderType,
    onInput, onSlider, toggleSymMenu
  }
}
