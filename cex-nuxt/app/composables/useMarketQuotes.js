// 行情页实时行情 —— 币安 WebSocket 实时推送（wss://data-stream.binance.vision/stream）。
// 打开页面先用一次 REST /ticker/24hr 初始化全部现货交易对（低活跃币种如 MATIC/ATOM 的
// miniTicker 流几乎不推送，需用快照兜底），随后订阅每个币种的 <symbol>@miniTicker 做实时更新；
// 断线自动指数退避重连。7 天趋势图用 REST klines 一次性拉取（最近 42 根 4h K 线）。
import { ref, reactive, computed, onMounted, onUnmounted } from 'vue'
import { MARKET_SYMBOLS, TAPE_LIMIT } from '../data/site.js'
import { getJSON } from '../lib/http.js'
import { p2 } from '../lib/format.js'

const WS_BASE = 'wss://data-stream.binance.vision/stream'
const REST_BASE = 'https://data-api.binance.vision/api/v3'
const SPARK_INTERVAL = '4h'   // 4h K 线 × 42 ≈ 最近 7 天
const SPARK_LIMIT = 42
const CONNECT_TIMEOUT = 10000 // 单次 WS 连接看门狗
const MAX_RETRY_MS = 30000    // 最大重连间隔
const WS_FALLBACK_WAIT = 3000 // REST 失败时，改用 WS 累积建表前的等待

const UP = '#16c784'
const DOWN = '#ea3943'

const SYMBOL_SET = {}
MARKET_SYMBOLS.forEach((s) => { SYMBOL_SET[s] = 1 })

function norm(s) { return String(s).toUpperCase().replace(/[^A-Z0-9]/g, '') }

