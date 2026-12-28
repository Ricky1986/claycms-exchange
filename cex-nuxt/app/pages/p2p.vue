<script setup>
definePageMeta({ title: 'P2P 交易' })
// P2P 广告市场（/p2p）：左侧筛选、右侧广告列表，点「买入/卖出」进确认弹窗。
// 广告与商家数据来自后端 /v1/p2p/ads，下单复用 C2C 订单体系：
// 成交后跳转 /order/:orderNo，付款、倒计时和聊天都由已有的订单页承接。
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import DefaultLayout from '../components/DefaultLayout.vue'
import { useAuth } from '../composables/useAuth.js'
import { useAuthModal } from '../composables/useAuthModal.js'
import { listP2PAds, createP2POrder } from '../lib/api.js'
import { fmtCNY, fmtPerUnit } from '../lib/format.js'
import { assetMeta } from '../data/site.js'
import { PAY_METHODS, payName } from '#fund/utils/fund.js'
import { Decimal, money, round2, floor2 } from '#fund/lib/money.js'

const router = useRouter()
const { state: auth } = useAuth()
const { state: authModal, open: openAuthModal } = useAuthModal()

const side = ref('buy')          // 吃单方方向：buy = 我要买入
const asset = ref('BTC')
const payFilter = ref('')
const amountFilter = ref('')
const ads = ref([])
const assets = ref([])
const loading = ref(false)
const error = ref('')
let gen = 0
let amountTimer = null

// ---------- 列表 ----------

// 金额筛选只接受正数；空串或非法值当作未筛选。
function filterAmount() {
  const raw = String(amountFilter.value).trim()
  const n = Number(raw)
  return raw !== '' && Number.isFinite(n) && n > 0 ? raw : ''
}

async function load() {
  const my = ++gen
  loading.value = true
  error.value = ''
  try {
    const data = await listP2PAds({
      asset: asset.value,
      side: side.value,
      pay_method: payFilter.value,
      amount: filterAmount()
    })
    if (my !== gen) return            // 期间又发起了新请求，丢弃这次结果
    ads.value = data.ads || []
    assets.value = data.assets || []
    // 当前选中的币种没有广告时，自动落到第一个有广告的币种（会触发一次重载）。
    if (assets.value.length && !assets.value.includes(asset.value)) {
      asset.value = assets.value[0]
    }
  } catch (e) {
    if (my !== gen) return
    ads.value = []
    error.value = e.message || '广告加载失败'
  } finally {
    if (my === gen) loading.value = false
  }
}

watch([side, asset, payFilter], load)
watch(amountFilter, () => {
  clearTimeout(amountTimer)
  amountTimer = setTimeout(load, 300)   // 边输边筛，别每个字符打一次接口
})

function resetFilters() {
  payFilter.value = ''
  amountFilter.value = ''
  if (assets.value.length && asset.value !== assets.value[0]) asset.value = assets.value[0]
  else load()
}

// ---------- 展示 ----------

function num(n, digits = 8) {
  const v = Number(n)
  if (!Number.isFinite(v)) return '0'
  return v.toLocaleString('zh-CN', { maximumFractionDigits: digits })
}
function priceText(ad) { return fmtPerUnit(Number(ad.price)) }
function fiatText(n) { return fmtCNY(Number(n)) }
function availableText(ad) { return `${num(ad.available)} ${ad.asset}` }
function merchantInitial(ad) { return (ad.merchant.display_name || '商').slice(0, 1) }
function payLabel(key) { return payName(key) }
function isMine(ad) { return !!(auth.user && Number(auth.user.id) === Number(ad.merchant.user_id)) }
function adCta(ad) { return `${ad.side === 'buy' ? '买入' : '卖出'} ${ad.asset}` }
function statsText(ad) {
  const m = ad.merchant
  const parts = []
  if (m.completed_orders > 0) parts.push(`完成 ${m.completed_orders} 单`)
  if (Number(m.completion_rate) > 0) parts.push(`好评 ${Number(m.completion_rate).toFixed(1)}%`)
  if (m.avg_release_minutes > 0) parts.push(`平均 ${m.avg_release_minutes} 分钟放币`)
  return parts.join(' · ')
}

