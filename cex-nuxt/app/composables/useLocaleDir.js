import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { dirOf } from '#fund/i18n/index.js'

// 买币页内容容器的书写方向：切到乌尔都语时变 rtl。
// 只作用于 .buy-wrap，不设到 <html>，避免把未翻译的导航/页脚一起镜像。
export function useLocaleDir() {
  const { locale } = useI18n()
  return computed(() => dirOf(locale.value))
}
