// 买币模块用到的数值格式化。
// 只保留本层需要的三个，宿主 lib/format.js 另有行情/时间等格式化，互不影响。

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
