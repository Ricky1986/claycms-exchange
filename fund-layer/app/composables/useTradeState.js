import { ref } from 'vue'

// 买币 / 行情共用状态（模块级单例，避免购买卡与走势图父子组件层层传参）
export const currentSymbol = ref('USDT')       // 当前币种
export const FALLBACK_USDCNY = 6.72            // 汇率不可用时的离线参考值
export const usdCny = ref(FALLBACK_USDCNY)     // 美元→人民币汇率（购买卡轮询刷新）
export const rateLive = ref(false)             // 汇率是否为实时值（否则为离线参考）
