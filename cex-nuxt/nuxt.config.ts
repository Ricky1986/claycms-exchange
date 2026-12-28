// Nuxt 配置：从 cex-vue（Vue 3 + Vite + vue-router SPA）迁移而来。
//
// ssr: false —— 保留原项目纯客户端行为。页面大量依赖 WebSocket / localStorage /
// canvas / lightweight-charts，且本就是个交易终端，不需要服务端渲染。
//
// 后端基址不再走 VITE_API_BASE，改由 runtimeConfig.public.apiBase 提供：
// 开发时读 .env 的 NUXT_PUBLIC_API_BASE，构建/运行时可用同名环境变量覆盖。
// app/lib/api.js 在 plugins/api-base.client.js 里拿到这个值。
export default defineNuxtConfig({
  // 买币模块（购买卡 + 行情轮询 + C2C 下单 + 卡片样式）拆成了独立的 layer 项目。
  // 组件 <BuyCard />、#fund/utils/fund.js 等都由它提供。
  extends: ['../fund-layer'],

  compatibilityDate: '2025-07-15',
  ssr: false,
  devtools: { enabled: false },

  css: [
    '~/assets/css/main.css',
    '~/assets/css/buy-layout.css',
    '~/assets/css/terminal.css',
    '~/assets/css/orders.css',
    '~/assets/css/account.css',
    '~/assets/css/swap.css',
    '~/assets/css/p2p.css',
    '~/assets/css/fiat.css'
  ],

  runtimeConfig: {
    public: {
      apiBase: 'http://localhost:8080'
    }
  },

  app: {
    head: {
      // lang 由 app.vue 按当前语言动态设置（买了英文后要跟着变），这里不再写死
      title: 'ClayCMS 交易所',
      meta: [
        { name: 'viewport', content: 'width=device-width, initial-scale=1.0' }
      ]
    }
  }
})
