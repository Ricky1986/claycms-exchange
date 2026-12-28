// C2C 下单接口：POST {apiBase}/v1/c2c/order -> { order: {...} }
// 与宿主 lib/api.js 里的同名接口同一协议；这里单独实现，
// 是为了让 layer 不依赖宿主的内部模块（apiBase 由调用方从 runtimeConfig 传入）。
//
// 错误约定：本层产生的错误 message 是 i18n 键（buy.error.*），由调用方翻译；
// 后端返回的 error 文案不是键，界面会原样展示（服务端消息不归前端翻译）。
// HTTP 失败时额外挂 status，供错误文案插值。
// 空字符串表示同源部署（Docker 单镜像），请求走相对路径。
export async function createC2COrder(apiBase, token, payload) {
  const base = String(apiBase ?? '').trim().replace(/\/+$/, '')

  let res
  try {
    res = await fetch(base + '/v1/c2c/order', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${token}`
      },
      body: JSON.stringify(payload)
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
