# cex-go 后端

ClayCMS 交易所的 Go 后端：用户注册/登录、余额、现货下单撮合、成交记录与行情接口，
以及 C2C 法币订单与订单内的 WebSocket 双方聊天、对接 OKX 的闪兑（Convert）、
法币充值/提现（CNY 法币账户）、多渠道一键买币（Adapter 模式）。

## 技术栈

- Go 1.23 + Gin
- MySQL/MariaDB（`database/sql` + `go-sql-driver/mysql`，手写 SQL）
- JWT 鉴权（`golang-jwt`）+ bcrypt 密码
- `shopspring/decimal` 精确金额计算
- `gorilla/websocket` 订单聊天（单进程内存广播，不依赖 Redis）

## 启动

```bash
cd cex-go
go mod tidy
go run .
```

> 若 `go mod tidy` 因默认代理 `proxy.golang.org` 不可达而失败，改用国内代理：
> `GOPROXY=https://goproxy.cn,direct go mod tidy`

数据库账号放当前目录的 `.env` 里（`CEX_DB_USER` / `CEX_DB_PASS`），该文件不入库；模板见
[.env.example](.env.example)，全部配置项都在那里，均有默认值。

`.env` 在启动时自动加载（`config/dotenv.go`，无第三方依赖），且**不覆盖已存在的环境变量**——
所以生产上仍可用真实环境变量压过它。文件不存在时按默认值走：`localhost:3306`、用户 `root`、
空密码，自动创建 `cex` 库并建表、写入交易对与演示账户。

演示账户：`demo@example.com` / `demo1234`（预置 USDT/BTC/ETH/SOL/BNB 余额）。

聊天对手方：`seller@example.com` / `demo1234`（昵称「心如止水」）。新下的 C2C 订单会自动把
它加为对手方，所以开两个浏览器分别登录这两个账号，就能真的互相收发消息。

P2P 商家（演示数据，密码同为 `demo1234`）：`p2p-haitun@example.com`（海豚数科）、
`p2p-xinghe@example.com`（星河兑换）、`p2p-jinsha@example.com`（金沙商行）。库里的
`p2p_ads` 为空时，启动会自动写入这三位商家的认证信息与 12 条 BTC/ETH/USDT/SOL 广告。

图片上传目录由 `CEX_UPLOAD_DIR`（默认 `./uploads`，已加入 `.gitignore`）和
`CEX_MAX_UPLOAD_MB`（默认 `5`）控制。

闪兑支持两种模式，由 OKX 凭据是否齐全自动决定：

| 配置 | 模式 | 行为 |
|---|---|---|
| `CEX_OKX_API_KEY` + `CEX_OKX_SECRET_KEY` + `CEX_OKX_PASSPHRASE` 全部配置 | `okx` | 报价与成交都调 OKX `/api/v5/asset/convert/*`，用 OKX 账户资金真实成交；站内账本同步扣加 |
| 任意一项缺失 | `demo` | 用 OKX 公开行情 `market/ticker` 算价（10 秒缓存），只动站内账本，不产生真实资金流动 |

其余可选项：`CEX_OKX_BASE_URL`（默认 `https://www.okx.com`）、`CEX_OKX_SIMULATED`
（`true` 时带 `x-simulated-trading: 1`，走 OKX 模拟盘）。建议只申请 **Trade 权限**的 API Key，
不要开提现权限。

## 实名认证（Sumsub）

