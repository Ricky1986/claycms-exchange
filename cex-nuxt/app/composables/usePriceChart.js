import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { createChart, ColorType, CrosshairMode } from 'lightweight-charts'
import { getJSON } from '../lib/http.js'
import { apiBase } from '../lib/api.js'
// 币种元信息与汇率状态由 fund-layer 提供（购买卡和走势图共用）
import { BUY_META } from '#fund/utils/fund.js'
import { currentSymbol, usdCny, rateLive } from '#fund/composables/useTradeState.js'

// 价格趋势折线图：
//  - 非 USDT：币安 K 线收盘价（USDT）× 美元→人民币汇率 = 人民币计价
//  - USDT：USD→CNY 历史汇率（经 cex-go /v1/fx/history 透传 Frankfurter/ECB，工作日粒度）
const KLINE_API = 'https://data-api.binance.vision/api/v3/klines'
const RATE_PATH = '/v1/fx/history'
const FETCH_MS = 12000

const UP = '#16c784'
const DOWN = '#ea3943'

// 币种时间范围（K 线周期 / 根数）；labelKey 交给模板按当前语言翻译
const COIN_RANGES = [
  { key: '1D', labelKey: 'buy.chart.range1d', interval: '15m', limit: 96 },
  { key: '1W', labelKey: 'buy.chart.range1w', interval: '1h', limit: 168 },
  { key: '1M', labelKey: 'buy.chart.range1m', interval: '4h', limit: 180 }
]
// 汇率时间范围；key 直接作为 range 参数发给服务端，天数由服务端决定
const RATE_RANGES = [
  { key: '1m', labelKey: 'buy.chart.range1m' },
  { key: '3m', labelKey: 'buy.chart.range3m' },
  { key: '1y', labelKey: 'buy.chart.range1y' }
]

// vue-i18n 的 locale -> lightweight-charts 时间轴用的 BCP 47 标签
function chartLocale(l) {
  if (l === 'en') return 'en-US'
  if (l === 'ur') return 'ur-PK'
  return 'zh-CN'
}

// #rrggbb -> rgba(r,g,b,a)
function hexA(hex, a) {
  const n = parseInt(hex.slice(1), 16)
  return 'rgba(' + ((n >> 16) & 255) + ',' + ((n >> 8) & 255) + ',' + (n & 255) + ',' + a + ')'
}

