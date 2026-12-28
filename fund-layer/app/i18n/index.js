// 买币模块的 i18n 装配数据。
//
// 宿主契约（见 README）：安装 vue-i18n 并在插件里 createI18n，
// messages 合并本文件导出的 MESSAGES，locale 优先读 localStorage 的 LOCALE_KEY。
// 语言切换开关在 BuyCard 内，切换后整个页面（卡片 + 走势图）一起变化。
import zhCN from './zh-CN.js'
import en from './en.js'
import ur from './ur.js'

export const DEFAULT_LOCALE = 'zh-CN'
export const LOCALE_KEY = 'claycms-locale'

// 切换开关展示的语言；label 用各自语言书写，避免切到别的语言后看不懂入口。
export const LOCALES = [
  { key: 'zh-CN', label: '中文' },
  { key: 'en', label: 'EN' },
  { key: 'ur', label: 'اردو' }
]

export const MESSAGES = {
  'zh-CN': zhCN,
  en,
  ur
}

// 只接受已支持的语言；旧值 / 手改的 localStorage 一律回落到默认中文。
export function normalizeLocale(locale) {
  return MESSAGES[locale] ? locale : DEFAULT_LOCALE
}

// 书写方向：目前只有乌尔都语是 RTL。宿主把它绑到内容容器的 dir 上，
// 不要绑到 <html>——站点外壳还有未翻译的中文内容，整页镜像会一起翻过去。
export function dirOf(locale) {
  return locale === 'ur' ? 'rtl' : 'ltr'
}
