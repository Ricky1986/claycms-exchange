<script setup>
definePageMeta({ title: '闪兑' })
// 闪兑（/swap）：选两个币种和金额，拿服务端报价，确认后成交。
//
// 两种模式由后端决定（响应里的 mode）：
//   okx   配置了 OKX API Key，报价与成交都走 OKX Convert 私有接口；
//   demo  没有凭据，用 OKX 公开行情报价，只在站内账本记账。
// 报价有 TTL，过期必须重新询价；成交只接受 quote_id，价格以服务端存的那份为准。
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import DefaultLayout from '../components/DefaultLayout.vue'
import SwapCcySelect from '../components/SwapCcySelect.vue'
import { useAuth } from '../composables/useAuth.js'
import { useAuthModal } from '../composables/useAuthModal.js'
import {
  getSwapCurrencies, createSwapQuote, executeSwap, listSwapOrders, getAccount
} from '../lib/api.js'
import { assetMeta } from '../data/site.js'
import { fmtTime } from '../lib/format.js'

const { state: auth, logout } = useAuth()
const { open: openAuthModal } = useAuthModal()

// ---------- 基础状态 ----------
const mode = ref('demo')                 // okx | demo
const currencies = ref([])               // [{ ccy, min, max }]
const currenciesError = ref('')
const loadingCurrencies = ref(true)

const fromCcy = ref('BTC')
const toCcy = ref('USDT')
const amount = ref('')

const balanceMap = ref({})               // ccy -> available
const orders = ref([])
const ordersError = ref('')

const quote = ref(null)
const quoting = ref(false)
const quoteError = ref('')
const nowTick = ref(Date.now())

const submitting = ref(false)
const execError = ref('')
const quoteDead = ref(false)
const showConfirm = ref(false)
const result = ref(null)

let debounceTimer = null
let clockTimer = null
let quoteSeq = 0

// ---------- 派生 ----------
const amountNum = computed(() => Number(amount.value))
const validAmount = computed(() =>
  isFinite(amountNum.value) && amountNum.value > 0 && fromCcy.value !== toCcy.value)

const expiresAtMs = computed(() =>
  quote.value ? new Date(quote.value.expires_at).getTime() : 0)
const expired = computed(() =>
  !quote.value || !expiresAtMs.value || nowTick.value >= expiresAtMs.value)
const secsLeft = computed(() => {
  if (!expiresAtMs.value) return 0
  return Math.max(0, Math.ceil((expiresAtMs.value - nowTick.value) / 1000))
})

const fromBalance = computed(() => balanceMap.value[fromCcy.value])
const toBalanceOf = computed(() => balanceMap.value[toCcy.value])
const toDisplay = computed(() => (quote.value ? fmtAmt(quote.value.to_amount) : '—'))
const rateText = computed(() => (quote.value
  ? '1 ' + quote.value.from_ccy + ' ≈ ' + fmtRate(quote.value.rate) + ' ' + quote.value.to_ccy
  : '—'))

const canSubmit = computed(() => {
  if (!auth.token) return true                 // 未登录时按钮负责拉起登录框
  return !!(quote.value && validAmount.value && !expired.value && !quoteDead.value &&
    !quoting.value && !submitting.value)
})

const balanceRows = computed(() => Object.entries(balanceMap.value)
  .filter(([, v]) => Number(v) > 0)
  .sort((a, b) => a[0].localeCompare(b[0]))
  .slice(0, 10)
  .map(([asset, available]) => ({ asset, available })))

// ---------- 格式化 ----------
function fmtAmt(n) {
  const v = Number(n)
  if (!isFinite(v)) return '—'
  return v.toLocaleString('en-US', { maximumFractionDigits: 8 })
}
function fmtRate(n) {
  const v = Number(n)
  if (!isFinite(v)) return '—'
  return v.toLocaleString('en-US', { maximumFractionDigits: v >= 1 ? 6 : 8 })
}

// 首次进入给一个能看出报价的默认金额
const DEFAULT_AMOUNT = { USDT: '100', USDC: '100', BTC: '0.001', ETH: '0.01', BNB: '0.1', SOL: '0.5' }
function defaultAmount(ccy) { return DEFAULT_AMOUNT[ccy] || '1' }