export function usePriceChart({ chartEl } = {}) {
  const { t, locale } = useI18n()
  const current = currentSymbol
  const rangeIndex = ref(1)   // 0/1/2；币种与汇率两组范围共用同一位置
  const loading = ref(false)
  const error = ref('')
  const hasData = ref(false)

  const meta = computed(() => BUY_META[current.value] || { c: (current.value || '?').charAt(0), bg: '#023543' })
  const isStable = computed(() => current.value === 'USDT')
  const rateText = computed(() => (isFinite(usdCny.value) ? '¥' + usdCny.value.toFixed(4) : '¥—'))

  const ranges = computed(() => (isStable.value ? RATE_RANGES : COIN_RANGES))

  // 底部说明文案：USDT 显示实时汇率，其余标注人民币计价来源
  const footDefault = computed(() => {
    if (isStable.value) {
      const status = t(rateLive.value ? 'buy.chart.liveRate' : 'buy.chart.refRate')
      return t('buy.chart.footUsdt', { rate: rateText.value, status })
    }
    return t('buy.chart.footCny')
  })

  let chart = null
  let series = null
  let rawData = []   // 币种：USDT 收盘价；USDT：已为人民币汇率
  let reqSeq = 0

  function pair() { return current.value + 'USDT' }

  function cnyRate() {
    const r = usdCny.value
    return isFinite(r) && r > 0 ? r : 1
  }

  function plotData() {
    if (isStable.value) return rawData          // 汇率数据已是最终值
    const r = cnyRate()
    return rawData.map((d) => ({ time: d.time, value: d.value * r }))
  }

  function applyColor(data) {
    if (!series || !data || !data.length) return
    const c = data[data.length - 1].value >= data[0].value ? UP : DOWN
    series.applyOptions({ lineColor: c, topColor: hexA(c, 0.25), bottomColor: hexA(c, 0) })
  }

  function render() {
    if (!series) return
    const data = plotData()
    if (!data.length) { series.setData([]); return }
    series.setData(data)
    applyColor(data)
    if (chart) chart.timeScale().fitContent()
  }

  async function loadCoin(my) {
    const r = COIN_RANGES[rangeIndex.value] || COIN_RANGES[1]
    const url = KLINE_API + '?symbol=' + pair() + '&interval=' + r.interval + '&limit=' + r.limit
    const rows = await getJSON(url, FETCH_MS)
    if (my !== reqSeq) return []
    return (Array.isArray(rows) ? rows : [])
      .map((k) => ({ time: Math.floor(Number(k[0]) / 1000), value: Number(k[4]) }))
      .filter((d) => d.time > 0 && isFinite(d.value))
  }

  async function loadRate(my) {
    const r = RATE_RANGES[rangeIndex.value] || RATE_RANGES[1]
    // 运行时才取基址：模块顶层拿不到插件注入的 runtimeConfig 值
    const url = apiBase() + RATE_PATH + '?range=' + r.key
    const j = await getJSON(url, FETCH_MS)
    if (my !== reqSeq) return []
    const rates = j && j.rates ? j.rates : {}
    return Object.keys(rates).sort().map((date) => ({
      time: Math.floor(Date.parse(date + 'T00:00:00Z') / 1000),
      value: Number(rates[date] && rates[date].CNY)
    })).filter((d) => d.time > 0 && isFinite(d.value))
  }

  async function load() {
    const my = ++reqSeq
    error.value = ''
    loading.value = true
    try {
      const data = isStable.value ? await loadRate(my) : await loadCoin(my)
      if (my !== reqSeq) return
      if (!data.length) throw new Error('无数据')
      rawData = data
      hasData.value = true
      render()
    } catch (e) {
      if (my !== reqSeq) return
      hasData.value = false
      error.value = 'buy.chart.error'
    } finally {
      if (my === reqSeq) loading.value = false
    }
  }

  function initChart() {
    if (!chartEl || !chartEl.value) return
    chart = createChart(chartEl.value, {
      autoSize: true,
      // 时间轴的月份 / 日期格式跟随界面语言
      localization: { locale: chartLocale(locale.value) },
      layout: { background: { type: ColorType.Solid, color: 'transparent' }, textColor: '#737b89', fontSize: 11 },
      grid: {
        vertLines: { color: 'rgba(255,255,255,0.04)' },
        horzLines: { color: 'rgba(255,255,255,0.04)' }
      },
      // 纯展示：十字光标隐藏，滚轮缩放 / 拖拽平移 / 坐标轴拖动全部关闭
      crosshair: { mode: CrosshairMode.Hidden },
      handleScroll: false,
      handleScale: false,
      rightPriceScale: { borderColor: 'transparent', scaleMargins: { top: 0.1, bottom: 0.1 } },
      timeScale: { borderColor: 'transparent', timeVisible: true, secondsVisible: false }
    })
    series = chart.addAreaSeries({
      lineColor: UP,
      topColor: hexA(UP, 0.25),
      bottomColor: hexA(UP, 0),
      lineWidth: 2
    })
  }

  function setRange(i) { rangeIndex.value = i }

  // 币种 / 范围变化 → 重新拉取；汇率变化 → 仅币种用缓存数据重算（汇率走势数据独立）
  watch([current, rangeIndex], load)
  watch(usdCny, () => { if (!isStable.value) render() })
  watch(locale, (l) => {
    if (chart) chart.applyOptions({ localization: { locale: chartLocale(l) } })
  })

  onMounted(() => { initChart(); load() })
  onUnmounted(() => {
    if (chart) { try { chart.remove() } catch (e) {} }
    chart = null
    series = null
  })

  return {
    current, rangeIndex, loading, error, hasData, meta, ranges, footDefault, setRange
  }
}
