<script setup>
definePageMeta({ title: '购买' })
import { useLocaleDir } from '../composables/useLocaleDir.js'
// BuyCard 来自 fund-layer，自动注册，无需 import
// 乌尔都语时内容整体 RTL
const dir = useLocaleDir()
</script>

<template>
  <main class="buy-wrap" :dir="dir">
    <BuyCard />
  </main>
</template>
