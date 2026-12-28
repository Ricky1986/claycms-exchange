<script setup>
definePageMeta({ title: '订单详情' })
// 订单详情 / 付款页：买币页下单成功后跳转到这里，路由为 /order/:orderNo。
// 数据一律来自后端（GET /v1/c2c/orders/:orderNo），不使用下单时留在内存里的订单对象——
// 刷新页面或直接把链接发给别人时都能正常打开。
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import DefaultLayout from '../../components/DefaultLayout.vue'
import DemoModal from '../../components/DemoModal.vue'
import { useAuth } from '../../composables/useAuth.js'
import { useAuthModal } from '../../composables/useAuthModal.js'
import { useOrderChat } from '../../composables/useOrderChat.js'
import { useChatNotify } from '../../composables/useChatNotify.js'
import { getC2COrder, cancelC2COrder, apiBase } from '../../lib/api.js'
import { fmtCNY, fmtPerUnit, fmtTime, p2 } from '../../lib/format.js'
import { payName } from '#fund/utils/fund.js'
import { C2C_STATUS_META, C2C_DEMO_PAYEE } from '../../data/site.js'

const route = useRoute()
const { state: auth } = useAuth()
const { open: openAuthModal } = useAuthModal()

const orderNo = computed(() => String(route.params.orderNo || ''))
const order = ref(null)
const loading = ref(false)
const error = ref('')

// 明细区的展开/收起。待付款的订单默认收起——此刻用户要做的是去付款，
// 明细只是备查；其余状态没有待办动作，默认摊开。
// 初值给 true，真正的默认值在 load() 拿到订单后按状态设定，用户点过之后不再自动改。
const rowsOpen = ref(true)

// ---------- 状态徽标 ----------
// 键与后端 models.C2CStatus* 一一对应。本期真正会写入的是 pending / canceled / expired，
// paid / completed 是数据库 ENUM 的预留值，先备好文案免得以后显示原始英文。
const statusMeta = computed(() => {
  if (!order.value) return { label: '', cls: 'neutral' }
  return C2C_STATUS_META[order.value.status] || { label: order.value.status, cls: 'neutral' }
})

// ---------- 倒计时（以后端 expires_at 为准，前端只负责显示） ----------
const now = ref(Date.now())
let timer = null

const remainMs = computed(() => {
  if (!order.value) return 0
  const t = new Date(order.value.expires_at).getTime()
  return isNaN(t) ? 0 : t - now.value
})
// 只有「待付款且未到点」才显示倒计时；已付款/已取消的单子不该再催付款。
const counting = computed(() => !!order.value && order.value.status === 'pending' && remainMs.value > 0)
const timeUp = computed(() => !!order.value && order.value.status === 'pending' && remainMs.value <= 0)

const countdown = computed(() => {
  const s = Math.max(0, Math.floor(remainMs.value / 1000))
  return p2(Math.floor(s / 60)) + ':' + p2(s % 60)
})

// ---------- 展示用格式化 ----------
// 买卖方向必须用「查看者」的视角：对手方打开同一笔订单时，后端返回的 order.side
// 仍是下单人的方向，直接用会把付款步骤、金额标签全部说反。
const viewSide = computed(() => (order.value && (order.value.my_side || order.value.side)) || '')
const isBuy = computed(() => viewSide.value === 'buy')
const coinText = computed(() => (order.value ? `${order.value.quantity} ${order.value.asset}` : ''))
const fiatText = computed(() => (order.value ? `¥ ${fmtCNY(Number(order.value.amount))}` : ''))
const priceText = computed(() => (order.value ? `¥ ${fmtPerUnit(Number(order.value.price))} / ${order.value.asset}` : ''))
const payText = computed(() => (order.value ? payName(order.value.pay_method) + 'C2C' : ''))

