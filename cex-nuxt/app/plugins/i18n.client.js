// vue-i18n 装配（纯客户端项目，ssr: false；仍用 .client 标明依赖 localStorage）。
//
// 文案本体在 fund-layer 的 app/i18n/ 里，宿主只负责创建实例并合并：
// 后续要加别的模块的翻译，在 messages 里再展开一个命名空间即可。
import { watch } from 'vue'
import { createI18n } from 'vue-i18n'
import {
  DEFAULT_LOCALE, LOCALE_KEY, MESSAGES, normalizeLocale
} from '#fund/i18n/index.js'

export default defineNuxtPlugin((nuxtApp) => {
  // 读取用户上次选择的语言；localStorage 不可用（隐私模式等）时回落默认值
  let locale = DEFAULT_LOCALE
  try {
    const saved = localStorage.getItem(LOCALE_KEY)
    if (saved) locale = normalizeLocale(saved)
  } catch (_) {}

  const i18n = createI18n({
    legacy: false,              // Composition API 模式，组件里用 useI18n()
    globalInjection: true,      // 模板里也能直接用 $t
    locale,
    fallbackLocale: DEFAULT_LOCALE,
    messages: MESSAGES
  })

  nuxtApp.vueApp.use(i18n)

  // 语言变化时同步 <html lang> 并记住选择；切换入口只改 locale，不必各自处理持久化。
  applyHtmlLang(locale)
  watch(i18n.global.locale, (l) => {
    applyHtmlLang(l)
    try {
      localStorage.setItem(LOCALE_KEY, l)
    } catch (_) {}
  })
})

function applyHtmlLang(locale) {
  if (typeof document !== 'undefined') document.documentElement.lang = locale
}
