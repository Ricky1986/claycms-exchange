<script setup>
definePageMeta({ title: '一键买币' })
import DefaultLayout from '../components/DefaultLayout.vue'
// BuyCard 来自 fund-layer，自动注册，无需 import
import PriceChart from '../components/PriceChart.vue'
import { DEFAULT_RISK } from '../data/site.js'
import { useLocaleDir } from '../composables/useLocaleDir.js'

// 乌尔都语时买币内容整体 RTL；导航/页脚在容器外，保持原方向
const dir = useLocaleDir()
</script>

<template>
  <DefaultLayout :risk="DEFAULT_RISK">
    <main class="buy-wrap" :dir="dir">
      <div class="buy-layout">
        <PriceChart />
        <BuyCard />
      </div>
    </main>
  </DefaultLayout>
</template>