// 页面标题。卖出且待付款时用「等待买家付款」——这时候要等的是买家转钱过来，
// 「待付款」是站在买家角度的说法，挂在卖方页面上读着别扭。
// 其余状态（已取消 / 已超时…）买卖双方说法一致，直接用状态文案。
// 还没有订单时（未登录 / 加载中 / 加载失败）退回中性的「订单详情」。
const headTitle = computed(() => {
  if (!order.value) return '订单详情'
  if (!isBuy.value && order.value.status === 'pending') return '等待买家付款'
  return statusMeta.value.label
})

// 买卖方向决定两行金额的标签与位置，与确认弹窗里的规则保持一致
const coinLabel = computed(() => (isBuy.value ? '您将收到' : '您将出售'))
const fiatLabel = computed(() => (isBuy.value ? '您将支付' : '您将收到'))
const payLabel = computed(() => (isBuy.value ? '支付方式' : '收款方式'))

// ---------- 右侧聊天窗：真实 WebSocket 收发 ----------
// 历史消息走 REST，实时消息走 /v1/c2c/ws 的订单房间；消息落库，刷新页面不会丢。
// 对手方是真实账号（演示环境里是 seller@example.com），所以这里不再有写死的脚本。
const myId = computed(() => Number((auth.user && auth.user.id) || 0))
const { refresh: refreshUnread } = useChatNotify()

const chat = useOrderChat({
  orderNo,
  token: computed(() => auth.token),
  myId,
  // 待付款 / 已付款可聊；已取消、已超时、已完成只读。
  writable: computed(() => !!order.value && ['pending', 'paid'].includes(order.value.status)),
  onRead: () => refreshUnread()
})

const {
  messages: chatMessages,
  status: chatStatus,
  error: chatError,
  uploading: chatUploading,
  canSend: chatCanSend,
  counterparty,
  peerOnline,
  peerTyping,
  peerLastReadId
} = chat

const chatWritable = computed(
  () => !!order.value && ['pending', 'paid'].includes(order.value.status)
)

// 对手方昵称来自后端 user_profiles；查不到时退回身份名，聊天窗标题不会空着。
const counterpartyName = computed(() => {
  if (counterparty.value && counterparty.value.display_name) return counterparty.value.display_name
  return isBuy.value ? '卖家' : '买家'
})
const counterpartyInitial = computed(() => counterpartyName.value.slice(0, 1) || '对')
const chatOnline = computed(() => chatStatus.value === 'open' && peerOnline.value)
const chatStatusText = computed(() => {
  if (chatStatus.value === 'open') return peerOnline.value ? '在线' : '对方离线'
  if (chatStatus.value === 'connecting') return '连接中…'
  if (chatStatus.value === 'closed') return '已断开，正在重连…'
  return '未连接'
})

const draft = ref('')
const QUICK_PHRASES = ['已付款，请查收', '请尽快放币', '收款账号有误']

function sendDraft() {
  if (!draft.value.trim()) return
  if (chat.sendText(draft.value)) draft.value = ''
}

function sendQuick(text) {
  if (chat.sendText(text)) draft.value = ''
}

async function onPickImage(e) {
  const file = e.target.files && e.target.files[0]
  e.target.value = '' // 清空后连续选同一张也会触发 change
  if (file) await chat.sendImage(file)
}