export function useMarketQuotes() {
  const quotes = reactive({})   // symbol -> { price, high, low, quoteVolume, chgPct }
  const sparks = reactive({})   // symbol -> { points, color }
  const filterQ = ref('')       // 前端搜索：输入值归一化后的查询串
  const status = reactive({ text: '正在获取行情…', err: false, ts: '' })

  const symbols = computed(() =>
    MARKET_SYMBOLS.filter((s) => quotes[s])
      .sort((a, b) => quotes[b].quoteVolume - quotes[a].quoteVolume)
  )
  const tapeSymbols = computed(() => symbols.value.slice(0, TAPE_LIMIT))
  const filteredSymbols = computed(() => {
    const q = norm(filterQ.value)
    if (!q) return symbols.value
    return symbols.value.filter((s) => norm(s).indexOf(q) !== -1)
  })
  const noResult = computed(() => {
    if (!norm(filterQ.value)) return false
    if (!symbols.value.length) return false
    return filteredSymbols.value.length === 0
  })

  const sparkLoaded = new Set()
  let ws = null
  let retryMs = 1000
  let reconnectTimer = null
  let openWatch = null
  let fallbackTimer = null
  let lastStamp = 0
  let seeded = false

  function stamp() {
    const d = new Date()
    status.ts = '更新于 ' + p2(d.getHours()) + ':' + p2(d.getMinutes()) + ':' + p2(d.getSeconds())
  }
  function throttledStamp() {
    const now = Date.now()
    if (now - lastStamp >= 1000) { lastStamp = now; stamp() }
  }
  function statusLive() {
    status.text = 'WebSocket 实时推送已连接 · ' + MARKET_SYMBOLS.length + ' 个现货交易对'
    status.err = false
    stamp()
    lastStamp = Date.now()
  }

  function streamURL() {
    return WS_BASE + '?streams=' + MARKET_SYMBOLS.map((s) => s.toLowerCase() + '@miniTicker').join('/')
  }
  function tickerURL() {
    return REST_BASE + '/ticker/24hr?symbols=' + encodeURIComponent(JSON.stringify(MARKET_SYMBOLS))
  }
  function klineURL(sym) {
    return REST_BASE + '/klines?symbol=' + sym + '&interval=' + SPARK_INTERVAL + '&limit=' + SPARK_LIMIT
  }

  // ---------- 7 天趋势 sparkline ----------
  function sparkPoints(vals) {
    const W = 90, H = 26, P = 2
    const min = Math.min.apply(null, vals)
    const max = Math.max.apply(null, vals)
    const range = (max - min) || 1
    const n = vals.length
    const pts = []
    for (let i = 0; i < n; i++) {
      const x = (n === 1 ? 0 : (i / (n - 1))) * W
      const y = H - P - ((vals[i] - min) / range) * (H - 2 * P)
      pts.push(x.toFixed(1) + ',' + y.toFixed(1))
    }
    return pts.join(' ')
  }
  function loadSpark(sym) {
    getJSON(klineURL(sym)).then((k) => {
      if (!Array.isArray(k) || k.length < 2) return
      const closes = k.map((row) => +row[4]) // 收盘价
      const up = closes[closes.length - 1] >= closes[0]
      sparks[sym] = { points: sparkPoints(closes), color: up ? UP : DOWN }
    }).catch(() => { /* 保持占位符 */ })
  }
  function loadAllSparks() {
    MARKET_SYMBOLS.forEach((s) => {
      if (!sparkLoaded.has(s)) { sparkLoaded.add(s); loadSpark(s) }
    })
  }

  // ---------- 建表（响应式：表格/跑马灯由 computed 自动派生，这里只标记就绪） ----------
  function finalizeSeed() {
    if (seeded || !Object.keys(quotes).length) return
    seeded = true
    loadAllSparks()
    if (ws && ws.readyState === 1) statusLive()
  }
  // REST 首次初始化：为所有交易对提供当前快照（低活跃币种也能展示）
  function seedREST() {
    getJSON(tickerURL()).then((list) => {
      if (!Array.isArray(list) || !list.length) throw new Error('空响应')
      list.forEach((t) => {
        quotes[t.symbol] = {
          price: +t.lastPrice,
          high: +t.highPrice,
          low: +t.lowPrice,
          quoteVolume: +t.quoteVolume,
          chgPct: +t.priceChangePercent
        }
      })
      if (Object.keys(quotes).length) {
        status.text = '已加载行情，连接实时推送中…'
        status.err = false
        finalizeSeed()
      }
    }).catch(() => {
      // REST 失败：若 WS 可用，则由 WS 首轮消息累积建表
      status.text = '正在连接 Binance 实时行情…'
      status.err = false
      if (!fallbackTimer) fallbackTimer = setTimeout(buildFromWS, WS_FALLBACK_WAIT)
    })
  }
  function buildFromWS() {
    fallbackTimer = null
    finalizeSeed()
    if (!seeded && ws && ws.readyState === 1 && !fallbackTimer) {
      fallbackTimer = setTimeout(buildFromWS, 2000)
    }
  }

  // ---------- WebSocket ----------
  function handle(ev) {
    const sym = ev.s
    if (!SYMBOL_SET[sym]) return
    const open = +ev.o
    const price = +ev.c
    quotes[sym] = {
      price,
      high: +ev.h,
      low: +ev.l,
      quoteVolume: +ev.q,
      chgPct: open ? (price - open) / open * 100 : 0
    }
    if (!sparkLoaded.has(sym)) { sparkLoaded.add(sym); loadSpark(sym) }
    if (seeded) throttledStamp()
    else if (ws && ws.readyState === 1 && !fallbackTimer) {
      fallbackTimer = setTimeout(buildFromWS, WS_FALLBACK_WAIT)
    }
  }

  function connect() {
    clearTimeout(openWatch)
    clearTimeout(reconnectTimer)
    if (ws) { try { ws.onclose = null; ws.close() } catch (e) {} }
    status.text = seeded ? '实时推送已断开，正在重连…' : '正在连接 Binance 实时行情…'
    status.err = !!seeded

    try { ws = new WebSocket(streamURL()) }
    catch (e) { ws = null; scheduleReconnect(); return }

    ws.onopen = function () {
      retryMs = 1000
      if (seeded) statusLive()
      else if (!Object.keys(quotes).length) status.text = '已连接 Binance 实时行情，接收行情中…'
    }
    ws.onmessage = function (e) {
      let m
      try { m = JSON.parse(e.data) } catch (err) { return }
      handle(m.data || m)
    }
    ws.onclose = function () { ws = null; scheduleReconnect() }
    ws.onerror = function () { try { ws.close() } catch (e) {} }

    // 看门狗：迟迟未建立连接则断开并触发重连
    openWatch = setTimeout(function () {
      if (ws && ws.readyState === 0) { try { ws.close() } catch (e) {} }
    }, CONNECT_TIMEOUT)
  }

  function scheduleReconnect() {
    if (seeded) {
      status.text = '实时推送已断开，' + Math.round(retryMs / 1000) + ' 秒后自动重连（保留最新行情）…'
      status.err = true
    } else if (retryMs >= MAX_RETRY_MS) {
      status.text = '无法连接 Binance 实时行情，当前展示静态示例数据，每 30 秒自动重试…'
      status.err = true
    } else {
      status.text = '连接断开，' + Math.round(retryMs / 1000) + ' 秒后自动重连…'
      status.err = true
    }
    reconnectTimer = setTimeout(connect, retryMs)
    retryMs = Math.min(retryMs * 2, MAX_RETRY_MS)
  }

  onMounted(() => {
    status.text = '正在获取行情…'
    seedREST()
    if (typeof WebSocket === 'undefined') {
      status.text = '当前浏览器不支持 WebSocket，展示行情快照（不实时更新）。'
      return
    }
    connect()
  })

  onUnmounted(() => {
    clearTimeout(openWatch)
    clearTimeout(reconnectTimer)
    clearTimeout(fallbackTimer)
    if (ws) { try { ws.onclose = null; ws.close() } catch (e) {} }
    ws = null
  })

  return { quotes, sparks, filterQ, status, symbols, tapeSymbols, filteredSymbols, noResult }
}
