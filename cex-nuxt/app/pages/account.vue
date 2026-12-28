<script setup>
definePageMeta({ title: '个人中心' })
// 个人中心（/account）：账户资料 + 资产估值 + 安全设置 + 最近订单。
//
// 数据来源：
//   资料   GET /v1/auth/me（含 user_profiles 里的昵称与注册时间）
//   资产   GET /v1/account + GET /v1/ticker（逐币种估值）+ GET /v1/fx/latest（折人民币）
//   订单   GET /v1/orders、GET /v1/c2c/orders（只取数量与最近几笔）
//   未读   useChatNotify 的全局计数（导航徽标用的同一份）
//
// 能真正改的：昵称、密码（后端接口）；后端配置了 Sumsub 时实名认证也走真实 WebSDK。
// 其余安全项是演示开关，按用户存在 localStorage，页面里都标了「演示」，
// 不假装接入了真实的验证器 / 设备管理。
import { ref, reactive, computed, watch, onMounted, onUnmounted, onBeforeUnmount } from 'vue'
import DefaultLayout from '../components/DefaultLayout.vue'
import DemoModal from '../components/DemoModal.vue'
import CoinIcon from '../components/CoinIcon.vue'
import KycModal from '../components/KycModal.vue'
import { useAuth } from '../composables/useAuth.js'
import { useAuthModal } from '../composables/useAuthModal.js'
import { useChatNotify } from '../composables/useChatNotify.js'
import {
  getAccount, getMe, getTicker, getFxLatest,
  listC2COrders, listSpotOrders, updateProfile, changePassword,
  getKycStatus, createKycToken
} from '../lib/api.js'
import { fmtCNY, fmtPerUnit, fmtTime } from '../lib/format.js'
import { MARKET_META, c2cStatusMeta, SPOT_STATUS_META } from '../data/site.js'
import { payName } from '#fund/utils/fund.js'

const { state: auth, logout, patchUser } = useAuth()
const { open: openAuthModal } = useAuthModal()
const { total: unreadTotal, refresh: refreshUnread } = useChatNotify()

// ---------- 页面数据 ----------
const me = ref(null)
const balances = ref([])
const prices = ref({ USDT: 1 })   // asset -> USDT 单价
const fx = ref({ rate: 0, fallback: false })
const openOrders = ref([])
const c2cOrders = ref([])
const extrasLoaded = ref(false)
// 资料先出来、估值后补：这段时间里资产行会短暂没有价格，
// 单独标一个状态，免得把「还在查行情」显示成「没有交易对」。
const valuing = ref(false)

const loading = ref(false)
const error = ref('')
let gen = 0                        // 登出 / 重新加载时递增，丢弃过期响应

function reset() {
  gen++
  me.value = null
  balances.value = []
  prices.value = { USDT: 1 }
  fx.value = { rate: 0, fallback: false }
  openOrders.value = []
  c2cOrders.value = []
  extrasLoaded.value = false
  valuing.value = false
  loading.value = false
  error.value = ''
}

// 估值与订单统计是增强项：失败只在页面上少一块数字，不该把整个个人中心打成错误页。
async function loadValuation(assets, my) {
  valuing.value = true
  try {
    const next = { USDT: 1 }
    await Promise.all(assets.filter(a => a !== 'USDT' && a !== 'CNY').map(async (asset) => {
      try {
        const t = await getTicker(asset + 'USDT')
        const p = Number(t.last)
        if (p > 0) next[asset] = p
      } catch {
        /* 没有对应 USDT 交易对（或后端不可用）：该币种不计入估值 */
      }
    }))
    if (my !== gen) return

    // CNY 没有 USDT 交易对，用 USD→CNY 汇率折算成 USDT 单价（1 CNY = 1/rate USDT）。
    // 汇率上游不可达时仍用参考汇率，让法币余额计入估值而不是显示成「无交易对」。
    try {
      const data = await getFxLatest()
      const rate = Number(data && data.rates && data.rates.CNY)
      if (!(rate > 0)) throw new Error('bad rate')
      if (my !== gen) return
      fx.value = { rate, fallback: false }
      next.CNY = 1 / rate
    } catch {
      // 汇率上游（Frankfurter）不可达时保留一个保守参考值，并明确标注是估算，
      // 不让页面显示一个看起来像实时汇率却没有出处的人民币数字。
      if (my !== gen) return
      fx.value = { rate: 7.2, fallback: true }
      next.CNY = 1 / 7.2
    }
    prices.value = next
  } finally {
    if (my === gen) valuing.value = false
  }
}

