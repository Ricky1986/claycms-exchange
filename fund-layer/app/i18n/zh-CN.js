// 买币模块中文文案（默认语言）。
// 键名按「组件/场景」分组，宿主只负责在 vue-i18n 实例里合并 MESSAGES，
// 新增语言时复制本文件即可，不需要改模板。
export default {
  buy: {
    language: '语言',

    // 买入 / 卖出切换、标题
    tabBuy: '买入',
    tabSell: '卖出',
    titleBuy: '我要买',
    titleSell: '我要卖',

    // 表单
    amount: '数量',
    amountAria: '购买数量',
    willPay: '我将支付约',
    willReceive: '我将收到约',
    payMethod: '支付方式',
    receiveMethod: '收款方式',
    payChannel: '支付渠道',
    fee: '手续费',
    feeFree: '免手续费',
    feeValue: '{fee} CNY（{rate}%）',
    eta: '到账时间',
    etaInstant: '即时到账',
    etaP2P: '商家放币约 {minutes} 分钟',
    modeInstant: '即时',
    modeP2P: 'P2P',
    refreshNote: '汇率与现价每 30 秒自动刷新。',
    actionBuy: '买入',
    actionSell: '卖出',
    actionWithCoin: '{action}{coin}',

    // 行情状态
    statusLiveRate: '实时汇率',
    statusLivePrice: '实时现价 × 汇率',
    statusUpdated: '{source} · 更新于 {time}',
    statusOffline: '离线参考行情，自动重试中…',

    // 确认交易弹窗
    confirmTitle: '确认交易',
    close: '关闭',
    payWindow: '付款时限',
    payWindowValue: '30分钟',
    youWillReceive: '您将收到',
    youWillSell: '您将出售',
    youWillPay: '您将支付',
    submitting: '下单中…',
    placeOrder: '下单',
    orderFailed: '下单失败，请稍后重试',
    payLabel: '{name}C2C',

    // C2C 支付渠道（key 与后端 pay_method 一致）
    pay: {
      alipay: '支付宝',
      wechat: '微信'
    },

    // 一键买币渠道（key 与后端 BuyAdapter.Key() 一致）
    channel: {
      fiatBalance: '法币余额',
      bankCard: '银行卡',
      thirdParty: '第三方支付',
      p2p: 'P2P 商家'
    },
    channelDesc: {
      fiatBalance: '使用 CNY 账户余额即时买入',
      bankCard: '借记卡支付，即时到账',
      thirdParty: '支付宝、微信等聚合支付',
      p2p: '自动匹配报价最低的商家广告'
    },

    // 渠道不可用原因（后端 BuyReason*）
    reason: {
      login: '登录后查看各渠道报价',
      insufficient_balance: 'CNY 余额不足，可先到法币页充值',
      below_min: '低于最小购买金额 {min} CNY',
      above_max: '高于最大购买金额 {max} CNY',
      no_ad: '暂无可用商家广告',
      insufficient_liquidity: '商家剩余额度不足',
      amount_invalid: '购买金额无效',
      unavailable: '该渠道暂不可用'
    },

    successTitle: '购买成功',
    successNote: '数字资产已即时到账你的现货账户。',
    successOrderNo: '订单号',
    successDone: '完成',

    // 下单接口错误（lib/c2c.js 抛出的 key）
    error: {
      network: '网络错误，请确认后端已启动',
      missingApiBase: '缺少 apiBase：请配置 NUXT_PUBLIC_API_BASE',
      request: '请求失败（HTTP {status}）'
    },

    // 价格走势卡片
    chart: {
      range1d: '1日',
      range1w: '1周',
      range1m: '1月',
      range3m: '3月',
      range1y: '1年',
      rateTrend: '汇率趋势',
      priceTrend: '价格趋势',
      loading: '加载中…',
      error: '行情加载失败，自动重试中…',
      footUsdt: 'USDT/CNY ≈ {rate} · {status}',
      liveRate: '实时汇率',
      refRate: '参考汇率',
      footCny: '人民币计价 · 行情来自币安'
    }
  }
}
