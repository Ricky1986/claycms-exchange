// 后端 REST 客户端：cex-go 鉴权等接口。
// Base URL 由 plugins/api-base.client.js 从 runtimeConfig.public.apiBase 注入
// （对应 .env 里的 NUXT_PUBLIC_API_BASE，模板见 .env.example）。
// 这是普通模块、不是 composable，所以用 setApiBase/apiBase 存取，而不是 useRuntimeConfig。
// 其他模块请复用 apiBase()，不要再写死地址。
// 空字符串表示同源部署：Docker 单镜像里 cex-go 同时托管前端和 /v1 接口，
// 此时请求直接发相对路径（fetch('/v1/...')）即可，不需要知道域名。
let API_BASE = ''

export function setApiBase(base) {
  API_BASE = String(base ?? '').trim().replace(/\/+$/, '')
}

export function apiBase() {
  return API_BASE
}

// WebSocket 必须用绝对地址。同源部署时根据当前页面推导 ws:// 或 wss://。
export function wsBase() {
  if (API_BASE) return API_BASE.replace(/^http/, 'ws')
  if (typeof location === 'undefined') return ''
  return (location.protocol === 'https:' ? 'wss://' : 'ws://') + location.host
}

// 通用 JSON 请求。非 2xx 时抛出带后端 error 文案的 Error。
async function request(path, { method = 'GET', body, token } = {}) {
  const headers = { 'Content-Type': 'application/json' }
  if (token) headers['Authorization'] = `Bearer ${token}`

  let res
  try {
    res = await fetch(`${API_BASE}${path}`, {
      method,
      headers,
      body: body ? JSON.stringify(body) : undefined
    })
  } catch (err) {
    throw new Error('网络错误，请确认后端已启动')
  }

  let data = null
  try {
    data = await res.json()
  } catch (_) {
    /* 非 JSON 响应 */
  }

  if (!res.ok) {
    const err = new Error((data && data.error) || `请求失败（HTTP ${res.status}）`)
    // 带上状态码：调用方需要区分「令牌过期」这类要重新登录的情况和普通业务报错。
    err.status = res.status
    throw err
  }
  return data
}

// 登录：POST /v1/auth/login -> { token, user: { id, email } }
export function login(email, password) {
  return request('/v1/auth/login', { method: 'POST', body: { email, password } })
}

// 注册：POST /v1/auth/register -> { token, user: { id, email } }
export function register(email, password) {
  return request('/v1/auth/register', { method: 'POST', body: { email, password } })
}

// 当前用户资料（个人中心）：GET /v1/auth/me -> { id, email, display_name, created_at }
export function getMe(token) {
  return request('/v1/auth/me', { token })
}

// 修改昵称：POST /v1/auth/profile -> { display_name }
export function updateProfile(token, displayName) {
  return request('/v1/auth/profile', {
    method: 'POST',
    body: { display_name: displayName },
    token
  })
}

// 修改密码：POST /v1/auth/password -> { ok: true }
export function changePassword(token, oldPassword, newPassword) {
  return request('/v1/auth/password', {
    method: 'POST',
    body: { old_password: oldPassword, new_password: newPassword },
    token
  })
}

// 当前用户全部余额：GET /v1/account -> { balances: [{ asset, available, frozen }] }
export function getAccount(token) {
  return request('/v1/account', { token })
}

// ---------- 实名认证（Sumsub） ----------

// 实名状态：GET /v1/kyc/status
// -> { enabled, mode: 'sandbox'|'production'|'disabled', level_name,
//      status: 'not_started'|'pending'|'approved'|'resubmission'|'rejected',
//      applicant_id, review_answer, reject_labels }
// enabled=false 表示后端没配 Sumsub，个人中心退回本机演示开关。
export function getKycStatus(token) {
  return request('/v1/kyc/status', { token })
}