// ---------- 下单弹窗 ----------

const tradingAd = ref(null)
const tradeAmount = ref('')
const tradePay = ref('')
const tradeState = ref('idle')     // idle | submitting | error
const tradeError = ref('')
const pendingAd = ref(null)        // 未登录时记下想下的广告，登录后自动打开

const adMaxDec = computed(() => money(tradingAd.value && tradingAd.value.max_amount))
const adMinDec = computed(() => money(tradingAd.value && tradingAd.value.min_amount))
const adMax = computed(() => adMaxDec.value.toNumber())
const adMin = computed(() => adMinDec.value.toNumber())
// 广告剩余额度换算成法币上限；再与广告自身最高限额取小。向下取到分，前端不比后端多放行。
function adCapOf(ad) {
  if (!ad) return money(0)
  return Decimal.min(money(ad.max_amount), floor2(money(ad.available).times(ad.price)))
}
const adCap = computed(() => adCapOf(tradingAd.value))
// 人民币按分对齐：与后端 Round(2) 的口径一致，避免 1000.555 这类输入在前后端判出不同结果。
const tradeAmountDec = computed(() => round2(tradeAmount.value))
const tradeAmountNum = computed(() => tradeAmountDec.value.toNumber())
// 展示用数量；后端用 amount / price 再算一遍，这里保持同样的 8 位与舍入。
const tradeQuantity = computed(() => {
  if (!tradingAd.value || tradeAmountDec.value.lte(0)) return money(0)
  const p = money(tradingAd.value.price)
  return p.gt(0)
    ? tradeAmountDec.value.dividedBy(p).toDecimalPlaces(8, Decimal.ROUND_HALF_UP)
    : money(0)
})
const quantityText = computed(() => num(tradeQuantity.value.toNumber(), 8))

// 校验顺序即提示顺序：先看有没有输入，再看限额，最后看支付方式。
const validation = computed(() => {
  if (!tradingAd.value) return ''
  if (!String(tradeAmount.value).trim()) return '请输入交易金额'
  if (tradeAmountDec.value.lte(0)) return '金额格式不正确'
  if (tradeAmountDec.value.lt(adMinDec.value)) return `最低限额 ¥ ${fiatText(adMin.value)}`
  if (tradeAmountDec.value.gt(adMaxDec.value)) return `最高限额 ¥ ${fiatText(adMax.value)}`
  if (tradeAmountDec.value.gt(adCap.value)) return `商家剩余额度不足，最多可交易 ¥ ${fiatText(adCap.value.toNumber())}`
  if (!tradePay.value) return '请选择支付方式'
  return ''
})
const canSubmit = computed(() => !validation.value && tradeState.value !== 'submitting')

// 快捷金额：最低 / 中间 / 最高（最高受广告限额与剩余额度共同约束）。
const quickAmounts = computed(() => {
  if (!tradingAd.value || adCap.value.lt(adMinDec.value)) return []
  const out = new Map()
  const add = (d) => {
    const v = round2(d)
    out.set(v.toFixed(2), v.toNumber())
  }
  add(adMinDec.value)
  const mid = round2(Decimal.add(adMinDec.value, adCap.value).div(2))
  if (mid.gt(adMinDec.value) && mid.lt(adCap.value)) add(mid)
  if (adCap.value.gt(adMinDec.value)) add(adCap.value)
  return [...out.values()]
})
function quickLabel(v) {
  if (quickAmounts.value.length === 1) return `¥ ${fiatText(v)}`
  if (Math.abs(v - adMin.value) < 0.01) return '最低'
  if (Math.abs(v - adCap.value.toNumber()) < 0.01) return '最高'
  return '中间'
}
function setQuick(v) { tradeAmount.value = String(v) }

