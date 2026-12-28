# fund-layer

ClayCMS 买币模块的 Nuxt layer：购买卡组件 + 行情轮询 + 多渠道买币（Adapter）+ C2C 下单 + 卡片样式。

## 宿主怎么接

```ts
// 宿主 nuxt.config.ts
export default defineNuxtConfig({
  extends: ['../fund-layer']
})
```

- 组件 `<BuyCard />` 自动注册，无需 import。
- 卡片样式随 layer 注入（`.buy-wrap .buy-card` 等选择器），宿主页面给卡片套一层 `.buy-wrap` 即可。

## 本层提供

| 路径 | 内容 |
| --- | --- |
| `app/components/BuyCard.vue` | 购买卡（买卖切换、支付渠道、确认弹窗、成功弹窗、下单、中/EN/اردو 切换） |
| `app/composables/useBuyQuote.js` | 行情轮询（币安现价 × USD/CNY）、C2C 卖出下单状态机 |
| `app/composables/useBuyChannels.js` | 一键买币各渠道报价（防抖、序号防竞态、自动选中首个可用渠道） |
| `app/composables/useTradeState.js` | 当前币种 / 汇率等共享状态（走势图也可用） |
| `app/adapters/` | 前端渠道元数据 + 下单载荷构造（`fiatBalance` / `bankCard` / `thirdParty` / `p2p`） |
| `app/lib/buy.js` | `GET /v1/buy/options`、`POST /v1/buy/orders` |
| `app/utils/fund.js` | `BUY_COINS`、`BUY_META`、`PAY_METHODS`、`payName` |
| `app/i18n/` | 买币文案（`zh-CN.js` / `en.js` / `ur.js`）、`MESSAGES`、`LOCALES`、`dirOf`、`LOCALE_KEY` |
| `app/lib/` | 超时 JSON 请求、数值格式化、金额运算（`money.js`）、C2C 下单 |
| `#fund/...` | 宿主引用上述内部模块的别名 |

## 宿主必须提供

- `composables/useAuth.js` → `{ state: { token, user } }`
- `composables/useAuthModal.js` → `{ open }`
- `runtimeConfig.public.apiBase` → 后端地址（`NUXT_PUBLIC_API_BASE`）
- 可选 `runtimeConfig.public.orderPath`（默认 `/order/`），下单成功后跳 `orderPath + order_no`
- `vue-i18n` 依赖 + 全局 i18n 实例（`legacy: false`），messages 合并 `#fund/i18n/index.js` 的 `MESSAGES`。
- `decimal.js` 依赖（`app/lib/money.js` 的金额运算用；宿主 `npm install` 会一并装上）。
  宿主插件参考实现：`cex-nuxt/app/plugins/i18n.client.js`（负责默认语言、`localStorage` 记忆与 `<html lang>` 同步）。
- 给卡片外层 `.buy-wrap` 绑定 `:dir="dirOf(locale)"`（乌尔都语为 `rtl`）。方向只作用于买币容器，
  不要设到 `<html>`，否则未翻译的站点外壳会跟着镜像。参考 `cex-nuxt/app/composables/useLocaleDir.js`。

## 一键买币的 Adapter 模式

买币（tab「买入」）的支付渠道拆成前后端两层 Adapter：

- 后端 `GET /v1/buy/options` 返回渠道数组，每项带价格、手续费、限额、到账方式和禁用原因；
  `POST /v1/buy/orders` 按 `channel` 分发。前端**不判断渠道逻辑**，只渲染后端给的字段。
- 前端 `app/adapters/<channel>.js` 只负责展示元数据（图标、i18n 键）和构造下单载荷：

  ```js
  export default {
    key: 'bank_card',
    labelKey: 'buy.channel.bankCard',
    descKey: 'buy.channelDesc.bankCard',
    ic: '卡', icEn: 'C', cls: 'card',
    createPayload({ asset, quantity }) {
      return { channel: 'bank_card', asset, quantity: String(quantity) }
    }
  }
  ```

  `app/adapters/index.js` 汇总成 `BUY_ADAPTERS`，`adapterOf(key)` 取对应项；后端出现前端没有的
  渠道时退化为通用样式，不会报错。
- `useBuyChannels` 以币种、数量、token 为输入，数量输入 300ms 防抖，请求带序号防止慢响应覆盖
  新报价。登录后自动选中第一个 `enabled` 的渠道；用户手动选过之后不再自动切换。
  未登录不发请求，给每个渠道一个 `reason: 'login'` 的占位项，仍能展示有哪些支付方式。
- P2P 渠道的下单载荷带 `ad_id` / `amount` / `pay_method`；后端返回 `redirect` 时前端跳转订单页，
  其余渠道展示成功弹窗（单号、渠道、到账数量、实付、手续费）。
- 卖出仍走原来的 C2C `POST /v1/c2c/order`（支付宝/微信线下转账），不受这套渠道影响。

新增渠道：后端实现 `BuyAdapter` 并加进 `buyAdapters()`，前端加一个 adapter 文件与对应 i18n 键
（`buy.channel.*`、`buy.channelDesc.*`、`buy.reason.*`）即可，`BuyCard.vue` 无需改动。

## 注意

- layer 文件里的 `~` 指向**使用方**的 `srcDir`，不是 layer 自己；本层内部一律用相对路径。
- 层内 `nuxt.config.ts` 的 css / alias 用 `import.meta.url` 解析绝对路径，避免被解析到宿主目录。
- 层内错误（`app/lib/c2c.js`）的 message 是 i18n 键（`buy.error.*`），由 `useBuyQuote` 翻译后再展示；
  后端返回的 error 文案不是键，界面原样展示。
- RTL 样式写在 `buy-card.css` 的 `[dir="rtl"]` 规则里：左右方向用逻辑属性（`margin-inline-*`、
  `inset-inline-*`），买卖 tab 的斜缝/圆角单独镜像；金额、币种和图表保持 LTR。
