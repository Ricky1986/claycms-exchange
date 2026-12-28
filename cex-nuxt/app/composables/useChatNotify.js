// 全局聊天通知：登录后用一条不带 order 的 WebSocket 收「别的订单来了新消息」的提醒，
// 供导航上的未读徽标使用。模块级单例，SiteNav 与订单页共享同一份计数。
//
// 真正看某笔订单时，订单页自己的房间连接会负责收消息并把已读推给后端；
// 这里只统计「人不在那个订单页」时到达的消息，避免同一个页面里重复计数。
import { ref } from 'vue'
import { useRoute } from 'vue-router'
import { wsBase, getC2CUnread } from '../lib/api.js'

const total = ref(0)
const byOrder = ref({})
const connected = ref(false)

let routeRef = null
let ws = null
let currentToken = ''
let disposed = true
let retry = 0
let retryTimer = null
// 每收到一条 notify 自增。refresh() 在请求飞行途中如果涨过，说明服务端那份计数
// 可能比本地旧（请求先到、消息后到），这份响应就直接丢弃，避免把徽标数字改小。
let notifySeq = 0

const MAX_RECONNECT_MS = 15000

function viewingOrder(orderNo) {
  if (!routeRef) return false
  if (!routeRef.path.startsWith('/order/')) return false
  return String(routeRef.params.orderNo || '') === String(orderNo || '')
}

function scheduleReconnect() {
  if (disposed) return
  clearTimeout(retryTimer)
  const delay = Math.min(1000 * Math.pow(2, retry), MAX_RECONNECT_MS)
  retry += 1
  retryTimer = setTimeout(connect, delay)
}

function connect() {
  if (disposed || !currentToken) return
  if (ws) return

  let sock
  try {
    sock = new WebSocket(`${wsBase()}/v1/c2c/ws?token=${encodeURIComponent(currentToken)}`)
  } catch (_) {
    scheduleReconnect()
    return
  }
  ws = sock

  sock.onopen = () => {
    if (ws !== sock) return
    connected.value = true
    retry = 0
  }

  sock.onmessage = (ev) => {
    let data
    try { data = JSON.parse(ev.data) } catch (_) { return }
    if (data.type !== 'notify' || !data.order_no) return
    // 正在看这笔订单：订单页会收同一条消息并标已读，徽标不该再涨。
    if (viewingOrder(data.order_no)) return
    notifySeq += 1
    total.value += 1
    byOrder.value = {
      ...byOrder.value,
      [data.order_no]: (Number(byOrder.value[data.order_no]) || 0) + 1
    }
  }

  sock.onerror = () => { /* onclose 统一重连 */ }
  sock.onclose = () => {
    if (ws !== sock) return
    ws = null
    connected.value = false
    scheduleReconnect()
  }
}

async function refresh() {
  const t = currentToken
  if (!t) return
  const seq = notifySeq
  try {
    const data = await getC2CUnread(t)
    // 请求期间可能已经退出登录 / 换账号，晚到的响应不要覆盖新状态；
    // 期间来过 notify 的话服务端计数也可能落后，同样丢弃。
    if (currentToken !== t || seq !== notifySeq) return
    total.value = Number(data.total || 0)
    byOrder.value = data.orders || {}
  } catch (_) {
    /* 徽标失败不影响页面 */
  }
}

function start(token) {
  if (!token) {
    stop()
    return
  }
  if (!disposed && currentToken === token) return

  stop()
  currentToken = token
  disposed = false
  connect()
  refresh()
}

function stop() {
  disposed = true
  currentToken = ''
  retry = 0
  clearTimeout(retryTimer)
  retryTimer = null
  if (ws) {
    ws.onclose = null
    try { ws.close() } catch (_) { /* 已关闭 */ }
    ws = null
  }
  connected.value = false
  total.value = 0
  byOrder.value = {}
}

export function useChatNotify() {
  // useRoute 必须在 setup 里调用；SiteNav 每次挂载都会走到这里，
  // 拿到的 route 对象是全局响应式的，后续切页能直接读到最新值。
  if (!routeRef) {
    try { routeRef = useRoute() } catch (_) { routeRef = null }
  }
  return { total, byOrder, connected, start, stop, refresh }
}