async function loadExtras(token, my) {
  const [open, c2c] = await Promise.allSettled([
    listSpotOrders(token),
    listC2COrders(token)
  ])
  if (my !== gen) return
  if (open.status === 'fulfilled') openOrders.value = open.value.orders || []
  if (c2c.status === 'fulfilled') c2cOrders.value = c2c.value.orders || []
  extrasLoaded.value = true
}

async function load(token, force = false) {
  if (!token) { reset(); return }
  if (loading.value && !force) return
  const my = ++gen
  loading.value = true
  error.value = ''
  try {
    const [account, profile] = await Promise.all([getAccount(token), getMe(token)])
    if (my !== gen) return

    balances.value = account.balances || []
    me.value = profile
    // 把昵称 / 注册时间补进全局登录态，导航等地方以后可以复用。
    patchUser({ display_name: profile.display_name || '', created_at: profile.created_at })

    loading.value = false
    loadValuation(balances.value.map(b => b.asset), my)
    loadExtras(token, my)
    refreshUnread()
  } catch (e) {
    if (my !== gen) return
    // 令牌过期 / 被踢下线：直接清掉登录态，页面会回到「请先登录」，
    // 比停在一张「账户加载失败：令牌无效」的报错卡更容易继续操作。
    if (e.status === 401) { logout(); return }
    error.value = e.message || '加载失败'
    loading.value = false
  }
}

watch(() => auth.token, (t) => {
  if (t) load(t)
  else reset()
}, { immediate: true })

function retry() { load(auth.token, true) }

// ---------- 资料 ----------
const displayName = computed(() => {
  if (me.value && me.value.display_name) return me.value.display_name
  const email = (me.value && me.value.email) || (auth.user && auth.user.email) || ''
  return email.split('@')[0] || '用户'
})
const initial = computed(() => {
  const s = displayName.value.trim()
  return s ? s.slice(0, 1).toUpperCase() : 'U'
})
const uid = computed(() => (me.value && me.value.id) || (auth.user && auth.user.id) || 0)

// ---------- 资产估值 ----------
const assetRows = computed(() => balances.value.map((b) => {
  const available = Number(b.available) || 0
  const frozen = Number(b.frozen) || 0
  const total = available + frozen
  const price = prices.value[b.asset] == null ? null : Number(prices.value[b.asset])
  return {
    asset: b.asset,
    available,
    frozen,
    total,
    price,
    value: price == null ? null : total * price
  }
}).sort((a, b) => (b.value || 0) - (a.value || 0) || a.asset.localeCompare(b.asset)))

const totalUsd = computed(() =>
  assetRows.value.reduce((s, r) => s + (r.value || 0), 0))
const availableUsd = computed(() =>
  assetRows.value.reduce((s, r) => s + (r.price == null ? 0 : r.available * r.price), 0))
const frozenUsd = computed(() =>
  assetRows.value.reduce((s, r) => s + (r.price == null ? 0 : r.frozen * r.price), 0))
const totalCny = computed(() => totalUsd.value * (fx.value.rate || 0))
const unpriced = computed(() =>
  assetRows.value.filter(r => r.value == null).map(r => r.asset))

function usd(n) {
  return (Number(n) || 0).toLocaleString('en-US', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2
  })
}
// 币种数量最多显示 8 位小数（与后端 DECIMAL(30,8) 对齐），去掉尾随零
function amount(n) {
  return (Number(n) || 0).toLocaleString('en-US', { maximumFractionDigits: 8 })
}
function iconOf(asset) {
  if (asset === 'USDT') return { c: '₮', bg: '#26a17b' }
  // 法币余额（充值/提现产生）没有交易对，单独给一个人民币标识。
  if (asset === 'CNY') return { c: '¥', bg: '#c9a227' }
  return MARKET_META[asset + 'USDT'] || { c: asset.slice(0, 1), bg: '#2a2f36' }
}

// ---------- 订单 ----------
const now = ref(Date.now())
let clock = null

function expireAt(o) { return new Date(o.expires_at).getTime() || 0 }
// 后端目前不会把过期单写成 expired，显示状态按 expires_at 在客户端推导（与订单列表页一致）
function displayStatus(o) {
  return o.status === 'pending' && expireAt(o) <= now.value ? 'expired' : o.status
}
function c2cMeta(o) { return c2cStatusMeta(displayStatus(o), o.my_side || o.side) }
function orderName(o) {
  return ((o.my_side || o.side) === 'buy' ? '买入 ' : '卖出 ') + o.asset
}
function orderSub(o) { return payName(o.pay_method) + 'C2C' }

const recentOrders = computed(() => c2cOrders.value.slice(0, 4))
const pendingC2C = computed(() =>
  c2cOrders.value.filter(o => displayStatus(o) === 'pending').length)
