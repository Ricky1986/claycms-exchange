<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useBuyQuote } from '../composables/useBuyQuote.js'
import { useBuyChannels } from '../composables/useBuyChannels.js'
import { PAY_METHODS } from '../utils/fund.js'
import { createBuyOrder } from '../lib/buy.js'
import { fmtCNY } from '../lib/format.js'
import { adapterOf } from '../adapters/index.js'
import { LOCALES, dirOf } from '../i18n/index.js'
// 宿主契约：登录态与登录弹窗由使用方提供。
// 注意 Nuxt 里 ~ 始终指向「使用方」的 srcDir，不指向 layer 自己。
import { useAuth } from '~/composables/useAuth.js'
import { useAuthModal } from '~/composables/useAuthModal.js'

const {
  current, amt, ddOpen, isLive, meta,
  total, totalText, perUnitText, statusText, list,
  orderState, placedOrder, orderError, placeOrder, resetOrder,
  onAmtInput, select, toggleDD, closeDD, start
} = useBuyQuote()

const router = useRouter()
const { t, te, locale } = useI18n()
const { state: auth } = useAuth()
const { open: openAuthModal } = useAuthModal()
const pendingAfterLogin = ref(false)     // 因未登录被挡下的下单意图
const apiBase = useRuntimeConfig().public.apiBase

// 多渠道报价：买币侧走 /v1/buy/*，卖出仍沿用原来的 C2C 下单流程。
const {
  channels, selectedChannel, selectedAdapter, loading: quotesLoading,
  error: quotesError, refresh: refreshQuotes, selectChannel
} = useBuyChannels({ asset: current, quantity: amt, token: computed(() => auth.token) })

// 语言切换：只改 locale，<html lang> 与 localStorage 由宿主插件统一处理
function setLang(key) { locale.value = key }
// 卡片外层由宿主设 dir（见 .buy-wrap）；弹窗 Teleport 到 body，方向要自己带上
const dir = computed(() => dirOf(locale.value))
// 支付渠道图标：中文用「支 / 微」，英文界面换成 A / W
function payIcon(m) { return locale.value === 'en' ? (m.icEn || m.ic) : m.ic }

// 下单成功后的跳转前缀由宿主配置（runtimeConfig.public.orderPath）
const orderPath = String(useRuntimeConfig().public.orderPath || '/order/')

// 买入 / 卖出切换（原型：仅切换文案与高亮，不含真实卖出逻辑）
const side = ref('buy')

// 支付方式（与后端 c2c_orders.pay_method 的取值一一对应，默认支付宝）
const pay = ref('alipay')
const payOpen = ref(false)
const payRef = ref(null)
const payMethod = computed(() => PAY_METHODS.find(m => m.key === pay.value) || PAY_METHODS[0])
function togglePay() { payOpen.value = !payOpen.value }
function selectPay(key) { pay.value = key; payOpen.value = false }
function closePay() { payOpen.value = false }

// 确认交易弹窗
const showConfirm = ref(false)
const payLabel = computed(() => t('buy.payLabel', { name: t(payMethod.value.nameKey) }))

const isBuy = computed(() => side.value === 'buy')
// 已登录且报价明确不可用时禁用提交；未登录仍可点，由登录弹窗接管。
const submitDisabled = computed(() => {
  if (!isBuy.value || !auth.token) return false
  if (quotesLoading.value) return false
  return !!selectedChannel.value && !selectedChannel.value.enabled
})

// ---------- 支付渠道展示 ----------
// 图标与名称来自前端 adapter 注册表，报价（价格/费率/限额/原因）来自后端。
function channelIcon(a) { return locale.value === 'en' ? (a?.icEn || a?.ic || '?') : (a?.ic || '?') }
function channelName(ch) {
  if (!ch) return ''
  return ch.meta?.labelKey ? t(ch.meta.labelKey) : ch.key
}
function tagOf(ch) { return ch?.mode === 'p2p' ? t('buy.modeP2P') : t('buy.modeInstant') }
function reasonText(ch) {
  const reason = ch?.reason
  if (!reason) return ''
  const key = 'buy.reason.' + reason
  if (!te(key)) return t('buy.reason.unavailable')
  return t(key, {
    min: Number(ch.min_amount || 0).toLocaleString('zh-CN'),
    max: Number(ch.max_amount || 0).toLocaleString('zh-CN')
  })
}
function channelSub(ch) {
  if (!ch) return ''
  return ch.enabled ? t(ch.meta.descKey) : (reasonText(ch) || t('buy.reason.unavailable'))
}
const quotesErrorText = computed(() => {
  const msg = quotesError.value
  if (!msg) return ''
  return te(msg) ? t(msg, { status: 0 }) : msg
})