// ---------- 加载 ----------
async function loadCurrencies() {
  loadingCurrencies.value = true
  currenciesError.value = ''
  try {
    const data = await getSwapCurrencies()
    currencies.value = data.currencies || []
    mode.value = data.mode || 'demo'
    ensurePair()
  } catch (e) {
    currenciesError.value = e.message || '币种加载失败'
  } finally {
    loadingCurrencies.value = false
  }
}

// 默认兑出 BTC，兑入 USDT；列表里没有就退到前两个币种。
function ensurePair() {
  const set = new Set(currencies.value.map(c => c.ccy))
  if (!set.has(fromCcy.value)) {
    fromCcy.value = currencies.value[0] ? currencies.value[0].ccy : 'BTC'
  }
  if (!set.has(toCcy.value) || toCcy.value === fromCcy.value) {
    const pick = currencies.value.find(c => c.ccy === 'USDT' && c.ccy !== fromCcy.value)
      || currencies.value.find(c => c.ccy !== fromCcy.value)
    if (pick) toCcy.value = pick.ccy
  }
  if (!amount.value) amount.value = defaultAmount(fromCcy.value)
}

async function loadBalances() {
  if (!auth.token) { balanceMap.value = {}; return }
  try {
    const data = await getAccount(auth.token)
    const map = {}
    ;(data.balances || []).forEach((b) => { map[b.asset] = Number(b.available) || 0 })
    balanceMap.value = map
  } catch (e) {
    if (e.status === 401) { logout(); balanceMap.value = {} }
  }
}

async function loadOrders() {
  if (!auth.token) { orders.value = []; return }
  ordersError.value = ''
  try {
    const data = await listSwapOrders(auth.token)
    orders.value = data.orders || []
  } catch (e) {
    if (e.status === 401) { logout(); orders.value = []; return }
    ordersError.value = e.message || '记录加载失败'
  }
}

// ---------- 询价 ----------
function scheduleQuote() {
  clearTimeout(debounceTimer)
  quoteError.value = ''
  execError.value = ''
  quoteDead.value = false

  if (!auth.token || !validAmount.value) {
    quote.value = null
    quoting.value = false
    return
  }

  const seq = ++quoteSeq
  debounceTimer = setTimeout(() => fetchQuote(seq), 350)
}

async function fetchQuote(seq) {
  if (!auth.token || !validAmount.value) return
  quoting.value = true
  quoteError.value = ''
  try {
    const data = await createSwapQuote(auth.token, {
      from_ccy: fromCcy.value,
      to_ccy: toCcy.value,
      amount: amount.value
    })
    if (seq !== quoteSeq) return          // 输入已经变了，丢弃旧响应
    quote.value = data.quote
    mode.value = data.mode || mode.value
  } catch (e) {
    if (seq !== quoteSeq) return
    quote.value = null
    if (e.status === 401) {
      logout()
      openAuthModal('login')
      return
    }
    quoteError.value = e.message || '获取报价失败'
  } finally {
    if (seq === quoteSeq) quoting.value = false
  }
}

function refreshQuote() {
  quote.value = null
  quoteError.value = ''
  quoteDead.value = false
  const seq = ++quoteSeq
  fetchQuote(seq)
}

// ---------- 表单交互 ----------
function onAmountInput(e) {
  const clean = String(e.target.value || '')
    .replace(/[^\d.]/g, '')
    .replace(/(\..*)\./g, '$1')
  amount.value = clean
}

function useMax() {
  const b = Number(fromBalance.value)
  if (isFinite(b) && b > 0) amount.value = String(b)
}

function flip() {
  if (fromCcy.value === toCcy.value) return
  const carried = quote.value ? String(quote.value.to_amount) : ''
  const prevFrom = fromCcy.value
  fromCcy.value = toCcy.value
  toCcy.value = prevFrom
  amount.value = carried && Number(carried) > 0 ? carried : defaultAmount(fromCcy.value)
}