function chatImageURL(path) {
  if (!path) return ''
  if (/^https?:\/\//.test(path)) return path
  return apiBase() + path
}

// 自己最后一条消息用来挂「已读 / 未读」：只标一条，整屏都是已读会很吵。
const lastMineId = computed(() => {
  for (let i = chatMessages.value.length - 1; i >= 0; i--) {
    const m = chatMessages.value[i]
    if (Number(m.sender_id) === myId.value) return Number(m.id)
  }
  return 0
})

function chatTime(s) {
  const d = new Date(s)
  if (isNaN(d.getTime())) return ''
  return `${p2(d.getHours())}:${p2(d.getMinutes())}`
}

// 消息区自动滚到底。用户往上翻历史时不强行拽回去（只在贴底或自己发消息时滚）。
const chatBody = ref(null)
function scrollChat(force = false) {
  nextTick(() => {
    const el = chatBody.value
    if (!el) return
    const nearBottom = el.scrollHeight - el.scrollTop - el.clientHeight < 120
    if (force || nearBottom) el.scrollTop = el.scrollHeight
  })
}
watch(() => chatMessages.value.length, (n, old) => {
  // 自己刚发出去的那条一定滚到底；其余按是否贴底决定。
  const last = chatMessages.value[chatMessages.value.length - 1]
  const mine = last && Number(last.sender_id) === myId.value
  scrollChat(mine || n <= old + 1)
})
onMounted(() => scrollChat(true))

// ---------- 付款步骤（仅「待付款」订单显示） ----------
// 后端本期没有确认付款的接口，第 2 步的按钮只做样式、恒为禁用，不产生任何状态流转；
// 文案里也不写「点击后订单将变为已付款」这类没发生的事。
const showSteps = computed(() => !!order.value && order.value.status === 'pending')

// 第 1 步下方那块信息面板：金额和方式取自订单，姓名取对手方档案。
// 账号仍是演示数据（site.js 的 C2C_DEMO_PAYEE）：本期没有收款账号表，
// 但姓名至少和聊天窗里那个人对得上了。
const payInfo = computed(() => {
  if (!order.value) return []
  const { amount, fiat, pay_method } = order.value
  return [
    { k: '总金额', v: `${fmtCNY(Number(amount))} ${fiat}`, mono: true },
    { k: '支付方式', v: payName(pay_method), mono: false },
    { k: '姓名', v: counterpartyName.value, mono: false },
    { k: '账号', v: C2C_DEMO_PAYEE.account, mono: true }
  ]
})

const steps = computed(() => {
  if (!order.value) return null
  const amount = `¥ ${fmtCNY(Number(order.value.amount))}`
  const pay = payName(order.value.pay_method)
  return isBuy.value
    ? {
        one: {
          title: `使用${pay}付款`,
          // 金额已经在收款信息里列过，这里只留付款时限
          desc: '请在付款时限内完成转账。'
        },
        two: {
          title: '点击「我已支付」以通知卖家',
          desc: '转账完成后点击确认，卖家核对收款后放币。',
          btn: '我已支付'
        }
      }
    : {
        one: {
          title: `等待买家通过${pay}付款`,
          desc: `买家会将 ${amount} 转到您的${pay}，请留意到账。`
        },
        two: {
          title: '确认「我已收款」',
          desc: '确认收到款项后，点击「我已收款」，系统将放币。',
          btn: '我已收款'
        }
      }
})

// ---------- 底部说明 ----------
// 随状态走，不能一律写「请向卖家转账」——撤单接口上线后「已取消」是真会走到的状态，
// 那时候再催人去转账就是错的。待付款单子上方已有两步流程，走不到这里。
const footNote = computed(() => {
  if (!order.value) return ''
  const pay = payText.value
  switch (order.value.status) {
    case 'paid':
      return isBuy.value
        ? '已确认付款，等待卖家核对收款后放币，放币后订单状态变为已完成。'
        : '买家已确认付款，请在核对到账后放币。'
    case 'completed':
      return '该订单已完成。'
    case 'canceled':
      return '该订单已取消，无需再付款。'
    case 'expired':
      return '该订单已超过付款时限，无法继续付款。'
    default:
      return isBuy.value
        ? `请使用${pay}向卖家转账。卖家确认收款后放币，订单状态随之变为已完成。`
        : `请等待买家通过${pay}向您转账。确认收款后放币，订单状态随之变为已完成。`
  }
})

// ---------- 弹窗（提示 / 二次确认） ----------
// 壳子在 components/DemoModal.vue，终端页的下单按钮也用它。
// dialog 为 null 表示不显示；onOk 为空就是纯提示（「我已支付」那种），
// 有 onOk 就是二次确认（撤单），这时候会多出一个返回按钮，且「确定」只有在 onOk 跑完才关窗。
const dialog = ref(null)     // { text, onOk?: () => Promise<void>, okText?, danger? }
const busy = ref(false)      // onOk 执行中：两个按钮都禁用，避免连点

// 传给 DemoModal 的展示值。没有弹窗时给一份空壳，省得模板里每行都判空；
// okText 缺省时传 undefined，正好落回组件自己的默认值「确定」。
const dialogView = computed(() => dialog.value || { text: '' })

// 「我已支付」是本期唯一不接后端的按钮，点了只弹窗、不发请求
function onConfirmPaid() {
  dialog.value = { text: '本页面是演示环境，不产生真实交易' }
}

// 「取消订单」：先问一句，确认后才真的去后端改状态
function askCancel() {
  dialog.value = {
    text: '您真的要取消订单吗？',
    okText: '确定取消',
    danger: true,
    onOk: doCancel
  }
}

async function doCancel() {
  busy.value = true
  try {
    const data = await cancelC2COrder(auth.token, orderNo.value)
    order.value = data.order      // 后端返回的就是 canceled，直接替换本地那份
    dialog.value = null
  } catch (e) {
    // 失败原因照原样给用户看（订单已不可撤单 / 网络错误…），不要吞掉
    dialog.value = { text: e.message || '取消失败，请稍后重试' }
  } finally {
    busy.value = false
  }
}

// 关窗。Esc / 点遮罩 / 关闭按钮也都走这里，请求进行中不让关的拦截在 DemoModal 里。
function dismissDialog() {
  dialog.value = null
}

// 「确定」只对二次确认有额外动作（撤单）；纯提示直接关，由弹窗组件自己收尾。
function onDialogOk() {
  if (dialog.value && dialog.value.onOk) dialog.value.onOk()
}

// ---------- 加载 ----------
async function load() {
  if (!auth.token) { order.value = null; error.value = ''; return }   // 未登录交给登录引导区
  loading.value = true
  error.value = ''
  try {
    const data = await getC2COrder(auth.token, orderNo.value)
    order.value = data.order
    // 这里是唯一会重置展开状态的地方（首次进入 / 换订单号 / 登录后重拉）
    rowsOpen.value = data.order.status !== 'pending'
  } catch (e) {
    order.value = null
    error.value = e.message || '订单加载失败'
  } finally {
    loading.value = false
  }
}

// 登录成功后自动把订单拉回来，不用手动刷新
watch(() => auth.token, load)
watch(orderNo, load)

// 订单拿到后启动聊天；退出登录 / 换订单时断开。只 watch 订单号：
// 倒计时结算会替换 order 对象但订单号不变，那不该把连接重建一遍。
watch(() => (order.value ? order.value.order_no : ''), (no) => {
  if (no) chat.start()
  else chat.stop()
}, { immediate: true })

// ---------- 倒计时归零：请后端把这单结算成「已超时」 ----------
// 后端没有定时任务，「过期结算」是挂在读接口上的（见 service/c2c.go 的
// expireStaleC2COrders），所以倒计时一到点就重新查一次订单 —— 这一次 GET 会让后端
// 把 expires_at 已过的单子改成 expired，返回的就是改完的那份，直接替换本地数据，
// 标题、提示条、按钮、明细都会跟着变。
//
// 不复用 load()：load 失败会清空订单、整页翻成「打不开这个订单」；而这里只是一次
// 后台结算，网络抖一下不该把用户正在看的订单抹掉，所以失败就保持原样。
//
// 不新增一个「把订单置为已超时」的接口：判据（expires_at 是否已过）始终在服务端，
// 那种接口除了把已有的结算语句再抄一遍，只会多出一个可被客户端触发的状态变更。
const settling = ref(false)
async function settleExpiry() {
  if (settling.value || !auth.token || !order.value) return
  settling.value = true
  try {
    const data = await getC2COrder(auth.token, orderNo.value)
    order.value = data.order
    // 结算成功后付款步骤区就没了，明细成了卡片的主要内容，跟着摊开
    rowsOpen.value = data.order.status !== 'pending'
  } catch (_) {
    /* 结算失败不改动页面：倒计时仍停在「已超时」，下次进页面会重新结算 */
  } finally {
    settling.value = false
  }
}

// watch 的是 timeUp（仍是 pending 且倒计时已归零），所以结算成功、状态变成 expired
// 之后这个条件自然为假，不会重复触发；失败时它也不变化，不会变成重试风暴。
// immediate 是为了兜住「本机时钟快于服务器」：那种情况下挂载时 timeUp 已经是 true，
// 不会有 false→true 的变化，没有 immediate 就永远不会去结算。
watch(timeUp, (up) => { if (up) settleExpiry() }, { immediate: true })

onMounted(() => {
  load()
  timer = setInterval(() => { now.value = Date.now() }, 1000)
})
onUnmounted(() => {
  clearInterval(timer)
  chat.stop()
})
</script>

<template>
  <DefaultLayout risk="风险提示：C2C 交易由买卖双方线下转账完成，请勿向陌生人转账，谨防诈骗。">
    <section class="wrap">
      <div :class="['order-page', { 'has-chat': !!order }]">
        <div class="order-head">
          <!-- 标题就是订单状态（待付款 / 已取消 / 已超时…，卖出待付款时是「等待买家付款」，
               见 headTitle），下面跟一行订单号。未登录 / 加载中 / 加载失败时显示「订单详情」。 -->
          <div class="order-head-main">
            <h1>{{ headTitle }}</h1>
            <p v-if="order" class="order-no">订单号：{{ order.order_no }}</p>
          </div>
        </div>

        <!-- 未登录：引导登录，登录后 watch 会自动加载 -->
        <div v-if="!auth.token" class="order-card order-center">
          <h2 class="oc-title">请先登录</h2>
          <p class="oc-sub">登录后即可查看该笔订单的付款信息。</p>
          <button class="btn btn-primary btn-block" type="button" @click="openAuthModal('login')">登录</button>
        </div>

        <!-- 加载中 -->
        <div v-else-if="loading" class="order-card order-center">
          <span class="order-spin"></span>
          <p class="oc-sub">正在加载订单…</p>
        </div>

        <!-- 加载失败（订单不存在 / 后端未启动） -->
        <div v-else-if="error" class="order-card order-center">
          <h2 class="oc-title">打不开这个订单</h2>
          <p class="oc-sub">{{ error }}</p>
          <div class="oc-actions">
            <button class="btn btn-ghost" type="button" @click="load">重试</button>
            <NuxtLink class="btn btn-primary" to="/coins">返回一键买币</NuxtLink>
          </div>
        </div>

        <!-- 订单：左侧订单卡，右侧聊天窗（订单加载出来才有意义，所以放在这个分支里） -->
        <template v-else-if="order">
          <div class="order-layout">
            <div>
              <div class="order-card">
                <!-- 卡片顶部原本还有一块「您将支付 / 金额 / 币数量 + 状态徽标」，按需求整块去掉。
                     金额在下方收款信息和明细里都有，状态已经提到页面标题上。 -->

                <!-- 付款时限：待付款时逐秒倒数，到点后转为超时提示 -->
                <div v-if="counting" class="oc-timer">
                  <span class="oc-timer-label">请在</span>
                  <span class="oc-timer-value mono">{{ countdown }}</span>
                  <span class="oc-timer-label">内完成付款</span>
                </div>
                <div v-else-if="timeUp" class="oc-timer over">
                  <span class="oc-timer-value mono">已超时</span>
                  <span class="oc-timer-label">该订单已超过付款时限</span>
                </div>

                <!-- 进行中的订单改成两步流程：左侧一条竖向进度线，圆点挂在线上 -->
                <ol v-if="showSteps" class="oc-steps">
                  <li class="oc-step on" aria-current="step">
                    <span class="oc-step-dot">1</span>
                    <div class="oc-step-body">
                      <p class="oc-step-title">{{ steps.one.title }}</p>

                      <!-- 信息面板：金额/方式来自订单，姓名/账号是演示数据。买卖两个方向都渲染 -->
                      <div class="oc-step-info">
                        <div v-for="r in payInfo" :key="r.k" class="oc-row">
                          <span class="k">{{ r.k }}</span>
                          <span :class="['v', { mono: r.mono }]">{{ r.v }}</span>
                        </div>
                      </div>
                      <p class="oc-step-desc">{{ steps.one.desc }}</p>
                    </div>
                  </li>
                  <li class="oc-step">
                    <span class="oc-step-dot">2</span>
                    <div class="oc-step-body">
                      <p class="oc-step-title">{{ steps.two.title }}</p>
                      <p class="oc-step-desc">{{ steps.two.desc }}</p>
                      <!-- 「我已支付」/「我已收款」只弹演示提示、不发请求；「取消订单」是真按钮，会走后端撤单。
                           撤单按钮只在买入方向给：卖出的单子不走这个入口（后端撤单接口买卖通用，
                           这里只是不给入口，不是后端限制）。 -->
                      <div class="oc-step-actions">
                        <button class="btn btn-primary btn-sm" type="button" @click="onConfirmPaid">{{ steps.two.btn }}</button>
                        <button v-if="isBuy" class="btn btn-ghost btn-sm" type="button" @click="askCancel">取消订单</button>
                      </div>
                    </div>
                  </li>
                </ol>

                <!-- 标题和三角形是同一个按钮：点文字或点三角形都能收起/展开，键盘也只有一个 Tab 停靠点。
                     button 是 phrasing content，放在 h2 里合法，「订单详情」仍是二级标题。 -->
                <h2 class="oc-rows-head">
                  <button
                    class="oc-rows-toggle" type="button" :class="{ open: rowsOpen }"
                    :aria-expanded="rowsOpen" aria-controls="oc-rows"
                    @click="rowsOpen = !rowsOpen"
                  >
                    <span class="oc-rows-title">订单详情</span>
                    <span class="chev" aria-hidden="true">▾</span>
                  </button>
                </h2>
                <div id="oc-rows" v-show="rowsOpen" class="oc-rows">
                  <div class="oc-row"><span class="k">订单号</span><span class="v mono">{{ order.order_no }}</span></div>
                  <div class="oc-row"><span class="k">交易方向</span><span class="v">{{ isBuy ? '买入' : '卖出' }}</span></div>
                  <div class="oc-row"><span class="k">{{ coinLabel }}</span><span class="v mono">{{ coinText }}</span></div>
                  <div class="oc-row"><span class="k">{{ fiatLabel }}</span><span class="v mono">{{ fiatText }}</span></div>
                  <div class="oc-row"><span class="k">单价</span><span class="v mono">{{ priceText }}</span></div>
                  <div class="oc-row"><span class="k">{{ payLabel }}</span><span class="v">{{ payText }}</span></div>
                  <div class="oc-row"><span class="k">下单时间</span><span class="v mono">{{ fmtTime(order.created_at) }}</span></div>
                  <div class="oc-row"><span class="k">付款截止</span><span class="v mono">{{ fmtTime(order.expires_at) }}</span></div>
                </div>
              </div>

              <!-- 说明文案只描述业务流程，不承诺本页会自行刷新：本期既没有轮询，也没有改状态的接口。
                   待付款订单上面已有两步流程，同样的话不再重复一遍。 -->
              <p v-if="!showSteps" class="order-note">{{ footNote }}</p>
            </div>

            <!-- 聊天窗：历史走 REST，实时收发走 WebSocket（见 useOrderChat）。
                 气泡以服务端回显为准，自己发的显示在右侧，对方在左侧。 -->
            <aside class="chat-panel">
              <div class="chat-head">
                <span class="chat-av">{{ counterpartyInitial }}</span>
                <div class="chat-who">
                  <span class="chat-name">{{ counterpartyName }}</span>
                  <span class="chat-status">
                    <i class="chat-dot" :class="{ off: !chatOnline }"></i>{{ chatStatusText }}
                  </span>
                </div>
              </div>

              <div ref="chatBody" class="chat-body">
                <template v-for="m in chatMessages" :key="m.id">
                  <div v-if="m.kind === 'system'" class="chat-sys">{{ m.content }}</div>
                  <div v-else :class="['chat-row', { mine: Number(m.sender_id) === myId }]">
                    <span v-if="Number(m.sender_id) !== myId" class="chat-av sm">{{ counterpartyInitial }}</span>
                    <div class="chat-stack">
                      <div v-if="m.kind === 'image'" class="chat-bubble chat-bubble-image">
                        <img :src="chatImageURL(m.content)" alt="聊天图片" loading="lazy" @load="scrollChat(true)" />
                      </div>
                      <div v-else class="chat-bubble">{{ m.content }}</div>
                      <span class="chat-meta">
                        <span class="chat-time">{{ chatTime(m.created_at) }}</span>
                        <span
                          v-if="Number(m.sender_id) === myId && Number(m.id) === lastMineId"
                          class="chat-read"
                        >{{ Number(peerLastReadId) >= Number(m.id) ? '已读' : '未读' }}</span>
                      </span>
                    </div>
                  </div>
                </template>

                <div v-if="peerTyping" class="chat-typing">{{ counterpartyName }} 正在输入…</div>
              </div>

              <div class="chat-input">
                <!-- 快捷语直接发；输入框 Enter 发送，输入时给对面一个「正在输入」提示。 -->
                <div class="chat-quick">
                  <button
                    v-for="q in QUICK_PHRASES"
                    :key="q"
                    type="button"
                    :disabled="!chatCanSend"
                    @click="sendQuick(q)"
                  >{{ q }}</button>
                </div>
                <div class="chat-compose">
                  <label class="chat-upload" :class="{ disabled: !chatCanSend }">
                    <input
                      type="file" accept="image/*" hidden
                      :disabled="!chatCanSend"
                      @change="onPickImage"
                    />
                    {{ chatUploading ? '上传中…' : '图片' }}
                  </label>
                  <input
                    v-model="draft"
                    type="text"
                    :disabled="!chatCanSend"
                    :placeholder="chatWritable ? '输入消息…' : '订单已结束，仅可查看'"
                    @keydown.enter.prevent="sendDraft"
                    @input="chat.notifyTyping()"
                  />
                  <button
                    class="chat-send" type="button"
                    :disabled="!chatCanSend || !draft.trim()"
                    @click="sendDraft"
                  >发送</button>
                </div>
                <p v-if="chatError" class="chat-err">{{ chatError }}</p>
                <p v-else-if="!chatWritable" class="chat-hint">订单已结束，聊天记录仍可查看。</p>
              </div>
            </aside>
          </div>
        </template>

      </div>
    </section>

    <!-- 弹窗：壳子在 components/DemoModal.vue，与登录弹窗同一套观感。
         撤单那种二次确认（dialog 带 onOk）会多一个返回按钮，且确定要等请求回来才关闭。 -->
    <DemoModal
      :open="!!dialog"
      :text="dialogView.text"
      :ok-text="dialogView.okText"
      :danger="!!dialogView.danger"
      :confirm="!!dialogView.onOk"
      :busy="busy"
      @ok="onDialogOk"
      @close="dismissDialog"
    />
  </DefaultLayout>
</template>
