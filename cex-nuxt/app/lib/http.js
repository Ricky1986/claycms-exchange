// 带超时的 REST JSON 请求（币安 / open.er-api 通用）
export function getJSON(url, ms) {
  return new Promise((resolve, reject) => {
    const ctrl = typeof AbortController !== 'undefined' ? new AbortController() : null
    const timer = setTimeout(() => { if (ctrl) ctrl.abort() }, ms || 15000)
    fetch(url, ctrl ? { signal: ctrl.signal } : {})
      .then((r) => { if (!r.ok) throw new Error('HTTP ' + r.status); return r.json() })
      .then(resolve)
      .catch(reject)
      .then(() => clearTimeout(timer))
  })
}