function openTrade(ad) {
  if (isMine(ad)) return
  if (!auth.token) {
    pendingAd.value = ad
    openAuthModal('login')
    return
  }
  tradingAd.value = ad
  tradeState.value = 'idle'
  tradeError.value = ''
  tradePay.value = (ad.pay_methods && ad.pay_methods[0]) || ''
  // 筛选金额恰好落在广告限额内时直接带进弹窗，省得用户再输一次。
  const raw = filterAmount()
  const cap = adCapOf(ad)
  const f = money(raw)
  const inRange = raw !== '' && f.gte(money(ad.min_amount)) && f.lte(cap)
  tradeAmount.value = inRange ? round2(raw).toFixed(2) : money(ad.min_amount).toFixed(2)
}

function closeTrade() {
  if (tradeState.value === 'submitting') return   // 请求中不让关，避免用户以为没下成
  tradingAd.value = null
  tradeState.value = 'idle'
  tradeError.value = ''
}

async function submitTrade() {
  if (!tradingAd.value || !canSubmit.value) return
  tradeState.value = 'submitting'
  tradeError.value = ''
  try {
    const data = await createP2POrder(auth.token, {
      ad_id: tradingAd.value.id,
      amount: tradeAmountDec.value.toFixed(2),
      pay_method: tradePay.value
    })
    const no = data.order && data.order.order_no
    tradingAd.value = null
    if (no) router.push('/order/' + no)
    else load()
  } catch (e) {
    tradeState.value = 'error'
    tradeError.value = e.message || '下单失败，请稍后重试'
    // 额度不足 / 广告下架时刷新列表，让用户看到最新数据。
    load()
  }
}

// 用户改金额或支付方式后，上一轮的错误提示就该消失，不要一直挂着。
watch([tradeAmount, tradePay], () => {
  if (tradeState.value === 'error') {
    tradeState.value = 'idle'
    tradeError.value = ''
  }
})

// 未登录点下单 -> 登录成功 -> 自动把确认弹窗打开。
watch(() => auth.token, (t) => {
  if (t && pendingAd.value) {
    const ad = pendingAd.value
    pendingAd.value = null
    openTrade(ad)
  }
  if (!t && tradingAd.value) tradingAd.value = null
})

// 用户关掉登录框却没登录时，丢弃刚才记住的广告，避免以后在别处登录时莫名弹出下单框。
watch(() => authModal.open, (isOpen) => {
  if (!isOpen && !auth.token) pendingAd.value = null
})

function onKey(e) {
  if (e.key === 'Escape' && tradingAd.value) closeTrade()
}

onMounted(() => {
  load()
  document.addEventListener('keydown', onKey)
})
onUnmounted(() => {
  clearTimeout(amountTimer)
  document.removeEventListener('keydown', onKey)
})
</script>

