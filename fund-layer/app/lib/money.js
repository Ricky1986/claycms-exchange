// 金额运算统一入口：前端算钱一律走 Decimal，避免二进制浮点在分位上的偏差。
// 舍入模式对齐后端 Go shopspring/decimal 的 Round(2)（正数即四舍五入）。
import Decimal from 'decimal.js'

Decimal.set({ precision: 40, rounding: Decimal.ROUND_HALF_UP })

export { Decimal }

// 后端金额字段是 DECIMAL 字符串；先 String() 再构造，别把已经带上浮点误差的 Number 喂进来。
// 无法解析（"."、"1.2.3"、Infinity）按 0 处理，由调用方的「格式不正确」校验兜住。
export function money(v) {
  if (v == null || v === '') return new Decimal(0)
  try {
    const d = new Decimal(String(v))
    return d.isFinite() ? d : new Decimal(0)
  } catch {
    return new Decimal(0)
  }
}

// 人民币按分对齐（对齐后端 amount.Round(2)）
export function round2(v) {
  return money(v).toDecimalPlaces(2, Decimal.ROUND_HALF_UP)
}

// 向下取到分：额度上限用，宁可少一分，不放行超额
export function floor2(v) {
  return money(v).toDecimalPlaces(2, Decimal.ROUND_DOWN)
}