个人中心的「身份认证」接入了 Sumsub WebSDK。**没有公司也可以联调**：在
[cockpit.sumsub.com](https://cockpit.sumsub.com) 用工作邮箱注册，右上角切到 **Sandbox**，
创建一对 app token / secret（token 以 `sbx:` 开头），填进 `.env` 即可：

```bash
CEX_SUMSUB_APP_TOKEN=sbx:...
CEX_SUMSUB_SECRET_KEY=...
CEX_SUMSUB_LEVEL_NAME=basic-kyc-level
```

- `CEX_SUMSUB_LEVEL_NAME` 必须和 Dashboard 里已存在的 Verification level 完全一致（区分大小写）。
- 两项凭据缺任意一项时，`/v1/kyc/*` 返回「未配置」，前端退回本机演示开关，页面不会坏。
- Sandbox 免费、不绑卡、无真实审核，最多 500 个 applicant / 24 小时。用 Sumsub 官方的
  [测试证件模板](https://docs.sumsub.com/docs/verification-document-templates) 造通过/拒绝结果，
  不要上传真实证件。
- 生产环境的 Webhook 必须是 HTTPS 公网地址：Dashboard → Webhooks，签名密钥填到
  `CEX_SUMSUB_WEBHOOK_SECRET`；留空时回落到 `CEX_SUMSUB_SECRET_KEY`。本地开发收不到回调，
  `/v1/kyc/status` 每次请求会主动向 Sumsub 查一次结果，刷新页面就能看到审核状态。
- 上 Production 前还要在 Dashboard 的 WebSDK 设置里登记允许的域名（含 `https://`），
  sandbox 联调一般不受此限制。

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/v1/kyc/status` | 实名状态 `{enabled,mode,level_name,status,applicant_id,review_answer,reject_labels}`；`status` 为 `not_started/pending/approved/resubmission/rejected` |
| POST | `/v1/kyc/token` | 签发 WebSDK access token `{token,mode,level_name}`，有效期 10 分钟 |
| POST | `/v1/kyc/webhook` | Sumsub 回调（公开路径，靠 `X-Payload-Digest` HMAC 验签） |

签名算法是 `HEX(HMAC_SHA256(secret, ts + METHOD + pathWithQuery + rawBody))`，
`ts` 为 UTC 秒级时间戳，与 Sumsub 服务器相差不能超过 1 分钟。

## 接口

前缀 `/v1`。鉴权接口在请求头携带 `Authorization: Bearer <token>`。

### 公开

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/v1/health` | 健康检查 |
| GET | `/v1/ticker?symbol=BTCUSDT` | 24h 行情 |
| GET | `/v1/depth?symbol=BTCUSDT&limit=20` | 订单簿 |
| GET | `/v1/fx/latest` | 最新 USD/CNY 汇率（Frankfurter/ECB） |
| GET | `/v1/fx/history?range=1m\|3m\|1y` | USD/CNY 历史汇率序列（档位换算区间；每次访问覆盖写入 `snapshots/`，上游不可用时用快照兜底且不保证新鲜度） |
| GET | `/v1/swap/currencies` | 闪兑可选币种 `{currencies:[{ccy,min?,max?}],mode:"okx"\|"demo"}` |
| GET | `/v1/p2p/ads?asset=&side=&pay_method=&amount=&limit=` | P2P 广告列表 `{ads,assets,fiat}`（未登录可看） |

### 鉴权

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/v1/auth/register` | `{email,password}` → `{token,user}` |
| POST | `/v1/auth/login` | `{email,password}` → `{token,user}` |
| GET | `/v1/auth/me` | 当前用户（含 `display_name`、`created_at`，个人中心用） |
| POST | `/v1/auth/profile` | 保存昵称 `{display_name}`（1-24 字符，写入 `user_profiles`） |
| POST | `/v1/auth/password` | 修改密码 `{old_password,new_password}`（新密码至少 8 位） |

### 交易（需鉴权）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/v1/account` | 余额 |
| POST | `/v1/order` | 下单 `{symbol,side,type,price?,quantity}` |
| DELETE | `/v1/order?id=` | 撤单 |
| GET | `/v1/orders` | 未完成订单 |
| GET | `/v1/orders/history` | 历史订单 |
| GET | `/v1/trades` | 成交记录 |
| POST | `/v1/swap/quote` | 闪兑询价 `{from_ccy,to_ccy,amount}` → `{quote,mode}` |
| POST | `/v1/swap/execute` | 按报价成交 `{quote_id}` → `{order,mode}` |
| GET | `/v1/swap/orders` | 本人最近 50 笔闪兑记录 |
| POST | `/v1/p2p/orders` | 按 P2P 广告下单 `{ad_id,amount,pay_method}` → `{order}` |
| GET | `/v1/fiat/account` | 法币余额、充提限额与支付方式 `{account,policy,mode}` |
| POST | `/v1/fiat/deposit` | 充值 `{amount,pay_method}` → `{order,account}` |
| POST | `/v1/fiat/withdraw` | 提现 `{amount,pay_method,account_name,account_no,bank_name}` → `{order,account}` |
| GET | `/v1/fiat/orders?kind=&limit=` | 本人充提记录 `{orders}` |
| GET | `/v1/buy/options?asset=USDT&quantity=100` | 各支付渠道报价 `{asset,fiat,quantity,price,fx_rate,channels,mode}` |
| POST | `/v1/buy/orders` | 一键买币下单 `{channel,asset,quantity,ad_id?,pay_method?}` → `{order,redirect?,account?,mode}` |
| POST | `/v1/c2c/order` | C2C 法币下单 `{asset,side,quantity,amount,pay_method}` |
| GET | `/v1/c2c/orders` | 本人的全部 C2C 订单（订单列表页） |
| GET | `/v1/c2c/orders/:orderNo` | 查询本人的单笔 C2C 订单（订单详情页） |
| GET | `/v1/c2c/orders/:orderNo/messages?after_id=&limit=` | 订单聊天历史（参与方可见） |
| POST | `/v1/c2c/orders/:orderNo/read` | 上报已读到 `{last_id}` |
| POST | `/v1/c2c/orders/:orderNo/image` | 聊天图片上传（multipart `file`） |
| GET | `/v1/c2c/unread` | 全部订单的未读数 `{total,orders}` |
| GET | `/v1/c2c/ws?token=&order=` | WebSocket：带 `order` 进订单房间，不带则只收全局通知 |
| GET | `/v1/c2c/uploads/*` | 聊天图片静态访问 |

### C2C 法币下单

买币页（`/coins`）的 CNY 入金流程，与上面的现货 `/v1/order` 完全隔离：

- **不撮合、不动余额**。法币转账发生在平台之外（支付宝/微信），平台账本不参与，因此不会校验也不会冻结 `balances`。
- `amount` 是用户在确认弹窗上确认的法币总额，为权威值；`price`（单价）由后端按 `amount / quantity` 反推，保证落库金额与用户所见一致。
- `expires_at`（付款时限）由服务端在创建时写入，固定为当前时间 + 30 分钟，不接受客户端传时间。
- `asset` 是裸币种（`BTC`、`USDT`…），取任意交易对的 base 或 quote；`pay_method` ∈ `alipay` | `wechat`。
- 状态当前只会写入 `pending`；`paid` / `completed` / `canceled` / `expired` 是数据库 ENUM 预留值，尚无代码写入，也没有超时任务或状态流转接口。

下单成功后前端跳转 `/order/:orderNo`，用 `GET /v1/c2c/orders/:orderNo` 按订单号重新拉取（刷新页面也能打开）。查询按 `user_id` 过滤，别人的订单号一律返回 404，不泄露订单是否存在。付款倒计时由前端按 `expires_at` 计算，后端不做校验也不改状态。

订单列表页（`/orders`）用 `GET /v1/c2c/orders`，与详情接口共用同一份订单数据，按 `id DESC`（即创建时间倒序）返回最近 200 条，**不按 `status` 过滤**（当前只有 `pending` 会被写入，加筛选反而像是支持了某种状态流转），也不分页。空结果返回 `{"orders":[]}` 而非 `null`。

由于后端不会把到点的 `pending` 改成 `expired`，列表页和详情页一样，由前端按 `expires_at` 推导出「已超时」用于显示——库里的 `status` 始终还是 `pending`。

### C2C 订单聊天

一笔订单一个房间，买卖双方进房后消息经 WebSocket 实时推送，同时落库，刷新或重连都能补齐历史。

**身份与方向**：`c2c_orders.side` 是下单人的方向，对手方看到的是反的。所以订单详情接口额外返回
`my_side`（当前查看者的 `buy` / `sell`），前端一律按它渲染买卖文案。双方关系存在
`c2c_order_members`（`order_no + user_id` 唯一），旧订单首次被访问时按需补写，不需要一次性迁移。

**房间与通知是两条连接**：

- `GET /v1/c2c/ws?token=<JWT>&order=<orderNo>` 进房间，收发该订单的消息、在线状态、输入中、已读。
- `GET /v1/c2c/ws?token=<JWT>` 不进任何房间，只收 `notify`（「你有新消息，订单号是 X」），
  用来点亮导航栏的未读徽标。正在看那笔订单时前端不重复计数。

浏览器无法给 WebSocket 设置 `Authorization` 头，token 走查询参数——演示可接受，日志里会留下
token，生产应换成短期的一次性 ticket。

**协议**（JSON 文本帧）：

| 方向 | 消息 |
|---|---|
| 客户端 → 服务端 | `{"type":"send","kind":"text\|image","content":"..."}`、`{"type":"typing"}`、`{"type":"read","last_id":N}`、`{"type":"ping"}` |
| 服务端 → 客户端 | `{"type":"message","message":{...}}`（含自己的回显）、`{"type":"presence","online_ids":[...]}`、`{"type":"typing","user_id":N}`、`{"type":"read","user_id":N,"last_id":M}`、`{"type":"notify","order_no":"...","message":{...}}`、`{"type":"error","error":"..."}`、`{"type":"pong"}` |

限制：单条文本 ≤ 2000 字；发送限速 5 条/秒（突发 10）、输入中 2 次/秒（突发 5）；
读限 16 KiB；服务端每 54 秒 ping，60 秒无 pong 断开。订单结束后（`canceled` / `expired`）
房间仍然可读历史，但发消息返回 `订单已结束`。

**已读与未读**：`c2c_read_state` 存每人每单的 `last_read_id`（只增不减）。未读数 = 订单里
`id > last_read_id` 且不是自己发的消息条数，由服务端算，客户端不自己推。

**图片**：`POST .../image` 收 multipart，上限 `CEX_MAX_UPLOAD_MB`，按文件头嗅探
JPG/PNG/GIF/WebP（不信 `Content-Type`），存为 `<上传目录>/<orderNo>/<32位随机>.<ext>`，
返回站内 URL。发消息时只接受 `/v1/c2c/uploads/` 开头的地址，外部 URL 一律拒绝。

### 闪兑（Convert）

前端独立页 `/swap`。流程固定为「询价 → 用户确认 → 成交」，两段式是为了让用户看到价格再下单：

1. `POST /v1/swap/quote` 生成报价，服务端存进内存（`swapQuotes`，按 `quote_id` 索引）。
   返回的 `quote` 里带 `from_amount` / `to_amount` / `rate` / `expires_at`，前端用它做倒计时。
2. `POST /v1/swap/execute` 只收 `quote_id`，成交价一律以服务端存的那份为准，客户端改不动。

几个刻意的设计：

- **不把 OKX 的 `quoteId` 交给浏览器**，而是换成本站随机 ID（16 字节），并绑定 `user_id`——
  别人的报价 ID 查不到、也用不了，一律 404「报价不存在或已失效」。
- **报价一次性**：成交过一次即标记 `used`，重放返回「报价已过期」。TTL 实盘取 OKX 返回的
  `ttlMs`（下限 3 秒），演示模式固定 30 秒。
- **失败补偿**：实盘先扣站内卖出币，再调 OKX 成交；OKX 报错就把扣掉的退回。退回本身失败只写日志
  （`闪兑补偿失败 …`），标记为需人工对账。演示模式则在**一个事务**里完成扣币、加币、写记录。
- **响应里的 `mode`** 供前端显示「OKX 实盘 / 演示模式」徽标，成交记录 `swap_orders.source` 也记这个值，
  便于事后区分真实成交与演示记账。

金额一律用字符串传入、`decimal` 解析，落库 `DECIMAL(30,8)`，避免 JSON 浮点在往返中丢精度。
单笔上限 1e12，超出返回 400「闪兑数量无效」。

### P2P 广告市场

前端独立页 `/p2p`。商家发布广告，用户挑一条广告按法币金额下单，订单仍然落在
`c2c_orders` 里——付款倒计时、订单详情和买卖双方聊天全部复用 C2C 那一套。

- **`p2p_ads.side` 是吃单方（用户）的方向**：`buy` 表示用户买入、商家卖出；`sell` 反之。
  这和 `c2c_orders.side` 的含义一致，下单后直接沿用，不需要翻转。
- **价格以广告为准**。`POST /v1/p2p/orders` 只收 `ad_id`、`amount`（法币总额）和
  `pay_method`；币数量由服务端按 `amount / price` 计算（保留 8 位），客户端改不了价。
- **可用额度不落库**。列表与下单都按「广告总量 − 未结束订单（`pending`/`paid`）占用量」实时计算，
  订单取消或超时后自动释放，不需要回写广告表。占用关系存在 `c2c_order_ads`（`order_no → ad_id`）。
- **下单事务**：先对广告行 `SELECT … FOR UPDATE`，在一个事务里校验广告状态、限额、支付方式、
  是否自交易和剩余额度，再写订单、双方成员与占用记录。两个用户同时下单不会重复卖出同一份额度。
- 商家资料来自 `p2p_merchant_stats`（完成单数、好评率、平均放币分钟）与 `user_profiles.display_name`；
  没有资料的地址退化为邮箱前缀。
- 广告状态本期只写入 `active`，`paused` 为商家自助管理预留；`side` 或支付方式非法时返回 400「订单参数无效」。

演示商家与广告由 `SeedP2PMarket` 写入（见上文演示账户），只在 `p2p_ads` 为空时执行，不会覆盖已有广告。

### 法币充值 / 提现

前端独立页 `/fiat`。人民币余额直接存在 `balances` 表里，`asset='CNY'`，与币种余额共用同一套读写方式：

- **提交即记账（演示口径）**。充值在写入 `fiat_orders` 的同一事务里给 CNY 可用余额加款，提现则先对
  `balances` 行 `SELECT … FOR UPDATE` 再校验余额、扣款、写记录，两个并发提现不会重复扣同一笔钱。
  记录状态直接写 `completed`，页面不会出现审核或到账等待。
- **限额与手续费由后端下发**。`GET /v1/fiat/account` 返回 `policy`：单笔充值/提现 ¥10 - 50,000，
  提现手续费当前为 0，支付方式为 `bank` / `alipay` / `wechat`。前端只做前置提示，最终仍以后端校验为准。
- **金额按分对齐**：先 `Round(2)` 再校验限额，避免 `9.999` 这类输入在前后端判出不同结果。
- **提现收款账户**：`account_name` 需 2-32 个字符，`account_no` 需 4-64 个字符；`pay_method='bank'`
  时 `bank_name` 必填，支付宝/微信会忽略该字段。充值不需要账户信息。
- **状态 ENUM 预留了 `pending` / `failed` / `canceled`**，但当前代码只写 `completed`，也没有审核或撤销接口。
- 法律/产品口径：这笔 CNY 余额可用于「一键买币」的 `fiat_balance` 渠道（见下节），但**不参与 P2P、现货结算**（C2C 仍按线下转账处理）。

单号格式为 `FID`（充值）/ `FIW`（提现）+ 时间戳 + 4 位随机数，唯一性由 `fiat_orders.uk_fiat_order_no` 兜住。

### 一键买币（多渠道 Adapter）

前端买币卡（`/buy`）的「支付渠道」在服务端抽象成 `BuyAdapter`（`internal/service/buy.go`）：

```go
type BuyAdapter interface {
    Key() string
    Quote(userID int64, asset string, quantity decimal.Decimal) (models.BuyChannel, error)
    Create(userID int64, req BuyRequest) (*BuyResult, error)
}
```

`buyAdapters()` 是唯一的注册表，当前顺序为 `fiat_balance` → `bank_card` → `third_party` → `p2p`，
这个顺序同时是前端下拉框的默认顺序。新增 SEPA / UPI 等渠道只需实现接口并加进注册表，
接口路由、请求体与前端渠道列表都不需要改。

| 渠道 | 手续费 | 单笔限额（CNY） | 行为 |
|---|---|---|---|
| `fiat_balance` | 0 | 10 - 50,000 | 同一事务里扣 CNY 余额并加币；余额不足时报价即禁用 |
| `bank_card` | 1.5% | 100 - 50,000 | 演示：不接真实支付网关，下单即放币，`ref_no` 记演示流水 |
| `third_party` | 2.5% | 50 - 20,000 | 同上，代表支付宝/微信等聚合支付 |
| `p2p` | 0 | 由广告限额决定 | 自动挑一条广告下 C2C 订单，返回 `redirect` 订单页地址 |

**报价** `GET /v1/buy/options?asset=&quantity=` 汇总各渠道。价格 = 币种 USDT 价 × USD/CNY；
汇率缓存 10 分钟（`buyRateTTL`），上游不可用回落到 7.2，保证离线演示也有稳定报价。
每个渠道返回 `enabled`、`price`、`amount`、`fee`、`pay_total`、`min_amount`、`max_amount`、
`mode`（`instant` / `p2p`）、`eta_minutes`，以及禁用原因 `reason`：

`insufficient_balance` / `below_min` / `above_max` / `no_ad` / `insufficient_liquidity` /
`amount_invalid` / `unavailable`。单个渠道的业务失败只会降级成 `enabled=false`，
不影响其他渠道；只有币种不存在会让整个接口 404。

**P2P 渠道**的 `Quote` 调 `ListP2PAds` 取买单广告，按价格从低到高，跳过自己的广告、
无支付方式或限额/额度不匹配的广告，选中第一条可用广告并返回 `ad_id`、`merchant`、`pay_method`。
`Create` 要求带 `ad_id`，重新读取广告并校验状态、方向、币种和支付方式后调用
`CreateP2POrder`——币数量由广告价格反推，客户端传来的 `amount` 不参与定价。
此时订单状态是 `pending`，`redirect` 为 `/order/<C2C订单号>`，付款与聊天复用 C2C 那一套。

**法币余额渠道**的扣款与放币在同一个事务内完成：先经 `ledger` 对 `balances` 行
`SELECT … FOR UPDATE`，校验 `available >= pay_total` 后扣款、加币、写 `buy_orders`。
并发买币不会把同一笔 CNY 重复花掉；任何一步失败整体回滚。返回的 `account` 是扣款后的 CNY 余额。

其余两个渠道走 `createInstantBuy`：加币与写订单同一事务，`status='completed'`。
演示环境**不产生真实扣款**，`ref_no` 只是一串展示用的流水号（`BANK_CARD-…` / `THIRD_PARTY-…`）。

订单落在 `buy_orders`（`order_no` 以 `BUY` 开头），金额均为 `DECIMAL(30,8)`，CNY 相关字段对齐到分。
`status` ENUM 预留了 `pending`，目前只有 P2P 订单会写入 `pending`，其余渠道直接 `completed`。

## 快速自测
```bash
# 登录拿 token
TOKEN=$(curl -s -X POST localhost:8080/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"demo@example.com","password":"demo1234"}' | jq -r .token)

# 余额
curl -s localhost:8080/v1/account -H "Authorization: Bearer $TOKEN"

# 挂一笔卖单（BTCUSDT）
curl -s -X POST localhost:8080/v1/order -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"symbol":"BTCUSDT","side":"sell","type":"limit","price":80000,"quantity":0.5}'

# 订单簿出现 ask
curl -s 'localhost:8080/v1/depth?symbol=BTCUSDT'

# 市价买入 0.2 BTC 与之成交
curl -s -X POST localhost:8080/v1/order -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"symbol":"BTCUSDT","side":"buy","type":"market","quantity":0.2}'

# 查看成交
curl -s localhost:8080/v1/trades -H "Authorization: Bearer $TOKEN"

# C2C 法币下单：买 0.01 BTC，支付 5600 CNY（支付宝）
curl -s -X POST localhost:8080/v1/c2c/order -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"asset":"BTC","side":"buy","quantity":"0.01","amount":"5600.00","pay_method":"alipay"}'
# -> {"order":{"order_no":"C2C...","price":560000,"quantity":0.01,"amount":5600,"status":"pending","expires_at":"..."}}

# 订单详情页拉取（order_no 换成上一步返回的值）→ 200；换别人的订单号 → 404
curl -s localhost:8080/v1/c2c/orders/C2C202609151107597299 -H "Authorization: Bearer $TOKEN"

# 落库核对（expires_at 应比 created_at 晚 30 分钟）
mysql -uroot cex -e "SELECT order_no,asset,side,price,quantity,amount,pay_method,status,expires_at FROM c2c_orders ORDER BY id DESC LIMIT 5"

# 订单聊天：历史（应含一条 system「订单已创建…」）与未读数
curl -s localhost:8080/v1/c2c/orders/C2C202609151107597299/messages -H "Authorization: Bearer $TOKEN"
curl -s localhost:8080/v1/c2c/unread -H "Authorization: Bearer $TOKEN"

# 闪兑：币种与模式（无需登录）
curl -s localhost:8080/v1/swap/currencies

# 询价 0.01 BTC -> USDT，拿到 quote.id
curl -s -X POST localhost:8080/v1/swap/quote -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"from_ccy":"BTC","to_ccy":"USDT","amount":"0.01"}'
# -> {"quote":{"id":"q…","from_amount":0.01,"to_amount":…,"rate":…,"expires_at":"…"},"mode":"demo"}

# 按报价成交（quote_id 换成上一步返回的值），再做一次会返回「报价已过期」
curl -s -X POST localhost:8080/v1/swap/execute -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"quote_id":"q…"}'

# 余额与闪兑记录
curl -s localhost:8080/v1/account -H "Authorization: Bearer $TOKEN"
curl -s localhost:8080/v1/swap/orders -H "Authorization: Bearer $TOKEN"

# 法币账户：余额、限额与支付方式
curl -s localhost:8080/v1/fiat/account -H "Authorization: Bearer $TOKEN"

# 充值 1000 CNY（支付宝），余额立即 +1000
curl -s -X POST localhost:8080/v1/fiat/deposit -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"amount":"1000.00","pay_method":"alipay"}'

# 提现 200 CNY 到银行卡，余额立即 -200
curl -s -X POST localhost:8080/v1/fiat/withdraw -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"amount":"200.00","pay_method":"bank","account_name":"张三","account_no":"6222020200112233445","bank_name":"招商银行"}'

# 充提记录
curl -s 'localhost:8080/v1/fiat/orders?limit=20' -H "Authorization: Bearer $TOKEN"

# 一键买币：各渠道报价（100 USDT，四个渠道都应 enabled）
curl -s 'localhost:8080/v1/buy/options?asset=USDT&quantity=100' -H "Authorization: Bearer $TOKEN"

# 用法币余额买入 10 USDT（需要先用上面的充值接口入金）
curl -s -X POST localhost:8080/v1/buy/orders -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"channel":"fiat_balance","asset":"USDT","quantity":"10"}'

# 走 P2P 渠道：ad_id 取报价接口 channels 里 p2p 那条
curl -s -X POST localhost:8080/v1/buy/orders -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"channel":"p2p","asset":"USDT","quantity":"100","ad_id":1,"pay_method":"alipay"}'
# -> {"order":{...},"redirect":"/order/C2C...","mode":"demo"}
```

WebSocket 不方便用 curl 试，直接开两个浏览器：一个登录 `demo@example.com`，另一个用无痕窗口
登录 `seller@example.com`，打开同一笔订单即可互发消息。

> 注：金额/数量以 JSON 数字返回（去尾零），底层以 DECIMAL(30,8) 精确存储与计算。
