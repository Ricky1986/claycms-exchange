// 买币模块乌尔都语文案（RTL）。
// 数字保留拉丁数字（巴基斯坦金融界面常用），专有名词 Alipay / WeChat / Binance 保留英文。
// 键名与 zh-CN.js / en.js 一一对应。
export default {
  buy: {
    language: 'زبان',

    tabBuy: 'خرید',
    tabSell: 'فروخت',
    titleBuy: 'خرید',
    titleSell: 'فروخت',

    amount: 'مقدار',
    amountAria: 'مقدار',
    willPay: 'آپ تقریباً ادا کریں گے',
    willReceive: 'آپ تقریباً وصول کریں گے',
    payMethod: 'ادائیگی کا طریقہ',
    receiveMethod: 'وصولی کا طریقہ',
    payChannel: 'ادائیگی کا چینل',
    fee: 'فیس',
    feeFree: 'کوئی فیس نہیں',
    feeValue: '{fee} CNY ({rate}%)',
    eta: 'وصولی کا وقت',
    etaInstant: 'فوری',
    etaP2P: 'مرچنٹ تقریباً {minutes} منٹ میں جاری کرے گا',
    modeInstant: 'فوری',
    modeP2P: 'P2P',
    refreshNote: 'شرح تبادلہ اور قیمت ہر 30 سیکنڈ میں خودکار طور پر تازہ ہوتی ہے۔',
    actionBuy: 'خریدیں',
    actionSell: 'فروخت کریں',
    // 乌尔都语习惯把币种放在动词前，视觉上从右往左读作「USDT خریدیں」
    actionWithCoin: '{coin} {action}',

    statusLiveRate: 'براہ راست شرح تبادلہ',
    statusLivePrice: 'براہ راست قیمت × شرح تبادلہ',
    statusUpdated: '{source} · {time} کو تازہ کیا گیا',
    statusOffline: 'آف لائن حوالہ قیمت، دوبارہ کوشش جاری ہے…',

    confirmTitle: 'لین دین کی تصدیق',
    close: 'بند کریں',
    payWindow: 'ادائیگی کی مدت',
    payWindowValue: '30 منٹ',
    youWillReceive: 'آپ کو ملے گا',
    youWillSell: 'آپ فروخت کریں گے',
    youWillPay: 'آپ ادا کریں گے',
    submitting: 'آرڈر دیا جا رہا ہے…',
    placeOrder: 'آرڈر دیں',
    orderFailed: 'آرڈر ناکام ہو گیا، براہ کرم دوبارہ کوشش کریں',
    payLabel: '{name} C2C',

    pay: {
      alipay: 'Alipay',
      wechat: 'WeChat'
    },

    channel: {
      fiatBalance: 'فیٹ بیلنس',
      bankCard: 'بینک کارڈ',
      thirdParty: 'تیسری پارٹی ادائیگی',
      p2p: 'P2P مرچنٹ'
    },
    channelDesc: {
      fiatBalance: 'CNY بیلنس سے فوری خریدیں',
      bankCard: 'ڈیبٹ کارڈ سے ادائیگی، فوری وصولی',
      thirdParty: 'Alipay، WeChat اور دیگر',
      p2p: 'بہترین مرچنٹ اشتہار خودکار منتخب'
    },

    reason: {
      login: 'چینلز کی قیمتیں دیکھنے کے لیے سائن ان کریں',
      insufficient_balance: 'CNY بیلنس کم ہے، پہلے فیٹ صفحے سے ٹاپ اپ کریں',
      below_min: 'کم از کم {min} CNY سے کم',
      above_max: 'زیادہ سے زیادہ {max} CNY سے زیادہ',
      no_ad: 'کوئی مرچنٹ اشتہار دستیاب نہیں',
      insufficient_liquidity: 'مرچنٹ کی باقی رقم ناکافی ہے',
      amount_invalid: 'خریداری کی رقم درست نہیں',
      unavailable: 'یہ چینل فی الحال دستیاب نہیں'
    },

    successTitle: 'خریداری مکمل',
    successNote: 'ڈیجیٹل اثاثہ آپ کے اسپاٹ اکاؤنٹ میں فوری جمع ہو گیا ہے۔',
    successOrderNo: 'آرڈر نمبر',
    successDone: 'مکمل',

    error: {
      network: 'نیٹ ورک کی خرابی، یقینی بنائیں کہ بیک اینڈ چل رہا ہے',
      missingApiBase: 'apiBase موجود نہیں: NUXT_PUBLIC_API_BASE ترتیب دیں',
      request: 'درخواست ناکام (HTTP {status})'
    },

    chart: {
      range1d: '1 دن',
      range1w: '1 ہفتہ',
      range1m: '1 ماہ',
      range3m: '3 ماہ',
      range1y: '1 سال',
      rateTrend: 'شرح تبادلہ کا رجحان',
      priceTrend: 'قیمت کا رجحان',
      loading: 'لوڈ ہو رہا ہے…',
      error: 'مارکیٹ ڈیٹا لوڈ کرنے میں ناکامی، دوبارہ کوشش جاری ہے…',
      footUsdt: 'USDT/CNY ≈ {rate} · {status}',
      liveRate: 'براہ راست شرح',
      refRate: 'حوالہ شرح',
      footCny: 'قیمت CNY میں · ڈیٹا Binance سے'
    }
  }
}
