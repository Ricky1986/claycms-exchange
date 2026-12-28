<script setup>
import { computed } from 'vue'
import { baseOf } from '../data/site.js'
import { decimals, fmtPrice } from '../lib/format.js'

// 顶部行情跑马灯：两段完全相同拼接，配合 CSS translateX(-50%) 无缝循环。
const props = defineProps({
  symbols: { type: Array, default: () => [] },          // 按成交额排序后的 symbol 列表
  quotes: { type: Object, default: () => ({}) }          // symbol -> { price, chgPct }
})

const items = computed(() => props.symbols.map((sym) => {
  const base = baseOf(sym)
  const d = props.quotes[sym]
  const pct = d ? (d.chgPct > 0 ? '+' : '') + d.chgPct.toFixed(2) + '%' : '—'
  const cls = d ? (d.chgPct > 0 ? 'up' : d.chgPct < 0 ? 'down' : '') : ''
  return {
    base,
    to: { path: '/trade', query: { symbol: base.toLowerCase() } },
    px: d ? fmtPrice(d.price, decimals(d.price)) : '—',
    pct,
    cls
  }
}))
</script>

<template>
  <div class="tape">
    <div class="tape-track">
      <template v-for="(it, i) in items" :key="'a' + i">
        <NuxtLink class="tape-item" :to="it.to" target="_blank" rel="noopener">
          <span class="sym">{{ it.base }}/USDT</span>
          <span class="px">{{ it.px }}</span>
          <span class="chg" :class="it.cls">{{ it.pct }}</span>
        </NuxtLink>
      </template>
      <template v-for="(it, i) in items" :key="'b' + i">
        <NuxtLink class="tape-item" :to="it.to" target="_blank" rel="noopener">
          <span class="sym">{{ it.base }}/USDT</span>
          <span class="px">{{ it.px }}</span>
          <span class="chg" :class="it.cls">{{ it.pct }}</span>
        </NuxtLink>
      </template>
    </div>
  </div>
</template>