// 渠道下拉：与币种/支付方式下拉互斥，点击外部或 Escape 关闭。
const chanOpen = ref(false)
const chanRef = ref(null)
function toggleChan() { chanOpen.value = !chanOpen.value }
function pickChannel(key) { selectChannel(key); chanOpen.value = false }
function closeChan() { chanOpen.value = false }

// 实付金额以渠道报价为准：P2P 用广告价加手续费，其他渠道用后端算出的 pay_total。
// 报价还没回来时回落到本地行情估算，避免输入过程中金额闪烁成空。
const payTotalNum = computed(() => {
  const q = selectedChannel.value
  if (isBuy.value && q && Number(q.pay_total) > 0) return Number(q.pay_total)
  return total.value
})
const payTotalText = computed(() => (isFinite(payTotalNum.value) ? fmtCNY(payTotalNum.value) : totalText.value))
const feeText = computed(() => {
  const q = selectedChannel.value
  if (!isBuy.value || !q || q.pay_total === undefined) return '—'
  const fee = Number(q.fee || 0)
  if (!fee) return t('buy.feeFree')
  const rate = (Number(q.fee_rate || 0) * 100).toLocaleString('zh-CN', { maximumFractionDigits: 2 })
  return t('buy.feeValue', { fee: fmtCNY(fee), rate })
})
const etaText = computed(() => {
  const q = selectedChannel.value
  if (!isBuy.value) return t('buy.payWindowValue')
  if (q && q.mode === 'p2p') return t('buy.etaP2P', { minutes: q.eta_minutes || 15 })
  return t('buy.etaInstant')
})

// 弹窗金额两行：第一行固定是币、第二行固定是法币，仅标签随买卖方向变
const coinText = computed(() => {
  const q = selectedChannel.value
  const qty = isBuy.value && q && Number(q.quantity) > 0 ? Number(q.quantity) : parseFloat(amt.value)
  return (isFinite(qty) ? qty : amt.value) + ' ' + current.value
})
const fiatText = computed(() => payTotalText.value + ' CNY')

// 成功弹窗：站内余额 / 银行卡 / 第三方渠道都在这里确认成交，
// P2P 不同——它创建的是待付款 C2C 订单，直接跳订单详情页。
const showSuccess = ref(false)
const successOrder = ref(null)
const successChannelName = computed(() => {
  const o = successOrder.value
  if (!o) return ''
  const a = adapterOf(o.channel)
  return (a.labelKey && t(a.labelKey)) || o.channel
})
const successPaid = computed(() => (successOrder.value ? fmtCNY(Number(successOrder.value.pay_total || 0)) + ' CNY' : ''))
const successFee = computed(() => {
  const o = successOrder.value
  if (!o) return ''
  const fee = Number(o.fee || 0)
  return fee ? fmtCNY(fee) + ' CNY' : t('buy.feeFree')
})
const successQty = computed(() => (successOrder.value ? successOrder.value.quantity + ' ' + successOrder.value.asset : ''))
function closeSuccess() { showSuccess.value = false; successOrder.value = null }

// 点击外部 / Escape 关闭下拉
const unitRef = ref(null)
function onDocClick(e) {
  if (unitRef.value && !unitRef.value.contains(e.target)) closeDD()
  if (payRef.value && !payRef.value.contains(e.target)) closePay()
  if (chanRef.value && !chanRef.value.contains(e.target)) closeChan()
}
function onKey(e) { if (e.key === 'Escape') { closeDD(); closePay(); closeChan(); cancelTrade() } }
onMounted(() => {
  document.addEventListener('click', onDocClick)
  document.addEventListener('keydown', onKey)
  start()
})
onUnmounted(() => {
  document.removeEventListener('click', onDocClick)
  document.removeEventListener('keydown', onKey)
})

function onSubmit(e) {
  e.preventDefault()
  const n = parseFloat(amt.value)
  if (!isFinite(n) || n <= 0) return
  // 已登录且渠道明确不可用（余额不足 / 超出限额）：提示已经挂在渠道下方，
  // 不再打开确认弹窗，避免用户点了「下单」才发现不能付。
  if (submitDisabled.value) return
  resetOrder()                       // 每次打开都从 idle 开始，清掉上一次的成功/失败态
  showConfirm.value = true
}
function cancelTrade() { showConfirm.value = false; resetOrder() }