function pickFrom(asset) {
  if (asset === fromCcy.value) return
  if (asset === toCcy.value) toCcy.value = fromCcy.value
  fromCcy.value = asset
}

// ---------- 成交 ----------
function onSubmit() {
  if (!auth.token) { openAuthModal('login'); return }
  if (!quote.value || !validAmount.value) return
  if (expired.value) { refreshQuote(); return }
  execError.value = ''
  quoteDead.value = false
  showConfirm.value = true
}

function closeConfirm() {
  if (submitting.value) return
  showConfirm.value = false
  execError.value = ''
}

function refreshFromModal() {
  showConfirm.value = false
  execError.value = ''
  refreshQuote()
}

async function confirmExecute() {
  if (submitting.value || !quote.value) return
  if (expired.value) {
    execError.value = '报价已过期，请刷新后重试'
    quoteDead.value = true
    return
  }

  submitting.value = true
  execError.value = ''
  try {
    const data = await executeSwap(auth.token, quote.value.id)
    result.value = data.order
    showConfirm.value = false
    quote.value = null
    amount.value = defaultAmount(fromCcy.value)
    loadBalances()
    loadOrders()
  } catch (e) {
    if (e.status === 401) {
      logout()
      showConfirm.value = false
      openAuthModal('login')
      return
    }
    const msg = e.message || '闪兑失败'
    execError.value = msg
    if (e.status === 404 || /报价/.test(msg)) quoteDead.value = true
  } finally {
    submitting.value = false
  }
}

function closeResult() {
  result.value = null
}

// ---------- 监听 ----------
watch([fromCcy, toCcy, amount], scheduleQuote)

watch(() => auth.token, (token) => {
  if (token) {
    loadBalances()
    loadOrders()
    scheduleQuote()
  } else {
    balanceMap.value = {}
    orders.value = []
    quote.value = null
  }
})

onMounted(() => {
  loadCurrencies()
  clockTimer = setInterval(() => { nowTick.value = Date.now() }, 250)
  if (auth.token) {
    loadBalances()
    loadOrders()
  }
})

onUnmounted(() => {
  clearTimeout(debounceTimer)
  clearInterval(clockTimer)
})
</script>

