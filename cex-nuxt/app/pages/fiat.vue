<script setup>
definePageMeta({ title: '法币充提' })
// 法币充值 / 提现（/fiat）：
//   余额与限额   GET  /v1/fiat/account
//   充值         POST /v1/fiat/deposit
//   提现         POST /v1/fiat/withdraw
//   充提记录     GET  /v1/fiat/orders
//
// 演示口径：后端在提交时即时加减 balances 里的 CNY 可用余额，
// 记录状态直接是 completed，不存在审核/到账等待。页面上所有「即时记账」
// 文案都是在说明这一点，不要改成「预计 2 小时到账」这类承诺。
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import DefaultLayout from '../components/DefaultLayout.vue'
import { useAuth } from '../composables/useAuth.js'
import { useAuthModal } from '../composables/useAuthModal.js'
import {
  getFiatAccount, createFiatDeposit, createFiatWithdraw, listFiatOrders
} from '../lib/api.js'
import { fmtCNY, fmtTime } from '../lib/format.js'
import { Decimal, money, round2, floor2 } from '#fund/lib/money.js'

const route = useRoute()
const { state: auth, logout } = useAuth()
const { open: openAuthModal } = useAuthModal()

// ---------- 页面数据 ----------
const DEFAULT_POLICY = {
  asset: 'CNY',
  deposit_min: 10,
  deposit_max: 50000,
  withdraw_min: 10,
  withdraw_max: 50000,
  withdraw_fee: 0,
  methods: ['bank', 'alipay', 'wechat']
}

const tab = ref(route.query.tab === 'withdraw' ? 'withdraw' : 'deposit')
const account = ref({ asset: 'CNY', available: 0, frozen: 0 })
const policy = ref({ ...DEFAULT_POLICY })
const orders = ref([])
const recordFilter = ref('all')

const loading = ref(false)
const error = ref('')
const recordsLoading = ref(false)
const recordsError = ref('')
let gen = 0

function reset() {
  gen++
  account.value = { asset: 'CNY', available: 0, frozen: 0 }
  policy.value = { ...DEFAULT_POLICY }
  orders.value = []
  recordFilter.value = 'all'
  loading.value = false
  error.value = ''
  recordsLoading.value = false
  recordsError.value = ''
}

async function loadRecords(token, my = gen) {
  recordsLoading.value = true
  recordsError.value = ''
  try {
    const data = await listFiatOrders(token)
    if (my !== gen) return
    orders.value = data.orders || []
  } catch (e) {
    if (my !== gen) return
    if (e.status === 401) { logout(); return }
    recordsError.value = e.message || '记录加载失败'
  } finally {
    if (my === gen) recordsLoading.value = false
  }
}

async function load(token) {
  if (!token) { reset(); return }
  const my = ++gen
  loading.value = true
  error.value = ''
  try {
    const data = await getFiatAccount(token)
    if (my !== gen) return
    account.value = data.account || { asset: 'CNY', available: 0, frozen: 0 }
    if (data.policy) policy.value = data.policy
    loading.value = false
    loadRecords(token, my)
  } catch (e) {
    if (my !== gen) return
    // 令牌过期直接回到未登录态，比停在一张报错卡上更容易继续操作。
    if (e.status === 401) { logout(); return }
    error.value = e.message || '加载法币账户失败'
    loading.value = false
  }
}

watch(() => auth.token, (t) => {
  if (t) load(t)
  else reset()
}, { immediate: true })

watch(() => route.query.tab, (v) => {
  if (v === 'deposit' || v === 'withdraw') tab.value = v
})

function retry() { load(auth.token) }

// ---------- 金额与限额 ----------
// 展示仍用 Number；比较、加减和按分舍入都走 Decimal。
// 否则 "1.005" 这类输入会和后端 decimal.Round(2) 判出不同结果（前端 1.00，后端 1.01）。
const availableDec = computed(() => money(account.value.available))
const frozenDec = computed(() => money(account.value.frozen))
const available = computed(() => availableDec.value.toNumber())
const frozen = computed(() => frozenDec.value.toNumber())
const isDeposit = computed(() => tab.value === 'deposit')