const openCount = computed(() => openOrders.value.length)

function spotMeta(o) { return SPOT_STATUS_META[o.status] || { label: o.status, cls: 'neutral' } }

// ---------- 安全设置（按用户存储的演示状态） ----------
const twofa = ref(false)
const kyc = ref(false)
// 后端配置 Sumsub 后，实名状态以服务端为准；enabled=false 时退回本机演示开关。
const kycStatus = ref('not_started')
const kycEnabled = ref(false)
const kycMode = ref('disabled')
const kycOpen = ref(false)
const apiKeys = ref([])
const copiedId = ref('')
let copyTimer = null

function lsKey(name) { return `cex_account_${name}_${uid.value}` }

function readLocal(name, fallback) {
  if (!uid.value) return fallback
  try {
    const raw = localStorage.getItem(lsKey(name))
    return raw == null ? fallback : raw
  } catch { return fallback }
}
function writeLocal(name, value) {
  try { localStorage.setItem(lsKey(name), value) } catch { /* 隐私模式静默失败 */ }
}
function readKeys() {
  try {
    const arr = JSON.parse(readLocal('apikeys', '[]'))
    return Array.isArray(arr) ? arr : []
  } catch { return [] }
}
function persistKeys() {
  writeLocal('apikeys', JSON.stringify(apiKeys.value))
}

// uid 要等 /me 回来才知道，所以不能只在 setup 时读一次。
watch(uid, (id) => {
  if (!id) {
    twofa.value = false
    kyc.value = false
    kycStatus.value = 'not_started'
    kycEnabled.value = false
    kycMode.value = 'disabled'
    kycOpen.value = false
    apiKeys.value = []
    return
  }
  twofa.value = readLocal('2fa', '0') === '1'
  const localKyc = readLocal('kyc', '0') === '1'
  kyc.value = localKyc
  kycStatus.value = localKyc ? 'approved' : 'not_started'
  apiKeys.value = readKeys()
  loadKyc()
}, { immediate: true })

// 拉服务端实名状态。后端没配置 Sumsub（或还是旧版本）时保持本机演示状态，
// 不让这个增强项把个人中心变成错误页。
async function loadKyc() {
  if (!auth.token) return
  try {
    const data = await getKycStatus(auth.token)
    kycEnabled.value = !!data.enabled
    kycMode.value = data.mode || 'disabled'
    if (data.enabled) {
      kycStatus.value = data.status || 'not_started'
      kyc.value = kycStatus.value === 'approved'
    }
  } catch {
    kycEnabled.value = false
    kycMode.value = 'disabled'
  }
}

const KYC_LABELS = {
  not_started: '未认证',
  pending: '审核中',
  approved: '已认证',
  resubmission: '需重新提交',
  rejected: '未通过'
}
const kycLabel = computed(() => KYC_LABELS[kycStatus.value] || '未认证')
const kycStateCls = computed(() => {
  if (kyc.value) return 'up'
  if (kycStatus.value === 'pending') return 'accent'
  if (kycStatus.value === 'rejected') return 'warn'
  return 'muted'
})
const kycHint = computed(() => {
  if (!kycEnabled.value) return '完成实名认证后可使用更高额度的法币交易。'
  switch (kycStatus.value) {
    case 'pending': return 'Sumsub 正在审核，通常几分钟内出结果。'
    case 'resubmission': return 'Sumsub 要求补充或重新拍摄资料。'
    case 'rejected': return '认证未通过，请检查证件后重新提交。'
    case 'approved': return '已通过 Sumsub 审核，可享受更高交易额度。'
    default: return '完成实名认证后可使用更高额度的法币交易。'
  }
})
const kycActionLabel = computed(() => {
  if (kyc.value) return '查看'
  if (kycStatus.value === 'pending') return '审核中'
  if (kycStatus.value === 'resubmission') return '重新提交'
  if (kycStatus.value === 'rejected') return '重新认证'
  return '去认证'
})

const secScore = computed(() => 40 + (twofa.value ? 30 : 0) + (kyc.value ? 30 : 0))
const secLabel = computed(() => secScore.value >= 100 ? '高' : secScore.value >= 70 ? '中' : '低')
const secCls = computed(() => secScore.value >= 100 ? 'up' : secScore.value >= 70 ? 'accent' : 'warn')

