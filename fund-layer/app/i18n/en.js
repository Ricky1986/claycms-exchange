// 买币模块英文文案。键名与 zh-CN.js 一一对应。
export default {
  buy: {
    language: 'Language',

    tabBuy: 'Buy',
    tabSell: 'Sell',
    titleBuy: 'Buy',
    titleSell: 'Sell',

    amount: 'Amount',
    amountAria: 'Amount',
    willPay: "You'll pay approx.",
    willReceive: "You'll receive approx.",
    payMethod: 'Payment method',
    receiveMethod: 'Receive method',
    payChannel: 'Payment channel',
    fee: 'Fee',
    feeFree: 'No fee',
    feeValue: '{fee} CNY ({rate}%)',
    eta: 'Arrival',
    etaInstant: 'Instant',
    etaP2P: 'Merchant releases in ~{minutes} min',
    modeInstant: 'Instant',
    modeP2P: 'P2P',
    refreshNote: 'Rate and price refresh every 30 seconds.',
    actionBuy: 'Buy',
    actionSell: 'Sell',
    actionWithCoin: '{action} {coin}',

    statusLiveRate: 'Live FX rate',
    statusLivePrice: 'Live price × FX rate',
    statusUpdated: '{source} · updated {time}',
    statusOffline: 'Offline reference price, retrying…',

    confirmTitle: 'Confirm trade',
    close: 'Close',
    payWindow: 'Payment window',
    payWindowValue: '30 minutes',
    youWillReceive: "You'll receive",
    youWillSell: "You'll sell",
    youWillPay: "You'll pay",
    submitting: 'Placing order…',
    placeOrder: 'Place order',
    orderFailed: 'Order failed, please try again',
    payLabel: '{name} C2C',

    pay: {
      alipay: 'Alipay',
      wechat: 'WeChat'
    },

    channel: {
      fiatBalance: 'Fiat balance',
      bankCard: 'Bank card',
      thirdParty: 'Third-party pay',
      p2p: 'P2P merchant'
    },
    channelDesc: {
      fiatBalance: 'Pay instantly with your CNY balance',
      bankCard: 'Debit card payment, credited instantly',
      thirdParty: 'Alipay, WeChat and other providers',
      p2p: 'Auto-matched to the best merchant ad'
    },

    reason: {
      login: 'Sign in to see channel quotes',
      insufficient_balance: 'Insufficient CNY balance. Top up on the fiat page.',
      below_min: 'Below the minimum of {min} CNY',
      above_max: 'Above the maximum of {max} CNY',
      no_ad: 'No merchant ads available',
      insufficient_liquidity: 'Merchant liquidity is insufficient',
      amount_invalid: 'Invalid purchase amount',
      unavailable: 'This channel is currently unavailable'
    },

    successTitle: 'Purchase complete',
    successNote: 'The asset has been credited to your spot account.',
    successOrderNo: 'Order no.',
    successDone: 'Done',

    error: {
      network: 'Network error. Make sure the backend is running.',
      missingApiBase: 'Missing apiBase: configure NUXT_PUBLIC_API_BASE',
      request: 'Request failed (HTTP {status})'
    },

    chart: {
      range1d: '1D',
      range1w: '1W',
      range1m: '1M',
      range3m: '3M',
      range1y: '1Y',
      rateTrend: 'Rate trend',
      priceTrend: 'Price trend',
      loading: 'Loading…',
      error: 'Failed to load market data, retrying…',
      footUsdt: 'USDT/CNY ≈ {rate} · {status}',
      liveRate: 'live rate',
      refRate: 'reference rate',
      footCny: 'Priced in CNY · Data from Binance'
    }
  }
}