<template>
  <DefaultLayout>
    <section class="swap-page wrap">
      <div class="swap-head">
        <div>
          <div class="crumb"><NuxtLink to="/">首页</NuxtLink><span class="sep">/</span><span>闪兑</span></div>
          <h1>闪兑</h1>
          <p class="sub">按实时报价在币种之间一键兑换，无需挂单，报价有效期内确认即成交。</p>
        </div>
      </div>

      <div v-if="currenciesError" class="swap-alert">
        <span>{{ currenciesError }}</span>
        <button type="button" class="btn btn-ghost btn-sm" @click="loadCurrencies">重试</button>
      </div>

      <div class="swap-grid">
        <div class="swap-card">
          <div class="swap-panel">
            <div class="sp-label">
              <span>兑出</span>
              <span v-if="auth.token" class="bal">
                可用 <b>{{ fmtAmt(fromBalance) }}</b> {{ fromCcy }}
                <button v-if="Number(fromBalance) > 0" type="button" class="max-btn" @click="useMax">最大</button>
              </span>
            </div>
            <div class="sp-row">
              <input
                class="sp-input mono"
                type="text"
                inputmode="decimal"
                dir="ltr"
                placeholder="0.00"
                :value="amount"
                aria-label="兑出数量"
                @input="onAmountInput"
              />
              <SwapCcySelect
                v-model="fromCcy"
                :options="currencies"
                :balances="balanceMap"
                :exclude="toCcy"
                label="选择兑出币种"
              />
            </div>
          </div>

          <button type="button" class="swap-arrow" aria-label="交换兑出与兑入币种" @click="flip">⇅</button>

          <div class="swap-panel to">
            <div class="sp-label">
              <span>兑入</span>
              <span v-if="auth.token" class="bal">可用 <b>{{ fmtAmt(toBalanceOf) }}</b> {{ toCcy }}</span>
            </div>
            <div class="sp-row">
              <div class="sp-output mono" :class="{ loading: quoting }">{{ toDisplay }}</div>
              <SwapCcySelect
                v-model="toCcy"
                :options="currencies"
                :balances="balanceMap"
                :exclude="fromCcy"
                label="选择兑入币种"
              />
            </div>
          </div>

          <div v-if="auth.token" class="quote-box">
            <div class="quote-line">
              <span>参考汇率</span>
              <b class="mono">{{ rateText }}</b>
            </div>
            <div class="quote-line">
              <span>报价来源</span>
              <span :class="['src-tag', mode]">{{ mode === 'okx' ? 'OKX Convert' : 'OKX 公开行情' }}</span>
            </div>
            <div class="quote-line">
              <span>报价有效期</span>
              <span v-if="quoting" class="muted">获取中…</span>
              <span v-else-if="quoteDead" class="danger">已失效，请刷新</span>
              <span v-else-if="quote" :class="{ danger: expired }">
                {{ expired ? '已过期，请刷新' : secsLeft + ' 秒' }}
              </span>
              <span v-else class="muted">—</span>
            </div>
            <p v-if="quoteError" class="quote-err">{{ quoteError }}</p>
            <p v-else-if="!quote && !quoting" class="quote-hint">输入金额后自动获取报价</p>
            <button
              v-if="quote && (expired || quoteDead)"
              type="button"
              class="refresh-btn"
              :disabled="quoting"
              @click="refreshQuote"
            >刷新报价</button>
          </div>
          <p v-else class="login-hint">
            登录后可获取实时报价并成交。
            <button type="button" @click="openAuthModal('login')">去登录</button>
          </p>

          <button
            type="button"
            class="btn btn-primary btn-block btn-lg swap-submit"
            :disabled="!canSubmit"
            @click="onSubmit"
          >
            <template v-if="!auth.token">登录并闪兑</template>
            <template v-else-if="submitting">成交中…</template>
            <template v-else-if="quoting">获取报价中…</template>
            <template v-else-if="!quote || expired || quoteDead">请先获取有效报价</template>
            <template v-else>闪兑 {{ fromCcy }} → {{ toCcy }}</template>
          </button>

          <p class="swap-note">
            闪兑按报价一次性成交，价格已包含价差。
          </p>
        </div>

        <aside class="swap-side">
          <div class="side-card">
            <div class="side-head">
              <h3>我的余额</h3>
              <button v-if="auth.token" type="button" class="link-btn" @click="loadBalances">刷新</button>
            </div>
            <template v-if="auth.token">
              <div v-if="!balanceRows.length" class="side-empty">暂无可用余额</div>
              <div v-else class="bal-list">
                <button
                  v-for="b in balanceRows"
                  :key="b.asset"
                  type="button"
                  class="bal-row"
                  :title="'用 ' + b.asset + ' 闪兑'"
                  @click="pickFrom(b.asset)"
                >
                  <span class="ccy-ic" :style="{ background: assetMeta(b.asset).bg }">{{ assetMeta(b.asset).c }}</span>
                  <span class="bal-ccy">{{ b.asset }}</span>
                  <span class="bal-amt mono">{{ fmtAmt(b.available) }}</span>
                </button>
              </div>
            </template>
            <div v-else class="side-empty">
              <NuxtLink to="/coins">登录后查看余额</NuxtLink>
            </div>
          </div>

          <div class="side-card">
            <div class="side-head">
              <h3>最近闪兑</h3>
              <button v-if="auth.token" type="button" class="link-btn" @click="loadOrders">刷新</button>
            </div>
            <p v-if="ordersError" class="side-empty danger">{{ ordersError }}</p>
            <p v-else-if="!auth.token" class="side-empty">登录后查看闪兑记录</p>
            <p v-else-if="!orders.length" class="side-empty">还没有闪兑记录</p>
            <ul v-else class="swap-history">
              <li v-for="o in orders.slice(0, 6)" :key="o.id">
                <div class="sh-line">
                  <span class="ccy-ic sm" :style="{ background: assetMeta(o.from_ccy).bg }">{{ assetMeta(o.from_ccy).c }}</span>
                  <span class="sh-amt mono">{{ fmtAmt(o.from_amount) }} {{ o.from_ccy }} → {{ fmtAmt(o.to_amount) }} {{ o.to_ccy }}</span>
                </div>
                <div class="sh-meta">
                  <span>{{ fmtTime(o.created_at) }}</span>
                  <span class="src-tag" :class="o.source">{{ o.source === 'okx' ? 'OKX' : '演示' }}</span>
                </div>
              </li>
            </ul>
          </div>
        </aside>
      </div>
    </section>

    <!-- 确认弹窗 -->
    <Teleport to="body">
      <Transition name="modal">
        <div v-if="showConfirm && quote" class="modal-backdrop" @click.self="closeConfirm">
          <div class="modal-card confirm-card swap-modal" role="dialog" aria-modal="true" aria-label="确认闪兑">
            <button class="modal-close" type="button" aria-label="关闭" @click="closeConfirm">✕</button>
            <h2 class="cf-title">确认闪兑</h2>

            <div class="swap-confirm-amt">
              <div class="ca-side">
                <span>兑出</span>
                <b class="mono">{{ fmtAmt(quote.from_amount) }} {{ quote.from_ccy }}</b>
              </div>
              <div class="ca-arrow">→</div>
              <div class="ca-side end">
                <span>兑入</span>
                <b class="mono">{{ fmtAmt(quote.to_amount) }} {{ quote.to_ccy }}</b>
              </div>
            </div>

            <div class="cf-rows">
              <div class="cf-row">
                <span class="k">成交汇率</span>
                <span class="v mono">{{ rateText }}</span>
              </div>
              <div class="cf-row">
                <span class="k">报价有效期</span>
                <span class="v" :class="{ danger: expired || quoteDead }">
                  {{ expired || quoteDead ? '已过期' : secsLeft + ' 秒' }}
                </span>
              </div>
            </div>

            <p v-if="execError" class="cf-error">{{ execError }}</p>

            <div class="cf-actions">
              <button type="button" class="btn btn-ghost" :disabled="submitting" @click="closeConfirm">取消</button>
              <button
                v-if="expired || quoteDead"
                type="button"
                class="btn btn-primary"
                :disabled="submitting"
                @click="refreshFromModal"
              >刷新报价</button>
              <button
                v-else
                type="button"
                class="btn btn-primary"
                :disabled="submitting"
                @click="confirmExecute"
              >{{ submitting ? '成交中…' : '确认闪兑' }}</button>
            </div>
          </div>
        </div>
      </Transition>

      <!-- 成交结果 -->
      <Transition name="modal">
        <div v-if="result" class="modal-backdrop" @click.self="closeResult">
          <div class="modal-card confirm-card swap-modal" role="dialog" aria-modal="true" aria-label="闪兑成功">
            <button class="modal-close" type="button" aria-label="关闭" @click="closeResult">✕</button>
            <div class="res-ic">✓</div>
            <h2 class="cf-title res-title">闪兑成功</h2>
            <p class="res-amt mono">{{ fmtAmt(result.from_amount) }} {{ result.from_ccy }} → {{ fmtAmt(result.to_amount) }} {{ result.to_ccy }}</p>
            <div class="cf-rows">
              <div class="cf-row"><span class="k">单号</span><span class="v mono">{{ result.swap_no }}</span></div>
              <div class="cf-row"><span class="k">成交汇率</span><span class="v mono">1 {{ result.from_ccy }} ≈ {{ fmtRate(result.rate) }} {{ result.to_ccy }}</span></div>
              <div class="cf-row"><span class="k">模式</span><span class="v">{{ result.source === 'okx' ? 'OKX 实盘' : '演示（站内记账）' }}</span></div>
              <div v-if="result.okx_trade_id" class="cf-row"><span class="k">OKX 成交号</span><span class="v mono">{{ result.okx_trade_id }}</span></div>
            </div>
            <button type="button" class="btn btn-primary btn-block" @click="closeResult">完成</button>
          </div>
        </div>
      </Transition>
    </Teleport>
  </DefaultLayout>
</template>