// 当前设备：只做展示，不上报也不落库。
const device = computed(() => {
  if (typeof navigator === 'undefined') return '当前设备'
  const ua = navigator.userAgent || ''
  const os = /Windows/.test(ua) ? 'Windows'
    : /iPhone|iPad/.test(ua) ? 'iOS'
      : /Android/.test(ua) ? 'Android'
        : /Mac OS X/.test(ua) ? 'macOS'
          : /Linux/.test(ua) ? 'Linux' : '未知系统'
  const browser = /Edg\//.test(ua) ? 'Edge'
    : /Chrome\//.test(ua) ? 'Chrome'
      : /Firefox\//.test(ua) ? 'Firefox'
        : /Safari\//.test(ua) ? 'Safari' : '浏览器'
  return `${browser} · ${os}`
})

// ---------- 弹窗：通用提示 / 二次确认 ----------
const demo = reactive({
  open: false, title: '', text: '', confirm: false, danger: false, action: null
})
function showDemo(title, text, action = null, opts = {}) {
  demo.title = title
  demo.text = text
  demo.confirm = !!opts.confirm
  demo.danger = !!opts.danger
  demo.action = action
  demo.open = true
}
function runDemoAction() {
  const fn = demo.action
  demo.open = false
  demo.action = null
  if (fn) fn()
}

// ---------- 弹窗：编辑资料 ----------
const profileOpen = ref(false)
const profileName = ref('')
const profileErr = ref('')
const profileSaving = ref(false)

function openProfile() {
  profileName.value = displayName.value
  profileErr.value = ''
  profileOpen.value = true
}
function closeProfile() {
  if (profileSaving.value) return
  profileOpen.value = false
}
async function saveProfile() {
  const name = profileName.value.trim()
  profileErr.value = ''
  if (!name) { profileErr.value = '昵称不能为空'; return }
  profileSaving.value = true
  try {
    const data = await updateProfile(auth.token, name)
    if (me.value) me.value = { ...me.value, display_name: data.display_name }
    patchUser({ display_name: data.display_name })
    profileOpen.value = false
  } catch (e) {
    profileErr.value = e.message || '保存失败'
  } finally {
    profileSaving.value = false
  }
}

// ---------- 弹窗：修改密码 ----------
const pwdOpen = ref(false)
const oldPwd = ref('')
const newPwd = ref('')
const newPwd2 = ref('')
const pwdErr = ref('')
const pwdSaving = ref(false)

function openPwd() {
  oldPwd.value = ''
  newPwd.value = ''
  newPwd2.value = ''
  pwdErr.value = ''
  pwdOpen.value = true
}
function closePwd() {
  if (pwdSaving.value) return
  pwdOpen.value = false
}
async function savePwd() {
  pwdErr.value = ''
  if (!oldPwd.value || !newPwd.value) { pwdErr.value = '请填写原密码与新密码'; return }
  if (newPwd.value.length < 8) { pwdErr.value = '新密码至少 8 位'; return }
  if (newPwd.value !== newPwd2.value) { pwdErr.value = '两次输入的新密码不一致'; return }
  pwdSaving.value = true
  try {
    await changePassword(auth.token, oldPwd.value, newPwd.value)
    pwdOpen.value = false
    showDemo('密码已更新', '下次登录请使用新密码。当前登录状态会继续保持。')
  } catch (e) {
    pwdErr.value = e.message || '修改失败'
  } finally {
    pwdSaving.value = false
  }
}

// ---------- 演示安全项 ----------
function toggle2FA() {
  if (twofa.value) {
    showDemo('关闭两步验证', '关闭后仅凭密码即可登录。演示环境中该开关只保存在本机浏览器。', () => {
      twofa.value = false
      writeLocal('2fa', '0')
    }, { confirm: true, danger: true })
  } else {
    showDemo('开启两步验证', '开启后每次登录需要额外输入动态验证码。演示环境未接入真实验证器，开关状态只保存在本机浏览器。', () => {
      twofa.value = true
      writeLocal('2fa', '1')
    }, { confirm: true })
  }
}

async function verifyKyc() {
  if (kyc.value) {
    showDemo('身份认证', kycEnabled.value
      ? `当前账户已通过 Sumsub 审核（${kycMode.value === 'sandbox' ? 'Sandbox 联调结果' : 'Production'}）。`
      : '当前账户显示为已认证。演示环境不会收集或保存任何证件信息。')
    return
  }
  if (!kycEnabled.value) {
    showDemo('身份认证', '演示环境未接入实名认证服务，这里不会收集任何证件信息。点击确定仅切换本机的演示状态。', () => {
      kyc.value = true
      kycStatus.value = 'approved'
      writeLocal('kyc', '1')
    }, { confirm: true })
    return
  }
  kycOpen.value = true
}

// KycModal 用这个回调拿初始 token，也在 token 过期时续签。
async function fetchKycToken() {
  const data = await createKycToken(auth.token)
  if (data.mode) kycMode.value = data.mode
  return data.token
}