const minDec = computed(() => money(isDeposit.value ? policy.value.deposit_min : policy.value.withdraw_min))
const maxDec = computed(() => money(isDeposit.value ? policy.value.deposit_max : policy.value.withdraw_max))
const feeDec = computed(() => (isDeposit.value ? money(0) : money(policy.value.withdraw_fee)))
const minAmount = computed(() => minDec.value.toNumber())
const maxAmount = computed(() => maxDec.value.toNumber())
const fee = computed(() => feeDec.value.toNumber())

// 人民币按分对齐，和后端 decimal.Round(2) 的口径一致。
const amountDec = computed(() => round2(amount.value))
const netDec = computed(() => Decimal.max(0, amountDec.value.minus(feeDec.value)))
const netAmount = computed(() => netDec.value.toNumber())

const amount = ref('')
const payMethod = ref('alipay')
const accountName = ref('')
const accountNo = ref('')
const bankName = ref('')

const quickAmounts = computed(() => {
  const cap = isDeposit.value ? maxDec.value : Decimal.min(maxDec.value, availableDec.value)
  const out = new Map()
  const add = (v) => {
    const d = round2(v)
    if (d.gt(0) && d.gte(minDec.value) && d.lte(cap)) out.set(d.toFixed(2), d.toNumber())
  }
  add(minDec.value)
  for (const v of [1000, 5000, 10000]) add(v)
  add(floor2(cap))
  return [...out.values()].sort((a, b) => a - b)
})

function setAll() {
  const cap = Decimal.min(availableDec.value, maxDec.value)
  if (cap.gte(minDec.value)) amount.value = cap.toFixed(2)
}

// 校验顺序就是提示顺序：金额格式 -> 单笔限额 -> 可用余额 -> 收款账户。
const validation = computed(() => {
  if (!String(amount.value).trim()) return '请输入金额'
  if (amountDec.value.lte(0)) return '金额格式不正确'
  if (amountDec.value.lt(minDec.value)) return `单笔最低 ¥ ${fmtCNY(minAmount.value)}`
  if (amountDec.value.gt(maxDec.value)) return `单笔最高 ¥ ${fmtCNY(maxAmount.value)}`
  if (!isDeposit.value) {
    if (amountDec.value.gt(availableDec.value)) return '可用余额不足'
    if (accountName.value.trim().length < 2) return '请填写收款人姓名'
    if (accountNo.value.trim().length < 4) return '请填写收款账号'
    if (payMethod.value === 'bank' && bankName.value.trim().length < 2) return '请填写开户银行'
  }
  return ''
})
const canSubmit = computed(() => !validation.value && !submitting.value)

const accountNoPlaceholder = computed(() => {
  if (payMethod.value === 'bank') return '银行卡号'
  if (payMethod.value === 'alipay') return '支付宝账号（手机号或邮箱）'
  return '微信号'
})

// ---------- 支付方式 ----------
const METHOD_META = {
  bank: { name: '银行卡', icon: '银' },
  alipay: { name: '支付宝', icon: '支' },
  wechat: { name: '微信支付', icon: '微' }
}
const methods = computed(() => (policy.value.methods || []).map(k => ({
  key: k,
  name: (METHOD_META[k] && METHOD_META[k].name) || k,
  icon: (METHOD_META[k] && METHOD_META[k].icon) || '?'
})))

function methodName(k) {
  return (METHOD_META[k] && METHOD_META[k].name) || k
}
function methodDesc(m) {
  if (isDeposit.value) return '充值通道'
  return m.key === 'bank' ? '提现至银行卡' : '提现至' + m.name
}
function maskAccount(s) {
  const v = String(s || '')
  if (!v) return '—'
  if (v.length <= 8) return v
  return v.slice(0, 4) + '••••' + v.slice(-4)
}

// ---------- 提交 ----------
const submitting = ref(false)
const formError = ref('')
const success = ref(null)   // { order, account, kind }

watch(tab, () => {
  amount.value = ''
  formError.value = ''
})

async function submit() {
  if (!auth.token || !canSubmit.value) return
  formError.value = ''
  submitting.value = true
  try {
    const payload = {
      amount: amountDec.value.toFixed(2),
      pay_method: payMethod.value
    }
    const data = isDeposit.value
      ? await createFiatDeposit(auth.token, payload)
      : await createFiatWithdraw(auth.token, {
        ...payload,
        account_name: accountName.value.trim(),
        account_no: accountNo.value.trim(),
        bank_name: bankName.value.trim()
      })
    if (data.account) account.value = data.account
    if (data.order) orders.value = [data.order, ...orders.value].slice(0, 100)
    success.value = {
      order: data.order,
      account: account.value,
      kind: tab.value
    }
    amount.value = ''
  } catch (e) {
    if (e.status === 401) { logout(); return }
    formError.value = e.message || '提交失败，请稍后重试'
  } finally {
    submitting.value = false
  }
}