<template>
  <DefaultLayout risk="风险提示：P2P 交易由买卖双方线下转账完成，请认准平台认证商家，谨防诈骗。">
    <section class="wrap">
      <div class="p2p-page">
        <div class="p2p-hero">
          <span class="p2p-kicker">PEER TO PEER</span>
          <h1>P2P 交易</h1>
          <p>与认证商家点对点买卖数字资产，支持支付宝和微信。法币转账在平台外完成，平台不托管您的资金。</p>
        </div>

        <section class="p2p-panel">
          <div class="p2p-top">
            <div class="p2p-sides" role="tablist" aria-label="交易方向">
              <button
                type="button" class="buy" :class="{ on: side === 'buy' }"
                role="tab" :aria-selected="side === 'buy'"
                @click="side = 'buy'"
              >买入</button>
              <button
                type="button" class="sell" :class="{ on: side === 'sell' }"
                role="tab" :aria-selected="side === 'sell'"
                @click="side = 'sell'"
              >卖出</button>
            </div>
            <div class="p2p-tip"><span class="dot"></span>广告来自平台认证商家</div>
          </div>

          <div class="p2p-filterbar">
            <div class="p2p-assets" role="group" aria-label="选择币种">
              <button
                v-for="a in assets" :key="a" type="button"
                :class="{ on: a === asset }" :aria-pressed="a === asset"
                @click="asset = a"
              >
                <span class="p2p-coin" :style="{ background: assetMeta(a).bg }">{{ assetMeta(a).c }}</span>
                <span>{{ a }}</span>
              </button>
            </div>

            <div class="p2p-filters">
              <label class="p2p-amount">
                <span>¥</span>
                <input
                  v-model="amountFilter" type="text" inputmode="decimal"
                  placeholder="输入金额筛选" aria-label="按金额筛选广告"
                />
              </label>
              <div class="p2p-pays" role="group" aria-label="支付方式">
                <button type="button" :class="{ on: payFilter === '' }" :aria-pressed="payFilter === ''" @click="payFilter = ''">全部</button>
                <button
                  v-for="m in PAY_METHODS" :key="m.key" type="button"
                  :class="{ on: payFilter === m.key }" :aria-pressed="payFilter === m.key"
                  @click="payFilter = payFilter === m.key ? '' : m.key"
                >{{ m.name }}</button>
              </div>
            </div>
          </div>

          <div class="p2p-listhead">
            <span>{{ side === 'buy' ? '商家出售' : '商家求购' }}</span>
            <span v-if="!loading && !error">共 {{ ads.length }} 条广告</span>
          </div>

          <div v-if="loading" class="p2p-state">
            <span class="order-spin"></span>
            <p>正在加载广告…</p>
          </div>

          <div v-else-if="error" class="p2p-state">
            <h2>广告加载失败</h2>
            <p>{{ error }}</p>
            <button class="btn btn-ghost" type="button" @click="load">重试</button>
          </div>

          <div v-else-if="!ads.length" class="p2p-state">
            <div class="p2p-empty-ic">∅</div>
            <h2>暂无符合条件的广告</h2>
            <p>换个币种、支付方式或金额区间试试。</p>
            <button class="btn btn-ghost" type="button" @click="resetFilters">重置筛选</button>
          </div>

          <div v-else class="p2p-list">
            <article v-for="ad in ads" :key="ad.id" class="p2p-ad">
              <div class="p2p-merchant">
                <span class="p2p-avatar">{{ merchantInitial(ad) }}</span>
                <div class="p2p-merchant-body">
                  <div class="p2p-merchant-name">
                    <span class="p2p-merchant-text">{{ ad.merchant.display_name }}</span>
                    <span class="p2p-badge">认证商家</span>
                  </div>
                  <div class="p2p-merchant-stats">{{ statsText(ad) || '新商家' }}</div>
                </div>
              </div>

              <div class="p2p-price">
                <span class="p2p-k">单价</span>
                <strong class="mono">¥ {{ priceText(ad) }}</strong>
                <span class="p2p-sub">CNY / {{ ad.asset }}</span>
              </div>

              <div class="p2p-limit">
                <span class="p2p-k">限额</span>
                <span class="mono">¥ {{ fiatText(ad.min_amount) }} - {{ fiatText(ad.max_amount) }}</span>
                <span class="p2p-sub">可用 {{ availableText(ad) }}</span>
              </div>

              <div class="p2p-pays-cell">
                <span class="p2p-k">支付方式</span>
                <div class="p2p-pay-tags">
                  <span v-for="p in ad.pay_methods" :key="p" class="p2p-pay-tag" :class="p">{{ payLabel(p) }}</span>
                </div>
              </div>

              <div class="p2p-action">
                <button
                  type="button"
                  class="btn p2p-cta"
                  :class="ad.side === 'buy' ? 'btn-buy' : 'btn-sell'"
                  :disabled="isMine(ad)"
                  @click="openTrade(ad)"
                >{{ isMine(ad) ? '我的广告' : adCta(ad) }}</button>
              </div>
            </article>
          </div>
        </section>

        <p class="p2p-footnote">
          提示：请只在平台生成的订单内与商家沟通和转账，不要接受商家提出的平台外交易或私下转账要求。
        </p>
      </div>
    </section>

    <!-- 下单确认弹窗。壳子复用全局 .modal-backdrop / .modal-card / .modal-close。 -->
    <Teleport to="body">
      <Transition name="modal">
        <div v-if="tradingAd" class="modal-backdrop" @click.self="closeTrade">
          <div class="modal-card p2p-modal" role="dialog" aria-modal="true" aria-label="P2P 下单确认">
            <button class="modal-close" type="button" aria-label="关闭" @click="closeTrade">✕</button>

            <div class="p2p-modal-head">
              <span class="p2p-modal-tag" :class="tradingAd.side">{{ tradingAd.side === 'buy' ? '买入' : '卖出' }}</span>
              <h2>{{ tradingAd.asset }} <span>/ CNY</span></h2>
              <p>商家 {{ tradingAd.merchant.display_name }} · 单价 <b class="mono">¥ {{ priceText(tradingAd) }}</b></p>
            </div>

            <div class="p2p-modal-rows">
              <div class="p2p-modal-row"><span>限额</span><b class="mono">¥ {{ fiatText(tradingAd.min_amount) }} - {{ fiatText(tradingAd.max_amount) }}</b></div>
              <div class="p2p-modal-row"><span>可用额度</span><b class="mono">{{ availableText(tradingAd) }}</b></div>
            </div>

            <label class="p2p-modal-label" for="p2p-trade-amount">交易金额（CNY）</label>
            <div class="p2p-input">
              <span>¥</span>
              <input
                id="p2p-trade-amount" v-model="tradeAmount"
                type="text" inputmode="decimal" autocomplete="off"
              />
            </div>
            <div class="p2p-quick">
              <button v-for="(v, i) in quickAmounts" :key="i" type="button" @click="setQuick(v)">
                {{ quickLabel(v) }}
              </button>
            </div>

            <div class="p2p-calc">
              <div class="p2p-calc-row">
                <span>{{ tradingAd.side === 'buy' ? '预计获得' : '预计出售' }}</span>
                <b class="mono">{{ quantityText }} {{ tradingAd.asset }}</b>
              </div>
              <div class="p2p-calc-row">
                <span>{{ tradingAd.side === 'buy' ? '您将支付' : '您将收到' }}</span>
                <b class="mono">¥ {{ fiatText(tradeAmountNum) }}</b>
              </div>
            </div>

            <div class="p2p-modal-label">支付方式</div>
            <div class="p2p-pay-pick">
              <button
                v-for="p in tradingAd.pay_methods" :key="p" type="button"
                :class="{ on: tradePay === p }" :aria-pressed="tradePay === p"
                @click="tradePay = p"
              >{{ payLabel(p) }}</button>
            </div>

            <p v-if="validation && String(tradeAmount).trim()" class="p2p-modal-note err">{{ validation }}</p>
            <p v-else-if="tradeError" class="p2p-modal-note err">{{ tradeError }}</p>
            <p v-else class="p2p-modal-note">下单后请在 30 分钟内完成法币转账，超时订单会自动关闭。</p>

            <button
              class="btn btn-block p2p-submit"
              :class="tradingAd.side === 'buy' ? 'btn-buy' : 'btn-sell'"
              type="button"
              :disabled="!canSubmit"
              @click="submitTrade"
            >{{ tradeState === 'submitting' ? '下单中…' : (tradingAd.side === 'buy' ? '确认买入' : '确认卖出') }}</button>
            <p class="p2p-modal-foot">平台不托管法币，请确认收款方信息后再转账。</p>
          </div>
        </div>
      </Transition>
    </Teleport>
  </DefaultLayout>
</template>