async function confirmTrade() {
  if (orderState.value === 'submitting') return      // 防连点（按钮同时 disabled）

  if (!auth.token) {                                 // 未登录：转去登录，登录后需再点一次
    showConfirm.value = false
    pendingAfterLogin.value = true
    openAuthModal('login')
    return
  }

  if (isBuy.value) {
    const quote = selectedChannel.value
    if (!quote || (!quote.enabled && quote.reason !== 'login')) return

    orderState.value = 'submitting'
    orderError.value = ''
    try {
      // 渠道差异交给前端 adapter：P2P 会额外带 ad_id / amount / pay_method。
      const payload = selectedAdapter.value.createPayload({
        asset: current.value,
        quantity: parseFloat(amt.value),
        quote
      })
      const data = await createBuyOrder(apiBase, auth.token, payload)
      orderState.value = 'success'

      if (data.redirect) {
        // P2P：订单已创建，去详情页付款；不展示成功弹窗（订单还没完成）。
        showConfirm.value = false
        resetOrder()
        router.push(data.redirect)
        return
      }

      successOrder.value = data.order
      showConfirm.value = false
      resetOrder()
      showSuccess.value = true
      refreshQuotes()                 // 余额/额度变了，重新拉一轮报价
    } catch (e) {
      const msg = (e && e.message) || ''
      orderError.value = te(msg) ? t(msg, { status: e && e.status }) : (msg || t('buy.orderFailed'))
      orderState.value = 'error'
    }
    return
  }

  // 卖出：沿用原 C2C 流程（支付宝 / 微信，线下转账后放币）。
  const ok = await placeOrder({ token: auth.token, side: side.value, payMethod: pay.value })
  if (!ok) {
    // 数量/行情未就绪（orderState 仍是 idle）→ 退回表单；接口报错则留在弹窗里原地重试
    if (orderState.value === 'idle') showConfirm.value = false
    return
  }

  // 成功：关掉弹窗清干净状态，直接进订单页（不在弹窗里显示成功态）
  const placedNo = placedOrder.value.order_no
  showConfirm.value = false
  resetOrder()
  // 订单详情路由由宿主提供，前缀可配置
  router.push(orderPath + placedNo)
}

// 登录成功后把确认弹窗放回来（不自动重提，用户再点一次「下单」）。
// 登录弹窗与确认弹窗的 z-index 相同，叠放层级不可靠，只能先后切换。
// 先等渠道报价回来再打开，弹窗里的费率/限额才是登录后的真实数据。
watch(() => auth.token, async (token) => {
  if (token && pendingAfterLogin.value) {
    pendingAfterLogin.value = false
    resetOrder()
    await refreshQuotes()
    showConfirm.value = true
  }
})
</script>