function closeSuccess() { success.value = null }

// ---------- 记录展示 ----------
const visibleOrders = computed(() => (
  recordFilter.value === 'all'
    ? orders.value
    : orders.value.filter(o => o.kind === recordFilter.value)
))

function statusName(s) {
  return {
    completed: '已完成',
    pending: '处理中',
    failed: '失败',
    canceled: '已取消'
  }[s] || s
}
function signedAmount(o) {
  return (o.kind === 'deposit' ? '+ ' : '- ') + '¥ ' + fmtCNY(Number(o.amount))
}

// ---------- 生命周期 ----------
function onKeydown(e) {
  if (e.key === 'Escape' && success.value) closeSuccess()
}

onMounted(() => {
  document.addEventListener('keydown', onKeydown)
})
onUnmounted(() => {
  gen++
  document.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <DefaultLayout risk="风险提示：法币充值与提现为演示功能，仅做站内记账，不产生真实资金流动。请勿向任何页面提供的账户进行真实转账。">
    <section class="wrap">
      <div class="fiat-page">
        <div class="fiat-hero">
          <span class="fiat-kicker">FIAT ACCOUNT</span>
          <h1>法币充值 &amp; 提现</h1>
          <p>支持银行卡、支付宝与微信渠道。充值即时进入 CNY 可用余额，提现即时从可用余额扣除。</p>
        </div>

        <div v-if="!auth.token" class="order-card order-center">
          <h2 class="oc-title">请先登录</h2>
          <p class="oc-sub">登录后即可充值、提现并查看 CNY 余额与记录。</p>
          <button class="btn btn-primary btn-block" type="button" @click="openAuthModal('login')">登录</button>
        </div>

        <div v-else-if="loading" class="order-card order-center">
          <span class="order-spin"></span>
          <p class="oc-sub">正在加载法币账户…</p>
        </div>

        <div v-else-if="error" class="order-card order-center">
          <h2 class="oc-title">法币账户加载失败</h2>
          <p class="oc-sub">{{ error }}</p>
          <div class="oc-actions">
            <button class="btn btn-ghost" type="button" @click="retry">重试</button>
          </div>
        </div>

        <div v-else class="fiat-grid">
          <div class="fiat-col">
            <!-- 余额 -->
            <section class="fiat-card fiat-balance">
              <div class="fiat-balance-top">
                <div>
                  <span class="fiat-label">CNY 可用余额</span>
                  <div class="fiat-balance-num mono"><span>¥</span>{{ fmtCNY(available) }}</div>
                  <div class="fiat-balance-sub">
                    冻结 <b class="mono">¥ {{ fmtCNY(frozen) }}</b>
                    <span class="fiat-dot">·</span>
                    账户总额 <b class="mono">¥ {{ fmtCNY(available + frozen) }}</b>
                  </div>
                </div>
                <div class="fiat-balance-cta">
                  <button class="btn btn-sm" :class="isDeposit ? 'btn-primary' : 'btn-ghost'" type="button" @click="tab = 'deposit'">充值</button>
                  <button class="btn btn-sm" :class="!isDeposit ? 'btn-primary' : 'btn-ghost'" type="button" @click="tab = 'withdraw'">提现</button>
                </div>
              </div>
              <p class="fiat-demo-note">
                <span class="dot"></span>
                演示环境：提交即记账，不生成真实收款账号，也不会发生真实转账。
              </p>
            </section>

            <!-- 表单 -->
            <section class="fiat-card">
              <div class="fiat-tabs" role="tablist" aria-label="选择充值或提现">
                <button
                  type="button" :class="{ on: isDeposit }"
                  role="tab" :aria-selected="isDeposit"
                  @click="tab = 'deposit'"
                >充值</button>
                <button
                  type="button" :class="{ on: !isDeposit }"
                  role="tab" :aria-selected="!isDeposit"
                  @click="tab = 'withdraw'"
                >提现</button>
              </div>

              <form class="fiat-form" @submit.prevent="submit">
                <div class="fiat-field">
                  <div class="fiat-field-head">
                    <label for="fiat-amount">金额（CNY）</label>
                    <span v-if="isDeposit" class="fiat-hint">单笔 ¥ {{ fmtCNY(minAmount) }} - {{ fmtCNY(maxAmount) }}</span>
                    <span v-else class="fiat-hint">
                      可用 <b class="mono">¥ {{ fmtCNY(available) }}</b>
                      <button
                        v-if="available >= minAmount" type="button" class="fiat-all"
                        @click="setAll"
                      >全部</button>
                    </span>
                  </div>
                  <div class="fiat-input">
                    <span class="fiat-input-cur">¥</span>
                    <input
                      id="fiat-amount" v-model="amount" type="text" inputmode="decimal"
                      autocomplete="off" placeholder="0.00"
                    />
                    <span class="fiat-ccy">CNY</span>
                  </div>
                  <div v-if="quickAmounts.length" class="fiat-quick">
                    <button v-for="v in quickAmounts" :key="v" type="button" @click="amount = String(v)">
                      ¥ {{ fmtCNY(v) }}
                    </button>
                  </div>
                </div>

                <div class="fiat-field">
                  <div class="fiat-field-head">
                    <span>{{ isDeposit ? '充值渠道' : '提现方式' }}</span>
                  </div>
                  <div class="fiat-methods" role="group" :aria-label="isDeposit ? '充值渠道' : '提现方式'">
                    <button
                      v-for="m in methods" :key="m.key" type="button"
                      class="fiat-method" :class="{ on: payMethod === m.key }"
                      :aria-pressed="payMethod === m.key"
                      @click="payMethod = m.key"
                    >
                      <span class="fiat-method-ic" :class="m.key">{{ m.icon }}</span>
                      <span class="fiat-method-txt">
                        <b>{{ m.name }}</b>
                        <small>{{ methodDesc(m) }}</small>
                      </span>
                    </button>
                  </div>
                </div>

                <div v-if="!isDeposit" class="fiat-field">
                  <div class="fiat-field-head"><span>收款账户</span></div>
                  <div class="fiat-account">
                    <label class="fiat-account-row">
                      <span>姓名</span>
                      <input v-model="accountName" type="text" autocomplete="name" maxlength="32" placeholder="收款人真实姓名" />
                    </label>
                    <label class="fiat-account-row">
                      <span>账号</span>
                      <input v-model="accountNo" type="text" autocomplete="off" maxlength="64" :placeholder="accountNoPlaceholder" />
                    </label>
                    <label v-if="payMethod === 'bank'" class="fiat-account-row">
                      <span>开户行</span>
                      <input v-model="bankName" type="text" autocomplete="off" maxlength="64" placeholder="如 招商银行上海分行" />
                    </label>
                  </div>
                </div>

                <div class="fiat-summary">
                  <div><span>手续费</span><b class="mono">¥ {{ fmtCNY(fee) }}</b></div>
                  <div>
                    <span>{{ isDeposit ? '预计到账' : '实际到账' }}</span>
                    <b class="mono">¥ {{ fmtCNY(netAmount) }}</b>
                  </div>
                </div>

                <p class="fiat-note" :class="{ err: formError || (String(amount).trim() && validation) }">
                  {{ formError || (String(amount).trim() ? validation : (isDeposit ? '提交后立即计入 CNY 可用余额。' : '提交后立即从 CNY 可用余额扣除。')) }}
                </p>

                <button class="btn btn-block fiat-submit" type="submit" :disabled="!canSubmit">
                  {{ submitting ? '提交中…' : (isDeposit ? '确认充值' : '确认提现') }}
                </button>
              </form>
            </section>
          </div>

          <div class="fiat-col">
            <!-- 记录 -->
            <section class="fiat-card fiat-records">
              <div class="fiat-card-head">
                <h2>充提记录</h2>
                <div class="fiat-record-filter" role="group" aria-label="筛选记录类型">
                  <button type="button" :class="{ on: recordFilter === 'all' }" :aria-pressed="recordFilter === 'all'" @click="recordFilter = 'all'">全部</button>
                  <button type="button" :class="{ on: recordFilter === 'deposit' }" :aria-pressed="recordFilter === 'deposit'" @click="recordFilter = 'deposit'">充值</button>
                  <button type="button" :class="{ on: recordFilter === 'withdraw' }" :aria-pressed="recordFilter === 'withdraw'" @click="recordFilter = 'withdraw'">提现</button>
                </div>
              </div>

              <div v-if="recordsLoading && !orders.length" class="fiat-state">
                <span class="order-spin"></span>
                <p>正在加载记录…</p>
              </div>
              <div v-else-if="recordsError" class="fiat-state">
                <p>{{ recordsError }}</p>
                <button class="btn btn-ghost btn-sm" type="button" @click="loadRecords(auth.token)">重试</button>
              </div>
              <div v-else-if="!visibleOrders.length" class="fiat-state">
                <div class="fiat-empty-ic">¥</div>
                <p>{{ orders.length ? '没有该类型的记录。' : '还没有充值或提现记录。' }}</p>
              </div>
              <ul v-else class="fiat-record-list">
                <li v-for="o in visibleOrders" :key="o.order_no">
                  <span class="fiat-record-ic" :class="o.kind">{{ o.kind === 'deposit' ? '↓' : '↑' }}</span>
                  <div class="fiat-record-main">
                    <b>{{ o.kind === 'deposit' ? '充值' : '提现' }} <small>{{ methodName(o.pay_method) }}</small></b>
                    <small class="mono">{{ o.order_no }} · {{ fmtTime(o.created_at) }}</small>
                  </div>
                  <div class="fiat-record-side">
                    <b class="mono" :class="o.kind === 'deposit' ? 'up' : 'down'">{{ signedAmount(o) }}</b>
                    <small>
                      {{ statusName(o.status) }}
                      <template v-if="o.kind === 'withdraw' && o.account_no"> · {{ maskAccount(o.account_no) }}</template>
                    </small>
                  </div>
                </li>
              </ul>
            </section>

            <!-- 说明 -->
            <section class="fiat-card fiat-help">
              <h2>充提说明</h2>
              <ul>
                <li>充值与提现只影响法币账户的 CNY 余额，暂不参与 P2P、一键买币等结算。</li>
                <li>单笔限额：充值 ¥ {{ fmtCNY(policy.deposit_min) }} - {{ fmtCNY(policy.deposit_max) }}，提现 ¥ {{ fmtCNY(policy.withdraw_min) }} - {{ fmtCNY(policy.withdraw_max) }}。</li>
                <li>演示环境提交即完成，不会进入审核，也不会发生真实转账。</li>
                <li>提现手续费当前为 ¥ {{ fmtCNY(policy.withdraw_fee) }}，到账金额等于提现金额。</li>
              </ul>
            </section>
          </div>
        </div>
      </div>
    </section>

    <!-- 提交结果 -->
    <Teleport to="body">
      <Transition name="modal">
        <div v-if="success" class="modal-backdrop" @click.self="closeSuccess">
          <div class="modal-card fiat-modal" role="dialog" aria-modal="true" aria-labelledby="fiat-success-title">
            <button class="modal-close" type="button" aria-label="关闭" @click="closeSuccess">✕</button>
            <div class="fiat-success-ic" :class="success.kind">{{ success.kind === 'deposit' ? '↓' : '↑' }}</div>
            <h2 id="fiat-success-title" class="fiat-modal-title">
              {{ success.kind === 'deposit' ? '充值成功' : '提现申请已提交' }}
            </h2>
            <p class="fiat-modal-sub">演示环境已即时记账，无需等待审核。</p>

            <div class="fiat-success-amount mono">
              ¥ {{ fmtCNY(Number((success.order && success.order.amount) || 0)) }}
            </div>

            <div class="fiat-success-rows">
              <div><span>单号</span><b class="mono">{{ success.order && success.order.order_no }}</b></div>
              <div><span>手续费</span><b class="mono">¥ {{ fmtCNY(Number((success.order && success.order.fee) || 0)) }}</b></div>
              <div><span>当前可用余额</span><b class="mono">¥ {{ fmtCNY(Number((success.account && success.account.available) || 0)) }}</b></div>
            </div>

            <button class="btn btn-primary btn-block" type="button" @click="closeSuccess">完成</button>
            <p class="fiat-modal-foot">可在「充提记录」中查看这笔记录。</p>
          </div>
        </div>
      </Transition>
    </Teleport>
  </DefaultLayout>
</template>
