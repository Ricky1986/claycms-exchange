// 数值格式化工具（行情页 / 终端共用）

// 价格小数位：>=1 → 2 位；<1 → 4 位（更小的币种继续放宽）
export function decimals(price) {
  const p = Math.abs(price)
  if (p >= 1) return 2
  if (p >= 0.01) return 4
  if (p >= 0.0001) return 6
  return 8
}

export function fmtPrice(p, d) {
  return p.toLocaleString('en-US', { minimumFractionDigits: d, maximumFractionDigits: d })
}

// 美元金额（紧凑记法，如 $1.24B）
export function fmtUsd(n) {
  return new Intl.NumberFormat('en-US', {
    style: 'currency', currency: 'USD', notation: 'compact', maximumFractionDigits: 2
  }).format(n)
}

// 人民币金额
export function fmtCNY(n) {
  return n.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

// 单个币种的 CNY 单价：<1 时保留更多小数
export function fmtPerUnit(n) {
  const d = n >= 1 ? 2 : 4
  return n.toLocaleString('zh-CN', { minimumFractionDigits: d, maximumFractionDigits: d })
}

export function p2(n) {
  return (n < 10 ? '0' : '') + n
}

// 时间戳：2026-09-15T11:10:08+08:00 -> 2026-09-15 11:10
// DSN 带 loc=Local，后端返回的是带 +08:00 的 RFC3339，Date 能直接解析。
export function fmtTime(v) {
  const d = new Date(v)
  if (isNaN(d)) return '—'
  return `${d.getFullYear()}-${p2(d.getMonth() + 1)}-${p2(d.getDate())} ${p2(d.getHours())}:${p2(d.getMinutes())}`
}
