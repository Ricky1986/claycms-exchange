// fund-layer：买币模块（购买卡 + 行情轮询 + C2C 下单）。
//
// 宿主用法：nuxt.config.ts 里 `extends: ['../fund-layer']`，
// 然后 `<BuyCard />` 直接可用（组件由 layer 提供并自动注册）。
//
// 宿主需要提供的运行环境：
//   - composables/useAuth.js        -> 返回 { state: { token, user } }
//   - composables/useAuthModal.js   -> 返回 { open }
//   - runtimeConfig.public.apiBase  -> cex-go 后端地址
//   - 可选 runtimeConfig.public.orderPath（默认 '/order/'）
//   - 页面上给卡片套一层 .buy-wrap（样式选择器按这个父类收窄，见 buy-card.css）
import { fileURLToPath } from 'node:url'

// 用绝对路径：layer 里的 ~ / @ 始终指向「使用方」的 srcDir，
// 相对路径又受 cwd 影响，绝对路径是唯一不会解析错的方式。
const appDir = fileURLToPath(new URL('./app', import.meta.url))

export default defineNuxtConfig({
  // 宿主用 #fund/... 引用本层内部模块，省去 #layers/<name>/app/... 的长路径
  alias: {
    '#fund': appDir
  },

  // 组件自带样式，跟着 layer 一起注入
  css: [fileURLToPath(new URL('./app/assets/css/buy-card.css', import.meta.url))],

  runtimeConfig: {
    public: {
      // 下单成功后的跳转前缀，宿主可以覆盖（$orderPath$orderNo）
      orderPath: '/order/'
    }
  }
})
