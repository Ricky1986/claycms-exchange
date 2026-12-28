# cex-nuxt

`cex-vue`（Vue 3 + Vite + vue-router SPA）的 Nuxt 4 移植版。原项目保持不动，两者可并行运行。

## 运行

```bash
npm install
npm run dev        # http://localhost:3000
npm run build      # 生产构建（Node server）
npm run generate   # 纯静态产物，输出到 .output/public
```

## 环境变量

后端地址走 Nuxt runtimeConfig，不再用 `VITE_API_BASE`：

```bash
NUXT_PUBLIC_API_BASE=http://localhost:8080
```

复制 `.env.example` 为 `.env` 即可。生产构建时必须在构建环境里设置真实地址（如
`NUXT_PUBLIC_API_BASE=https://api.example.com npm run generate`），否则产物里会带上
`localhost`，访客会去连自己的 8080 端口。

Docker 单镜像部署（cex-go 同时托管前端和 `/v1`）是例外：构建时把
`NUXT_PUBLIC_API_BASE` 置空，请求走同源相对路径，WebSocket 按当前页面推导
`ws/wss`。`docker-push.sh` 默认就是这样构建的，详见根目录 `DOCKER.md`。

## 结构

```
app/
  app.vue          # 全局光斑/网格 + NuxtPage + AuthModal + 页面标题
  pages/           # 文件路由（含新增的 /account 个人中心）
  components/      # 与原项目一一对应
  composables/     # 行情、购买、终端、登录态等
  data/site.js     # 导航、页脚、币种元数据
  lib/             # api / http / format
  assets/css/      # main / buy / terminal / orders / account / swap / p2p
  plugins/
    api-base.client.js   # 把 runtimeConfig.public.apiBase 注入 lib/api.js
    i18n.client.js       # 创建 vue-i18n 实例（买币中英文案来自 fund-layer）
  router.options.ts      # 切页回顶
```

## 与原项目的差异

- `ssr: false`：保持纯客户端行为。页面依赖 WebSocket、localStorage、canvas 和
  lightweight-charts，不需要服务端渲染。
- `<router-link>` → `<NuxtLink>`；路由由 `pages/` 文件名生成。
- 页面标题：原 `router.afterEach` 改为各页 `definePageMeta({ title })` +
  `app.vue` 里的响应式 `useHead`，首屏也能正确设置。
- `lib/api.js` 的 `API_BASE` 改为插件注入：该模块不是 composable，不能直接调用
  `useRuntimeConfig()`；`usePriceChart` 里的汇率地址因此改为运行时拼接。
- 下单成功跳转从路由名 `{ name: 'order' }` 改为路径 `/order/xxx`（Nuxt 文件路由
  没有手写的 `order` 路由名）。

## 闪兑页（/swap）

顶部导航「闪兑」进入，左侧选币种和金额，右侧看余额与最近记录。

- 输入金额后 350ms 防抖自动询价，展示汇率、报价来源和倒计时；报价过期按钮变成「刷新报价」。
  倒计时用 250ms 的时钟刷新，不看浏览器时钟之外的任何客户端时间。
- 点成交先弹确认框，确认后才调 `/v1/swap/execute`；成交后刷新余额和记录，成功弹窗里给单号。
- 模式完全由后端决定：接口返回 `mode: "okx"` 显示「OKX 实盘」，`"demo"` 显示「演示模式」并
  在页头、确认框、结果框三处都写明「只做站内记账，不产生真实资金变动」。
- 币种选择器（`SwapCcySelect.vue`）下拉带搜索和余额，自动排除另一侧已选币种；余额侧栏点一行
  即把它设为兑出币种。
- 页面样式全部收在 `.swap-page` / `.swap-modal` 下（`assets/css/swap.css`），只复用全局的
  `.modal-*`、`.confirm-card`、`.btn` 和配色 token。

## P2P 交易页（/p2p）

顶部导航「P2P」进入，面向 C2C 广告市场：