// WebSDK 每次状态变化都会回调；不强行关弹窗，让 Sumsub 自己展示结果页。
function onKycStatus() {
  loadKyc()
}

function manageDevices() {
  showDemo('登录设备', `当前设备：${device.value}。演示环境仅展示本机信息，不提供设备下线能力。`)
}

// ---------- API Key（演示，只存本机） ----------
function randomStr(n) {
  const chars = 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789'
  let s = ''
  if (typeof crypto !== 'undefined' && crypto.getRandomValues) {
    const buf = new Uint8Array(n)
    crypto.getRandomValues(buf)
    for (let i = 0; i < n; i++) s += chars[buf[i] % chars.length]
  } else {
    for (let i = 0; i < n; i++) s += chars[Math.floor(Math.random() * chars.length)]
  }
  return s
}
function createKey() {
  const key = 'ck_live_' + randomStr(32)
  const item = {
    id: randomStr(8),
    key,
    created_at: new Date().toISOString()
  }
  apiKeys.value = [item, ...apiKeys.value]
  persistKeys()
  showDemo('已创建演示 API Key', `${key}\n\n该密钥只保存在本机浏览器，刷新页面后仍可查看，但不会同步到其他设备。`)
}
function maskKey(k) {
  return k.slice(0, 12) + '••••••••' + k.slice(-4)
}
async function copyKey(k) {
  try {
    await navigator.clipboard.writeText(k.key)
    copiedId.value = k.id
    clearTimeout(copyTimer)
    copyTimer = setTimeout(() => { copiedId.value = '' }, 1500)
  } catch {
    showDemo('无法复制', `浏览器拒绝了剪贴板访问，请手动选中复制：\n${k.key}`)
  }
}
function removeKey(k) {
  showDemo('删除 API Key', '删除后使用该密钥的程序将立即无法访问。演示环境只会从本机移除。', () => {
    apiKeys.value = apiKeys.value.filter(x => x.id !== k.id)
    persistKeys()
  }, { confirm: true, danger: true })
}

// ---------- 生命周期 ----------
function onLogout() { logout() }

function onKeydown(e) {
  if (e.key !== 'Escape') return
  if (kycOpen.value) kycOpen.value = false
  else if (profileOpen.value) closeProfile()
  else if (pwdOpen.value) closePwd()
}

onMounted(() => {
  clock = setInterval(() => { now.value = Date.now() }, 1000)
  document.addEventListener('keydown', onKeydown)
})
onUnmounted(() => {
  clearInterval(clock)
  gen++   // 离开页面后到达的响应不再写回组件状态
})
onBeforeUnmount(() => {
  document.removeEventListener('keydown', onKeydown)
  clearTimeout(copyTimer)
})
</script>