<template>
  <section class="buy-card">
    <div class="bc-top">
      <div class="side-tabs" role="tablist">
        <button type="button" class="side-tab buy" :class="{ on: side === 'buy' }" role="tab" :aria-selected="side === 'buy'" @click="side = 'buy'">
          <span class="buy-text">{{ t('buy.tabBuy') }}</span>
        </button>
        <button type="button" class="side-tab sell" :class="{ on: side === 'sell' }" role="tab" :aria-selected="side === 'sell'" @click="side = 'sell'">
          <span class="sell-text">{{ t('buy.tabSell') }}</span>
        </button>
      </div>
    </div>
    <div class="bc-title-row">
      <h1>{{ t(side === 'buy' ? 'buy.titleBuy' : 'buy.titleSell') }} <span class="coin">{{ current }}</span></h1>
      <div class="lang-switch" role="group" :aria-label="t('buy.language')">
        <button
          v-for="l in LOCALES"
          :key="l.key"
          type="button"
          class="lang-btn"
          :class="{ on: locale === l.key }"
          :aria-pressed="locale === l.key"
          @click="setLang(l.key)"
        >{{ l.label }}</button>
      </div>
    </div>

    <form autocomplete="off" @submit="onSubmit">
      <div class="field">
        <div class="f-label">{{ t('buy.amount') }}</div>
        <div class="f-input">
          <input
            type="text"
            inputmode="decimal"
            dir="ltr"
            :value="amt"
            :aria-label="t('buy.amountAria')"
            @input="onAmtInput"
          />
          <div ref="unitRef" class="f-unit">
            <button type="button" class="dd-btn" :class="{ open: ddOpen }" aria-haspopup="listbox" :aria-expanded="ddOpen" @click.stop="toggleDD">
              <span class="ic" :style="{ background: meta.bg }">{{ meta.c }}</span>
              <span class="sym">{{ current }}</span>
              <span class="chev">▾</span>
            </button>
            <div class="dd-list" :class="{ open: ddOpen }" role="listbox">
              <button
                v-for="it in list"
                :key="it.sym"
                type="button"
                class="dd-item"
                :class="{ on: it.sym === current }"
                role="option"
                @click="select(it.sym)"
              >
                <span class="ic" :style="{ background: it.meta.bg }">{{ it.meta.c }}</span>
                <span class="s">{{ it.sym }}</span>
                <span class="rate"><bdi>{{ it.rate }}</bdi></span>
              </button>
            </div>
          </div>
        </div>
      </div>

      <div class="field">
        <div class="f-label">{{ t(side === 'buy' ? 'buy.willPay' : 'buy.willReceive') }}</div>
        <div class="f-pay" dir="ltr">
          <span class="cur">¥</span>
          <span class="amt mono">{{ payTotalText }}</span>
          <span class="cy">CNY</span>
        </div>
        <div class="f-status" :class="{ live: isLive }">
          <span class="l"><span class="dot"></span><span>{{ statusText }}</span></span>
          <span class="r"><bdi>{{ perUnitText }}</bdi></span>
        </div>
      </div>

      <!-- 买入：支付渠道由后端 adapter 提供报价，前端只做展示与选择 -->
      <div v-if="side === 'buy'" class="field">
        <div class="f-label">{{ t('buy.payChannel') }}</div>
        <div ref="chanRef" class="pay-select">
          <button
            type="button"
            class="pay-btn"
            :class="{ open: chanOpen }"
            aria-haspopup="listbox"
            :aria-expanded="chanOpen"
            @click.stop="toggleChan"
          >
            <span class="pm-ic" :class="selectedAdapter.cls">{{ channelIcon(selectedAdapter) }}</span>
            <span class="pm-name">{{ channelName(selectedChannel) || t(selectedAdapter.labelKey) }}</span>
            <span class="pm-tag">{{ tagOf(selectedChannel) }}</span>
            <span class="chev">▾</span>
          </button>
          <div class="pay-list" :class="{ open: chanOpen }" role="listbox">
            <button
              v-for="ch in channels"
              :key="ch.key"
              type="button"
              class="pay-item chan-item"
              :class="{ on: ch.key === selectedChannel?.key, off: !ch.enabled }"
              role="option"
              :aria-selected="ch.key === selectedChannel?.key"
              @click="pickChannel(ch.key)"
            >
              <span class="pm-ic" :class="ch.meta.cls">{{ channelIcon(ch.meta) }}</span>
              <span class="pm-main">
                <span class="pm-name">{{ t(ch.meta.labelKey) }}</span>
                <span class="pm-sub">{{ channelSub(ch) }}</span>
              </span>
              <span class="pm-tag">{{ tagOf(ch) }}</span>
            </button>
          </div>
        </div>
        <div v-if="quotesErrorText" class="chan-warn">{{ quotesErrorText }}</div>
        <div v-else-if="selectedChannel && !selectedChannel.enabled" class="chan-warn">
          {{ reasonText(selectedChannel) || t('buy.reason.unavailable') }}
        </div>
        <div v-else-if="selectedChannel" class="chan-meta">
          <span>{{ feeText }}</span>
          <span>{{ etaText }}</span>
        </div>
      </div>

      <!-- 卖出：仍是原来的 C2C 收款方式（支付宝 / 微信），与买入渠道互不影响 -->
      <div v-else class="field">
        <div class="f-label">{{ t('buy.receiveMethod') }}</div>
        <div ref="payRef" class="pay-select">
          <button
            type="button"
            class="pay-btn"
            :class="{ open: payOpen }"
            aria-haspopup="listbox"
            :aria-expanded="payOpen"
            @click.stop="togglePay"
          >
            <span class="pm-ic" :class="payMethod.cls">{{ payIcon(payMethod) }}</span>
            <span class="pm-name">{{ t(payMethod.nameKey) }}</span>
            <span class="pm-tag">C2C</span>
            <span class="chev">▾</span>
          </button>
          <div class="pay-list" :class="{ open: payOpen }" role="listbox">
            <button
              v-for="m in PAY_METHODS"
              :key="m.key"
              type="button"
              class="pay-item"
              :class="{ on: m.key === pay }"
              role="option"
              @click="selectPay(m.key)"
            >
              <span class="pm-ic" :class="m.cls">{{ payIcon(m) }}</span>
              <span class="pm-name">{{ t(m.nameKey) }}</span>
              <span class="pm-tag">C2C</span>
            </button>
          </div>
        </div>
      </div>

      <button class="btn btn-primary btn-block btn-lg" type="submit" :disabled="submitDisabled">
        {{ t('buy.actionWithCoin', {
          action: t(side === 'buy' ? 'buy.actionBuy' : 'buy.actionSell'),
          coin: current
        }) }}
      </button>
      <p class="note">{{ t('buy.refreshNote') }}</p>
    </form>
  </section>

  <Teleport to="body">
    <Transition name="modal">
      <div v-if="showConfirm" class="modal-backdrop" @click.self="cancelTrade">
        <div class="modal-card confirm-card" :dir="dir" role="dialog" aria-modal="true" :aria-label="t('buy.confirmTitle')">
          <button class="modal-close" :aria-label="t('buy.close')" @click="cancelTrade">✕</button>

          <h2 class="cf-title">{{ t('buy.confirmTitle') }}</h2>
          <div class="cf-rows">
            <div v-if="!isBuy || selectedChannel?.mode === 'p2p'" class="cf-row"><span class="k">{{ t('buy.payWindow') }}</span><span class="v">{{ t('buy.payWindowValue') }}</span></div>
            <div v-if="isBuy" class="cf-row">
              <span class="k">{{ t('buy.payChannel') }}</span>
              <span class="v">
                {{ channelName(selectedChannel) || t(selectedAdapter.labelKey) }}
                <template v-if="selectedChannel?.merchant"> · {{ selectedChannel.merchant }}</template>
              </span>
            </div>
            <div class="cf-row"><span class="k">{{ t(side === 'buy' ? 'buy.youWillReceive' : 'buy.youWillSell') }}</span><span class="v mono"><bdi>{{ coinText }}</bdi></span></div>
            <div class="cf-row"><span class="k">{{ t(side === 'buy' ? 'buy.youWillPay' : 'buy.youWillReceive') }}</span><span class="v mono"><bdi>{{ fiatText }}</bdi></span></div>
            <div v-if="isBuy" class="cf-row"><span class="k">{{ t('buy.fee') }}</span><span class="v mono">{{ feeText }}</span></div>
            <div v-if="isBuy" class="cf-row"><span class="k">{{ t('buy.eta') }}</span><span class="v">{{ etaText }}</span></div>
            <div v-else class="cf-row"><span class="k">{{ t('buy.receiveMethod') }}</span><span class="v">{{ payLabel }}</span></div>
          </div>
          <p v-if="orderState === 'error'" class="cf-error">{{ orderError }}</p>
          <div class="cf-actions">
            <button
              type="button"
              class="btn btn-primary btn-block"
              :disabled="orderState === 'submitting'"
              @click="confirmTrade"
            >
              {{ orderState === 'submitting' ? t('buy.submitting') : t('buy.placeOrder') }}
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>

  <!-- 站内 / 演示渠道即时成交回执；P2P 走订单页，不弹这个 -->
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="showSuccess" class="modal-backdrop" @click.self="closeSuccess">
        <div class="modal-card confirm-card success-card" :dir="dir" role="dialog" aria-modal="true" :aria-label="t('buy.successTitle')">
          <button class="modal-close" :aria-label="t('buy.close')" @click="closeSuccess">✕</button>

          <div class="cf-success-ic" aria-hidden="true">✓</div>
          <h2 class="cf-title">{{ t('buy.successTitle') }}</h2>
          <div class="cf-rows">
            <div class="cf-row"><span class="k">{{ t('buy.successOrderNo') }}</span><span class="v mono"><bdi>{{ successOrder?.order_no }}</bdi></span></div>
            <div class="cf-row"><span class="k">{{ t('buy.payChannel') }}</span><span class="v">{{ successChannelName }}</span></div>
            <div class="cf-row"><span class="k">{{ t('buy.youWillReceive') }}</span><span class="v mono"><bdi>{{ successQty }}</bdi></span></div>
            <div class="cf-row"><span class="k">{{ t('buy.youWillPay') }}</span><span class="v mono"><bdi>{{ successPaid }}</bdi></span></div>
            <div class="cf-row"><span class="k">{{ t('buy.fee') }}</span><span class="v mono">{{ successFee }}</span></div>
          </div>
          <p class="cf-success-note">{{ t('buy.successNote') }}</p>
          <div class="cf-actions">
            <button type="button" class="btn btn-primary btn-block" @click="closeSuccess">
              {{ t('buy.successDone') }}
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
