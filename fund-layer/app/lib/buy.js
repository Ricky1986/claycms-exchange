// 一键买币接口：GET /v1/buy/options、POST /v1/buy/orders。
//
// 错误约定与 lib/c2c.js 一致：本层错误 message 是 i18n 键（buy.error.*），
// 后端返回的 error 文案原样展示。HTTP 失败时额外挂 status。
//
// apiBase 由调用方从 runtimeConfig 传入，layer 不依赖宿主的内部模块。
// 空字符串表示同源部署（Docker 单镜像里前端与 cex-go 同域），请求走相对路径。
async function request(apiBase, token, path, { method = 'GET', body } = {}) {
  const base = String(apiBase ?? '').trim().replace(/\/+$/, '')

  let res
  try {
    res = await fetch(base + path, {
      method,
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${token}`
      },
      body: body ? JSON.stringify(body) : undefined
    })
  } catch (_) {
    throw new Error('buy.error.network')
  }

  let data = null
  try {
    data = await res.json()
  } catch (_) {
    /* 非 JSON 响应 */
  }

  if (!res.ok) {
    const err = new Error((data && data.error) || 'buy.error.request')
    err.status = res.status
    throw err
  }
  return data
}

// 询价：返回 asset / price / fx_rate / channels[]。
export function getBuyOptions(apiBase, token, { asset, quantity }) {
  const q = new URLSearchParams({
    asset: String(asset || ''),
    quantity: String(quantity ?? '')
  })
  return request(apiBase, token, '/v1/buy/options?' + q.toString())
}

// 下单：payload 由前端 adapter 组合，渠道差异见 app/adapters/。
export function createBuyOrder(apiBase, token, payload) {
  return request(apiBase, token, '/v1/buy/orders', { method: 'POST', body: payload })
}