<template>
  <DefaultLayout risk="风险提示：数字资产价格可能剧烈波动，可能导致本金损失。请妥善保管账户密码与验证信息。">
    <section class="wrap">
      <div class="acct-page">
        <div class="acct-head">
          <h1>个人中心</h1>
          <p>账户资料、资产估值与安全设置。</p>
        </div>

        <div v-if="!auth.token" class="order-card order-center">
          <h2 class="oc-title">请先登录</h2>
          <p class="oc-sub">登录后即可查看资产、订单与安全设置。</p>
          <button class="btn btn-primary btn-block" type="button" @click="openAuthModal('login')">登录</button>
        </div>

        <div v-else-if="loading" class="order-card order-center">
          <span class="order-spin"></span>
          <p class="oc-sub">正在加载账户信息…</p>
        </div>

        <div v-else-if="error" class="order-card order-center">
          <h2 class="oc-title">账户加载失败</h2>
          <p class="oc-sub">{{ error }}</p>
          <div class="oc-actions">
            <button class="btn btn-ghost" type="button" @click="retry">重试</button>
          </div>
        </div>

        <div v-else class="acct-layout">
          <!-- ---------------- 左栏：身份 / 安全等级 / 统计 ---------------- -->
          <aside class="acct-side">
            <div class="acct-card acct-profile">
              <div class="acct-avatar">{{ initial }}</div>
              <div class="acct-name">{{ displayName }}</div>
              <div class="acct-email">{{ (me && me.email) || (auth.user && auth.user.email) }}</div>
              <div class="acct-badges">
                <span class="badge up">邮箱已验证</span>
                <span class="badge" :class="kyc ? 'accent' : 'neutral'">{{ kyc ? '已实名' : '未实名' }}</span>
              </div>

              <div class="acct-meta-list">
                <div class="acct-meta"><span>UID</span><b class="mono">#{{ uid }}</b></div>
                <div class="acct-meta"><span>注册时间</span><b class="mono">{{ me ? fmtTime(me.created_at) : '—' }}</b></div>
                <div class="acct-meta"><span>账户类型</span><b>普通用户</b></div>
              </div>

              <div class="acct-profile-actions">
                <button class="btn btn-ghost btn-sm btn-block" type="button" @click="openProfile">编辑资料</button>
                <button class="btn btn-ghost btn-sm btn-block acct-logout" type="button" @click="onLogout">退出登录</button>
              </div>
            </div>

            <div class="acct-card">
              <div class="acct-card-head tight">
                <h2 class="acct-title">账户安全</h2>
                <span class="badge" :class="secCls">{{ secLabel }}</span>
              </div>
              <div class="acct-meter" role="img" :aria-label="`安全等级 ${secScore} 分`">
                <i :style="{ width: secScore + '%' }"></i>
              </div>
              <p class="acct-hint">
                安全等级 {{ secScore }} / 100。开启两步验证与身份认证可继续提升。
              </p>
            </div>

            <div class="acct-card">
              <div class="acct-card-head tight">
                <h2 class="acct-title">概览</h2>
              </div>
              <div class="acct-stats">
                <NuxtLink class="acct-stat" to="/orders">
                  <b class="mono">{{ openCount }}</b><span>当前委托</span>
                </NuxtLink>
                <NuxtLink class="acct-stat" to="/orders">
                  <b class="mono">{{ pendingC2C }}</b><span>进行中 C2C</span>
                </NuxtLink>
                <NuxtLink class="acct-stat" to="/orders">
                  <b class="mono">{{ unreadTotal }}</b><span>未读消息</span>
                </NuxtLink>
                <NuxtLink class="acct-stat" to="/coins">
                  <b class="mono">{{ assetRows.length }}</b><span>持仓币种</span>
                </NuxtLink>
              </div>
            </div>
          </aside>

          <!-- ---------------- 右栏：资产 / 安全 / 订单 ---------------- -->
          <div class="acct-main">
            <section class="acct-card">
              <div class="acct-card-head">
                <h2 class="acct-title">资产总览</h2>
                <div class="acct-head-actions">
                  <NuxtLink class="btn btn-ghost btn-sm" to="/fiat">充值 / 提现</NuxtLink>
                  <NuxtLink class="btn btn-ghost btn-sm" to="/coins">一键买币</NuxtLink>
                  <NuxtLink class="btn btn-primary btn-sm" to="/trade">去交易</NuxtLink>
                </div>
              </div>

              <div class="acct-total">
                <span class="k">总资产估值</span>
                <div class="v mono">$ {{ usd(totalUsd) }}</div>
                <div v-if="fx.rate" class="acct-total-cny">
                  ≈ ¥ {{ fmtCNY(totalCny) }}
                  <span v-if="fx.fallback" class="acct-flag" title="汇率服务不可用，按参考汇率估算">参考汇率 {{ fx.rate.toFixed(2) }}</span>
                </div>
                <div v-else-if="valuing" class="acct-total-cny acct-total-loading">行情更新中…</div>
              </div>

              <div class="acct-split">
                <div><span class="k">可用</span><b class="mono">$ {{ usd(availableUsd) }}</b></div>
                <div><span class="k">冻结</span><b class="mono">$ {{ usd(frozenUsd) }}</b></div>
              </div>

              <div v-if="!assetRows.length" class="acct-empty">账户还没有任何资产。</div>
              <ul v-else class="acct-assets">
                <li v-for="r in assetRows" :key="r.asset">
                  <CoinIcon :char="iconOf(r.asset).c" :bg="iconOf(r.asset).bg" />
                  <div class="acct-asset-name">
                    <b>{{ r.asset }}</b>
                    <small>{{ amount(r.available) }} 可用 · {{ amount(r.frozen) }} 冻结</small>
                  </div>
                  <div class="acct-asset-val">
                    <b class="mono">{{ r.value == null ? '—' : '$ ' + usd(r.value) }}</b>
                    <small class="mono">{{ r.price == null ? (valuing ? '估值中…' : '无 USDT 交易对') : fmtPerUnit(r.price) + ' USDT' }}</small>
                  </div>
                </li>
              </ul>
              <p v-if="unpriced.length && !valuing" class="acct-hint">
                {{ unpriced.join('、') }} 暂无 USDT 交易对，未计入估值。
              </p>
            </section>

            <section class="acct-card">
              <div class="acct-card-head">
                <h2 class="acct-title">安全设置</h2>
                <span class="acct-hint">带「演示」标记的项仅保存在本机浏览器</span>
              </div>

              <ul class="acct-sec-list">
                <li class="acct-sec-row">
                  <span class="acct-sec-ic">
                    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="11" width="18" height="10" rx="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>
                  </span>
                  <div class="acct-sec-main">
                    <b>登录密码</b>
                    <small>定期更换，避免与其他网站使用相同密码。</small>
                  </div>
                  <span class="acct-sec-state up">已设置</span>
                  <button class="btn btn-ghost btn-sm" type="button" @click="openPwd">修改</button>
                </li>

                <li class="acct-sec-row">
                  <span class="acct-sec-ic">
                    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/></svg>
                  </span>
                  <div class="acct-sec-main">
                    <b>两步验证 <em class="acct-demo-tag">演示</em></b>
                    <small>登录时额外校验动态验证码。</small>
                  </div>
                  <span class="acct-sec-state" :class="twofa ? 'up' : 'muted'">{{ twofa ? '已开启' : '未开启' }}</span>
                  <button class="btn btn-ghost btn-sm" type="button" @click="toggle2FA">{{ twofa ? '关闭' : '开启' }}</button>
                </li>

                <li class="acct-sec-row">
                  <span class="acct-sec-ic">
                    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="5" width="20" height="14" rx="2"/><circle cx="8" cy="12" r="2"/><path d="M14 10h4M14 14h4"/></svg>
                  </span>
                  <div class="acct-sec-main">
                    <b>身份认证 <em class="acct-demo-tag">{{ kycEnabled ? 'Sumsub' : '演示' }}</em></b>
                    <small>{{ kycHint }}</small>
                  </div>
                  <span class="acct-sec-state" :class="kycStateCls">{{ kycLabel }}</span>
                  <button class="btn btn-ghost btn-sm" type="button" @click="verifyKyc">{{ kycActionLabel }}</button>
                </li>

                <li class="acct-sec-row">
                  <span class="acct-sec-ic">
                    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="4" width="20" height="12" rx="2"/><path d="M8 20h8M12 16v4"/></svg>
                  </span>
                  <div class="acct-sec-main">
                    <b>登录设备 <em class="acct-demo-tag">演示</em></b>
                    <small>{{ device }} · 当前设备</small>
                  </div>
                  <span class="acct-sec-state up">1 台</span>
                  <button class="btn btn-ghost btn-sm" type="button" @click="manageDevices">管理</button>
                </li>

                <li class="acct-sec-row">
                  <span class="acct-sec-ic">
                    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="7.5" cy="15.5" r="4.5"/><path d="m10.7 12.3 8.8-8.8M17 6l2.5 2.5M14 9l2.5 2.5"/></svg>
                  </span>
                  <div class="acct-sec-main">
                    <b>API Key <em class="acct-demo-tag">演示</em></b>
                    <small>创建密钥供程序化交易使用，只保存在本机。</small>
                  </div>
                  <span class="acct-sec-state muted">{{ apiKeys.length }} 个</span>
                  <button class="btn btn-ghost btn-sm" type="button" @click="createKey">创建</button>
                </li>
              </ul>

              <div v-if="apiKeys.length" class="acct-keys">
                <div v-for="k in apiKeys" :key="k.id" class="acct-key">
                  <span class="acct-key-val mono">{{ maskKey(k.key) }}</span>
                  <span class="acct-key-time mono">{{ fmtTime(k.created_at) }}</span>
                  <button class="btn btn-ghost btn-sm" type="button" @click="copyKey(k)">{{ copiedId === k.id ? '已复制' : '复制' }}</button>
                  <button class="btn btn-ghost btn-sm acct-key-del" type="button" @click="removeKey(k)">删除</button>
                </div>
              </div>
            </section>

            <section class="acct-card">
              <div class="acct-card-head">
                <h2 class="acct-title">最近订单</h2>
                <NuxtLink class="acct-link" to="/orders">全部订单 →</NuxtLink>
              </div>

              <ul v-if="recentOrders.length" class="acct-recent">
                <li v-for="o in recentOrders" :key="o.order_no">
                  <NuxtLink class="acct-order" :to="'/order/' + o.order_no">
                    <div class="acct-order-main">
                      <b>{{ orderName(o) }} <span class="acct-order-sub">{{ orderSub(o) }}</span></b>
                      <small class="mono">{{ o.order_no }} · {{ fmtTime(o.created_at) }}</small>
                    </div>
                    <div class="acct-order-side">
                      <b class="mono">¥ {{ fmtCNY(Number(o.amount)) }}</b>
                      <span class="badge" :class="c2cMeta(o).cls">{{ c2cMeta(o).label }}</span>
                    </div>
                  </NuxtLink>
                </li>
              </ul>
              <div v-else class="acct-empty">
                {{ extrasLoaded ? '暂无 C2C 订单，去一键买币页试试。' : '正在加载订单…' }}
              </div>

              <div v-if="openOrders.length" class="acct-open">
                <div class="acct-open-head">当前委托</div>
                <ul class="acct-open-orders">
                  <li v-for="o in openOrders" :key="o.id">
                    <span class="acct-order-sub">{{ o.symbol }} · {{ o.type === 'market' ? '市价' : '限价' }}</span>
                    <span class="mono">成交 {{ o.filled_quantity }} / {{ o.quantity }}</span>
                    <span class="badge" :class="spotMeta(o).cls">{{ spotMeta(o).label }}</span>
                  </li>
                </ul>
              </div>
            </section>
          </div>
        </div>
      </div>
    </section>

    <!-- ---------- 编辑资料 ---------- -->
    <Teleport to="body">
      <Transition name="modal">
        <div v-if="profileOpen" class="modal-backdrop" @click.self="closeProfile">
          <div class="modal-card acct-modal" role="dialog" aria-modal="true" aria-labelledby="acct-profile-title">
            <button class="modal-close" aria-label="关闭" type="button" :disabled="profileSaving" @click="closeProfile">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18M6 6l12 12"/></svg>
            </button>
            <h2 id="acct-profile-title" class="acct-modal-title">编辑资料</h2>
            <p class="acct-modal-sub">昵称会显示在订单聊天与账户信息中。</p>
            <form @submit.prevent="saveProfile">
              <div class="form-field">
                <label for="acct-nickname">昵称</label>
                <div class="control">
                  <input id="acct-nickname" v-model="profileName" maxlength="24" placeholder="输入昵称" autocomplete="nickname" />
                </div>
              </div>
              <p v-if="profileErr" class="form-error">{{ profileErr }}</p>
              <div class="acct-modal-actions">
                <button class="btn btn-ghost btn-block" type="button" :disabled="profileSaving" @click="closeProfile">取消</button>
                <button class="btn btn-primary btn-block" type="submit" :disabled="profileSaving">
                  {{ profileSaving ? '保存中…' : '保存' }}
                </button>
              </div>
            </form>
          </div>
        </div>
      </Transition>
    </Teleport>

    <!-- ---------- 修改密码 ---------- -->
    <Teleport to="body">
      <Transition name="modal">
        <div v-if="pwdOpen" class="modal-backdrop" @click.self="closePwd">
          <div class="modal-card acct-modal" role="dialog" aria-modal="true" aria-labelledby="acct-pwd-title">
            <button class="modal-close" aria-label="关闭" type="button" :disabled="pwdSaving" @click="closePwd">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18M6 6l12 12"/></svg>
            </button>
            <h2 id="acct-pwd-title" class="acct-modal-title">修改密码</h2>
            <p class="acct-modal-sub">修改成功后当前登录状态会继续保持。</p>
            <form @submit.prevent="savePwd">
              <div class="form-field">
                <label for="acct-old-pwd">原密码</label>
                <div class="control">
                  <input id="acct-old-pwd" v-model="oldPwd" type="password" placeholder="输入当前密码" autocomplete="current-password" />
                </div>
              </div>
              <div class="form-field">
                <label for="acct-new-pwd">新密码</label>
                <div class="control">
                  <input id="acct-new-pwd" v-model="newPwd" type="password" placeholder="至少 8 位" autocomplete="new-password" />
                </div>
              </div>
              <div class="form-field">
                <label for="acct-new-pwd2">确认新密码</label>
                <div class="control">
                  <input id="acct-new-pwd2" v-model="newPwd2" type="password" placeholder="再次输入新密码" autocomplete="new-password" />
                </div>
              </div>
              <p v-if="pwdErr" class="form-error">{{ pwdErr }}</p>
              <div class="acct-modal-actions">
                <button class="btn btn-ghost btn-block" type="button" :disabled="pwdSaving" @click="closePwd">取消</button>
                <button class="btn btn-primary btn-block" type="submit" :disabled="pwdSaving">
                  {{ pwdSaving ? '提交中…' : '确认修改' }}
                </button>
              </div>
            </form>
          </div>
        </div>
      </Transition>
    </Teleport>

    <KycModal
      :open="kycOpen"
      :get-token="fetchKycToken"
      :mode="kycMode"
      @close="kycOpen = false"
      @status="onKycStatus"
    />

    <DemoModal
      :open="demo.open"
      :title="demo.title"
      :text="demo.text"
      :confirm="demo.confirm"
      :danger="demo.danger"
      @ok="runDemoAction"
      @close="demo.open = false"
    />
  </DefaultLayout>
</template>