// 签发 WebSDK access token：POST /v1/kyc/token -> { token, mode, level_name }
// token 只能给当前 applicant 用，前端拿到后交给 snsWebSdk.init。
export function createKycToken(token) {
  return request('/v1/kyc/token', { method: 'POST', token })
}

// 单个交易对行情快照：GET /v1/ticker?symbol=BTCUSDT -> { last, ... }
// 个人中心估值用；余额里没有对应交易对的币种会 404，调用方自行忽略。
export function getTicker(symbol) {
  return request('/v1/ticker?symbol=' + encodeURIComponent(symbol))
}

// USD→CNY 汇率：GET /v1/fx/latest -> { rates: { CNY: 7.x } }（原样透传上游结构）
export function getFxLatest() {
  return request('/v1/fx/latest')
}

// 创建 C2C 法币订单：POST /v1/c2c/order -> { order: {...} }
export function createC2COrder(token, payload) {
  return request('/v1/c2c/order', { method: 'POST', body: payload, token })
}

// 查询本人的 C2C 订单：GET /v1/c2c/orders/:orderNo -> { order: {...} }
export function getC2COrder(token, orderNo) {
  return request('/v1/c2c/orders/' + encodeURIComponent(orderNo), { token })
}

// 本人的 C2C 订单列表（订单列表页）：GET /v1/c2c/orders -> { orders: [...] }
// 注意路径是复数 orders，与上面的单数 /v1/c2c/order（下单）不是一回事。
export function listC2COrders(token) {
  return request('/v1/c2c/orders', { token })
}

// 取消本人的待付款 C2C 订单：POST /v1/c2c/orders/:orderNo/cancel -> { order: {...} }
// 只放开 pending -> canceled，其余状态后端返回 400「订单已不可撤单」；
// 返回的 order 已经是 canceled，前端直接拿它替换本地那份即可，不用再查一次。
export function cancelC2COrder(token, orderNo) {
  return request('/v1/c2c/orders/' + encodeURIComponent(orderNo) + '/cancel', { method: 'POST', token })
}

// ---------- C2C 订单聊天 ----------

// 聊天记录：GET /v1/c2c/orders/:orderNo/messages?after_id=
// -> { messages, members, my_side, last_read_id, unread }
// after_id > 0 时只取该 id 之后的消息（断线重连补漏）。
export function getC2CMessages(token, orderNo, afterId = 0) {
  const q = afterId > 0 ? `?after_id=${encodeURIComponent(afterId)}` : ''
  return request('/v1/c2c/orders/' + encodeURIComponent(orderNo) + '/messages' + q, { token })
}

// 保存已读位置：POST /v1/c2c/orders/:orderNo/read { last_id }
export function markC2CRead(token, orderNo, lastId) {
  return request('/v1/c2c/orders/' + encodeURIComponent(orderNo) + '/read', {
    method: 'POST',
    body: { last_id: lastId },
    token
  })
}

// 全部订单未读数：GET /v1/c2c/unread -> { total, orders: { orderNo: n } }
export function getC2CUnread(token) {
  return request('/v1/c2c/unread', { token })
}

// 上传聊天图片：POST /v1/c2c/orders/:orderNo/image（multipart）-> { url }
// 不能复用 request()：它会强制 Content-Type: application/json，FormData 需要浏览器自己
// 生成带 boundary 的 multipart 头。
export async function uploadC2CChatImage(token, orderNo, file) {
  const form = new FormData()
  form.append('file', file)

  let res
  try {
    res = await fetch(`${API_BASE}/v1/c2c/orders/${encodeURIComponent(orderNo)}/image`, {
      method: 'POST',
      headers: { Authorization: `Bearer ${token}` },
      body: form
    })
  } catch (_) {
    throw new Error('网络错误，请确认后端已启动')
  }

  let data = null
  try { data = await res.json() } catch (_) { /* 非 JSON 响应 */ }
  if (!res.ok) throw new Error((data && data.error) || `上传失败（HTTP ${res.status}）`)
  return data
}

