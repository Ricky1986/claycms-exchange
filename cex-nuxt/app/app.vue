<script setup>
import AuthModal from '~/components/AuthModal.vue'
// 环境光斑与网格遮罩在所有页面共享，内容由 NuxtPage 渲染。
import { useI18n } from 'vue-i18n'

// 页面标题沿用原项目的规则：单页标题来自 definePageMeta({ title })，
// 统一拼成「标题 — ClayCMS 交易所」。用 useHead 而不是 router.afterEach，
// 首屏渲染时也能立即拿到当前路由的 meta。
const route = useRoute()
// 买币页的中/EN 切换会改 locale；<html lang> 跟它走（静态 htmlAttrs 会在刷新时把值改回去）。
const { locale } = useI18n()
useHead({
  title: computed(() => `${route.meta.title || 'ClayCMS 交易所'} — ClayCMS 交易所`),
  htmlAttrs: { lang: computed(() => locale.value) }
})
</script>

<template>
  <div class="glow glow-1"></div>
  <div class="glow glow-2"></div>
  <div class="glow glow-3"></div>
  <div class="grid-overlay"></div>
  <NuxtPage />
  <AuthModal />
</template>