- 买入 / 卖出两个方向切换。**方向的含义是「用户自己」**：买入列表展示商家出售的广告，
  卖出列表展示商家求购的广告；价格排序随方向变化（买入从低到高，卖出从高到低）。
- 币种、支付方式、金额三类筛选都直接传给 `GET /v1/p2p/ads`，由后端过滤；金额输入 300ms 防抖。
  币种列表取接口返回的 `assets`，当前币种没有广告时自动切到第一个可用币种。
- 广告行展示认证商家、完成单数/好评率/平均放币时间、单价、限额、剩余额度和支付方式。
  商家剩余额度按法币换算后与广告最高限额取小，作为弹窗里的可下单上限。
- 点「买入/卖出」弹确认框，只填法币金额（快捷最低/中间/最高）；币数量、支付方式和限额校验
  都在前端先算一遍，最终仍以后端返回为准。下单成功后直接跳 `/order/:orderNo`，付款倒计时和
  聊天沿用 C2C 订单页。
- 未登录点下单会先打开登录框，登录成功后自动回到原广告的确认框；关掉登录框则丢弃这次意图。
  自己发布的广告按钮置灰显示「我的广告」。接口本身也拒绝自交易。
- 页面样式收在 `.p2p-page` / `.p2p-modal`（`assets/css/p2p.css`），只复用全局 `.modal-*`、
  `.btn` 和配色 token。

## 法币充值 / 提现页（/fiat）

顶部导航「法币」进入，CNY 法币账户独立记账：

- 页面同时展示 CNY 可用/冻结余额与充提记录，充值/提现共用一张表单，用顶部 tab 切换。
  个人中心资产卡也加了「充值 / 提现」入口，CNY 余额会按 USD→CNY 汇率折算后计入总资产估值。
- 限额和支付方式取自 `GET /v1/fiat/account` 的 `policy`，前端只做即时提示；金额按分对齐后提交，
  最终以后端校验为准。提现支持「全部」按钮与银行卡/支付宝/微信三种收款方式。
- 演示口径：提交即记账，充值立即加 CNY 余额、提现立即扣款，成功弹窗会显示单号与最新余额；
  页面多处明确标注「不生成真实收款账号、不发生真实转账」。
- 提交成功后就地更新余额并把新记录插到列表顶部，不重新拉整页；记录可在全部/充值/提现之间筛选。
- 页面样式收在 `.fiat-page` / `.fiat-modal`（`assets/css/fiat.css`），沿用全局 `.modal-*`、
  `.btn` 与配色 token。

## 一键买币（/buy）

买币卡的「买入」支持多种支付渠道，渠道列表与报价全部由 `GET /v1/buy/options` 下发，
`POST /v1/buy/orders` 按 `channel` 下单。前端只负责展示和构造载荷，渠道逻辑都在后端
（详见 `fund-layer/README.md` 的「一键买币的 Adapter 模式」）。

- 四个渠道：`fiat_balance`（CNY 余额，免手续费）、`bank_card`（1.5%）、
  `third_party`（2.5%）、`p2p`（自动选最低价广告）。
- 渠道下拉里每个选项展示名称、说明、到账方式和「即时 / P2P」标签；不可用的渠道置灰并显示
  原因（余额不足、低于/高于限额、暂无广告、额度不足等）。
- 确认弹窗展示支付渠道、手续费、到账时间；法币余额渠道会显示扣款后的 CNY 余额。
- P2P 渠道下单后后端直接创建 C2C 订单并返回 `redirect`，前端跳到 `/order/:orderNo`，
  付款倒计时和聊天沿用 C2C 订单页；其余渠道下单即时到账，弹出成功弹窗并刷新报价。
- 卖出仍是原来的 C2C 流程（支付宝/微信线下转账），未做渠道化。

## 静态部署

`npm run generate` 会生成 `.output/public`。直接托管时，服务器需要把未知路径回退到
`200.html`（SPA fallback），否则刷新 `/order/xxx` 这类动态路由会 404。