// 现货当前委托：GET /v1/orders -> { orders: [...] }
export function listSpotOrders(token) {
  return request('/v1/orders', { token })
}

// 现货历史委托：GET /v1/orders/history -> { orders: [...] }
export function listSpotOrderHistory(token) {
  return request('/v1/orders/history', { token })
}

// ---------- 闪兑（OKX Convert） ----------

// 可选币种与当前模式：GET /v1/swap/currencies -> { currencies: [{ ccy, min, max }], mode }
// mode = 'okx'（配置了 OKX 凭据、真实成交）| 'demo'（公开行情报价、站内记账）
export function getSwapCurrencies() {
  return request('/v1/swap/currencies')
}

// 询价：POST /v1/swap/quote { from_ccy, to_ccy, amount } -> { quote, mode }
// amount 传字符串，避免浮点在 JSON 里丢精度。报价有效期见 quote.expires_at。
export function createSwapQuote(token, payload) {
  return request('/v1/swap/quote', { method: 'POST', body: payload, token })
}

// 按报价成交：POST /v1/swap/execute { quote_id } -> { order, mode }
export function executeSwap(token, quoteId) {
  return request('/v1/swap/execute', {
    method: 'POST',
    body: { quote_id: quoteId },
    token
  })
}

// 闪兑记录：GET /v1/swap/orders -> { orders: [...], mode }
export function listSwapOrders(token) {
  return request('/v1/swap/orders', { token })
}

// ---------- P2P 广告市场 ----------

// 广告列表：GET /v1/p2p/ads?asset=&side=&pay_method=&amount=&limit=
// -> { ads: [{ id, side, asset, price, available, min_amount, max_amount,
//             pay_methods, merchant }], assets: [...], fiat }
// side 是吃单方方向：buy 表示我要买入（商家卖出），sell 反之。
// 公开接口，未登录也能浏览；返回的 assets 不受 asset 筛选影响，供币种切换使用。
export function listP2PAds(params = {}) {
  const q = new URLSearchParams()
  for (const k of ['asset', 'side', 'pay_method', 'amount', 'limit']) {
    const v = params[k]
    if (v !== undefined && v !== null && String(v) !== '') q.set(k, String(v))
  }
  const qs = q.toString()
  return request('/v1/p2p/ads' + (qs ? '?' + qs : ''))
}

// P2P 下单：POST /v1/p2p/orders { ad_id, amount, pay_method } -> { order }
// 价格、币种和方向都以广告为准，客户端只传法币总额，避免改价。
export function createP2POrder(token, payload) {
  return request('/v1/p2p/orders', { method: 'POST', body: payload, token })
}

// ---------- 法币充提 ----------

// 余额、限额与支付方式：GET /v1/fiat/account
// -> { account: { asset:'CNY', available, frozen }, policy: { deposit_min, ... }, mode }
export function getFiatAccount(token) {
  return request('/v1/fiat/account', { token })
}

// 充值：POST /v1/fiat/deposit { amount, pay_method }
// -> { order, account, mode }，account 是入账后的余额。
export function createFiatDeposit(token, payload) {
  return request('/v1/fiat/deposit', { method: 'POST', body: payload, token })
}

// 提现：POST /v1/fiat/withdraw
// { amount, pay_method, account_name, account_no, bank_name }
// -> { order, account, mode }，account 是扣款后的余额。
export function createFiatWithdraw(token, payload) {
  return request('/v1/fiat/withdraw', { method: 'POST', body: payload, token })
}

// 充提记录：GET /v1/fiat/orders?kind=deposit|withdraw&limit=50 -> { orders }
// kind 为空时返回两种类型，按创建时间倒序。
export function listFiatOrders(token, kind = '') {
  const q = kind ? '?kind=' + encodeURIComponent(kind) : ''
  return request('/v1/fiat/orders' + q, { token })
}
