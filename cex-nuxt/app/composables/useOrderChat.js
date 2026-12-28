// 订单聊天：历史记录走 REST，实时收发走 WebSocket。
//
// 消息以服务端回显为准（不在本地先插一条），所以 id、时间、发送者都是后端认可的值；
// 断线重连时用 after_id 把漏掉的补回来，重复消息按 id 去重。
import { ref, computed } from 'vue'
import { wsBase, getC2CMessages, markC2CRead, uploadC2CChatImage } from '../lib/api.js'

const TYPING_CLEAR_MS = 3500
const TYPING_SEND_GAP_MS = 1200
const MAX_RECONNECT_MS = 15000
const MAX_IMAGE_BYTES = 5 * 1024 * 1024

export function useOrderChat({ orderNo, token, myId, writable, onRead }) {
  const messages = ref([])
  const members = ref([])
  const mySide = ref('')
  const lastReadId = ref(0)
  const peerLastReadId = ref(0)
  const onlineIds = ref([])
  const typingIds = ref([])
  const status = ref('idle') // idle | connecting | open | closed
  const error = ref('')
  const unread = ref(0)
  const uploading = ref(false)

  let ws = null
  let disposed = true
  let retry = 0
  let retryTimer = null
  let errorTimer = null
  let startedFor = ''
  let baseTitle = ''
  let lastTypingSent = 0
  const typingTimers = new Map()

  // writable 由订单状态决定；连接断了也不能发。uploading 期间禁用发送，避免连点。
  const canSend = computed(() => status.value === 'open' && !!writable.value && !uploading.value)

  const counterparty = computed(
    () => members.value.find((m) => Number(m.user_id) !== Number(myId.value)) || null
  )
  const peerOnline = computed(
    () => !!counterparty.value && onlineIds.value.includes(Number(counterparty.value.user_id))
  )
  const peerTyping = computed(
    () => !!counterparty.value && typingIds.value.includes(Number(counterparty.value.user_id))
  )

  function wsURL() {
    return `${wsBase()}/v1/c2c/ws?token=${encodeURIComponent(token.value)}&order=${encodeURIComponent(orderNo.value)}`
  }

  function appendMessage(m) {
    if (!m || !m.id) return
    if (messages.value.some((x) => Number(x.id) === Number(m.id))) return
    // 历史补齐和实时推送可能交错到达，按 id 插入，刷新后顺序才是稳定的。
    const i = messages.value.findIndex((x) => Number(x.id) > Number(m.id))
    if (i === -1) messages.value.push(m)
    else messages.value.splice(i, 0, m)
  }

  async function loadHistory() {
    const data = await getC2CMessages(token.value, orderNo.value)
    messages.value = data.messages || []
    members.value = data.members || []
    mySide.value = data.my_side || ''
    lastReadId.value = Number(data.last_read_id || 0)
    peerLastReadId.value = Number(data.peer_last_read_id || 0)
    unread.value = Number(data.unread || 0)
    syncTitle()
  }

  // 连上后再补一次：REST 历史与 WS 建连之间可能刚好有消息。
  async function catchUp() {
    const last = messages.value.length ? Number(messages.value[messages.value.length - 1].id) : 0
    if (!last) return
    try {
      const data = await getC2CMessages(token.value, orderNo.value, last)
      for (const m of data.messages || []) appendMessage(m)
      if (Array.isArray(data.members) && data.members.length) members.value = data.members
      if (data.my_side) mySide.value = data.my_side
    } catch (_) {
      /* 补漏失败不影响实时消息，重连时会再补 */
    }
  }

  function syncTitle() {
    if (!baseTitle) return
    document.title = unread.value > 0 ? `(${unread.value}) ${baseTitle}` : baseTitle
  }

  function restoreTitle() {
    if (baseTitle) document.title = baseTitle
  }

  function markRead() {
    const last = messages.value.length ? Number(messages.value[messages.value.length - 1].id) : 0
    if (!last || last <= lastReadId.value) return

    lastReadId.value = last
    unread.value = 0
    restoreTitle()

    if (ws && status.value === 'open') {
      ws.send(JSON.stringify({ type: 'read', last_id: last }))
    }
    // 全局徽标也要跟着清：WS 可能已经断了，所以这里再用 REST 落一次。
    markC2CRead(token.value, orderNo.value, last)
      .then(() => { if (onRead) onRead(orderNo.value) })
      .catch(() => { /* 已读失败不影响聊天 */ })
  }

  function onVisibility() {
    if (document.hidden) return
    unread.value = 0
    restoreTitle()
    markRead()
  }

  function addTyping(uid) {
    const id = Number(uid)
    if (id === Number(myId.value)) return
    if (!typingIds.value.includes(id)) typingIds.value.push(id)
    clearTimeout(typingTimers.get(id))
    typingTimers.set(id, setTimeout(() => {
      typingIds.value = typingIds.value.filter((x) => x !== id)
      typingTimers.delete(id)
    }, TYPING_CLEAR_MS))
  }

  function onIncoming(m) {
    appendMessage(m)
    if (!m) return

    const mine = Number(m.sender_id) === Number(myId.value)
    if (mine) {
      // 自己发的消息说明人就在页面上，顺手把已读推到最后一条。
      if (!document.hidden) markRead()
      return
    }

    if (document.hidden) {
      unread.value += 1
      syncTitle()
    } else {
      markRead()
    }
  }

  function onReadEvent(data) {
    const id = Math.max(0, Number(data.last_id || 0))
    if (Number(data.user_id) === Number(myId.value)) {
      lastReadId.value = Math.max(lastReadId.value, id)
    } else {
      peerLastReadId.value = Math.max(peerLastReadId.value, id)
    }
  }

  function flashError(msg) {
    error.value = msg || '发送失败'
    clearTimeout(errorTimer)
    errorTimer = setTimeout(() => { error.value = '' }, 4000)
  }

  function handleEvent(data) {
    switch (data && data.type) {
      case 'message':
        onIncoming(data.message)
        break
      case 'presence':
        onlineIds.value = Array.isArray(data.online_ids) ? data.online_ids.map(Number) : []
        break
      case 'typing':
        addTyping(data.user_id)
        break
      case 'read':
        onReadEvent(data)
        break
      case 'error':
        flashError(data.error)
        break
      default:
        break
    }
  }

  function scheduleReconnect() {
    if (disposed) return
    clearTimeout(retryTimer)
    const delay = Math.min(1000 * Math.pow(2, retry), MAX_RECONNECT_MS)
    retry += 1
    retryTimer = setTimeout(connect, delay)
  }

  function connect() {
    if (disposed || !token.value || !orderNo.value) return
    if (ws && (status.value === 'open' || status.value === 'connecting')) return

    status.value = 'connecting'
    let sock
    try {
      sock = new WebSocket(wsURL())
    } catch (_) {
      status.value = 'closed'
      scheduleReconnect()
      return
    }
    ws = sock

    sock.onopen = () => {
      if (ws !== sock) return
      status.value = 'open'
      retry = 0
      error.value = ''
      catchUp()
      markRead()
    }

    sock.onmessage = (ev) => {
      let data
      try { data = JSON.parse(ev.data) } catch (_) { return }
      handleEvent(data)
    }

    sock.onerror = () => { /* 浏览器随后一定会触发 onclose，统一在那里重连 */ }
    sock.onclose = () => {
      if (ws !== sock) return
      ws = null
      status.value = 'closed'
      scheduleReconnect()
    }
  }

  function resetState() {
    messages.value = []
    members.value = []
    mySide.value = ''
    lastReadId.value = 0
    peerLastReadId.value = 0
    onlineIds.value = []
    typingIds.value = []
    unread.value = 0
    error.value = ''
    uploading.value = false
  }

  function stop(restore = true) {
    disposed = true
    startedFor = ''
    clearTimeout(retryTimer)
    clearTimeout(errorTimer)
    retryTimer = null
    retry = 0
    if (ws) {
      ws.onclose = null
      try { ws.close() } catch (_) { /* 已关闭 */ }
      ws = null
    }
    typingTimers.forEach((t) => clearTimeout(t))
    typingTimers.clear()
    status.value = 'idle'
    document.removeEventListener('visibilitychange', onVisibility)
    if (restore) restoreTitle()
  }

  async function start() {
    if (!token.value || !orderNo.value) return
    if (!disposed && startedFor === orderNo.value && status.value !== 'closed') return
    stop(false)
    resetState()
    disposed = false
    startedFor = orderNo.value
    baseTitle = document.title || baseTitle

    document.addEventListener('visibilitychange', onVisibility)

    try {
      await loadHistory()
    } catch (e) {
      error.value = e.message || '聊天记录加载失败'
      // 历史失败就不再建连：多半是没权限或订单不存在，WS 也会被拒。
      disposed = true
      status.value = 'closed'
      return
    }
    connect()
  }

  function notifyTyping() {
    const now = Date.now()
    if (now - lastTypingSent < TYPING_SEND_GAP_MS) return
    lastTypingSent = now
    if (ws && status.value === 'open') ws.send(JSON.stringify({ type: 'typing' }))
  }

  function sendText(text) {
    const t = String(text || '').trim()
    if (!t || !canSend.value) return false
    ws.send(JSON.stringify({ type: 'send', kind: 'text', content: t }))
    return true
  }

  async function sendImage(file) {
    if (!file || !canSend.value) return false
    if (!String(file.type || '').startsWith('image/')) {
      flashError('请选择图片文件')
      return false
    }
    if (file.size > MAX_IMAGE_BYTES) {
      flashError('图片不能超过 5MB')
      return false
    }

    uploading.value = true
    error.value = ''
    try {
      const data = await uploadC2CChatImage(token.value, orderNo.value, file)
      if (ws && status.value === 'open') {
        ws.send(JSON.stringify({ type: 'send', kind: 'image', content: data.url }))
      }
      return true
    } catch (e) {
      flashError(e.message || '图片上传失败')
      return false
    } finally {
      uploading.value = false
    }
  }

  return {
    messages,
    members,
    mySide,
    lastReadId,
    peerLastReadId,
    onlineIds,
    typingIds,
    status,
    error,
    unread,
    uploading,
    canSend,
    counterparty,
    peerOnline,
    peerTyping,
    start,
    stop,
    sendText,
    sendImage,
    notifyTyping,
    markRead
  }
}
